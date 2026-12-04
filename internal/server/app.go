package server

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	stdsync "sync"
	"time"

	"github.com/prankyman/wyo/internal/accounts"
	"github.com/prankyman/wyo/internal/auth"
	"github.com/prankyman/wyo/internal/buildinfo"
	"github.com/prankyman/wyo/internal/certstatus"
	"github.com/prankyman/wyo/internal/clock"
	"github.com/prankyman/wyo/internal/config"
	"github.com/prankyman/wyo/internal/datalock"
	"github.com/prankyman/wyo/internal/exchange"
	"github.com/prankyman/wyo/internal/fulfilment"
	"github.com/prankyman/wyo/internal/fulfilment/fcswitch"
	"github.com/prankyman/wyo/internal/httpapi"
	"github.com/prankyman/wyo/internal/journal"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/notices"
	"github.com/prankyman/wyo/internal/notify"
	"github.com/prankyman/wyo/internal/outbound"
	"github.com/prankyman/wyo/internal/purchase"
	"github.com/prankyman/wyo/internal/schedule"
	"github.com/prankyman/wyo/internal/secretbox"
	"github.com/prankyman/wyo/internal/sync"
	"github.com/prankyman/wyo/internal/updatestate"
	"github.com/prankyman/wyo/internal/webui"
)

// Options is what Open makes the wyo server of.
type Options struct {
	Config  config.Config
	Version string
	// Files is the built interface, with index.html at its root.
	Files fs.FS
	Web   webui.Options
	Log   *slog.Logger

	// Notices are sources of the bell besides the updater's and the copies' (the certificate's, a later plan's).
	Notices []notices.Source
	// Certificates tells the state of the certificate. When nil, the state follows the settings: a web server of the
	// seller's holds it, or there is none (plain http, development and tests).
	Certificates certstatus.Reporter
	// Gate hands out the clients of outgoing calls. When nil, one is made from the configuration: the marketplaces, or the
	// fake marketplace of a test build (WYO_MARKETPLACE_URL).
	Gate *outbound.Gate

	// The rest is given by tests; each has a working default.
	Clock    clock.Clock
	Hasher   auth.Hasher
	Wait     schedule.Waiter
	Random   schedule.Random
	Location *time.Location
	// NewLock makes an account's lock in the engine (sync.EngineOptions.NewLock): a made-up day of tests gives its own.
	NewLock func() stdsync.Locker
	// Fork counts the goroutines a job of the engine starts for its accounts (sync.EngineOptions.Fork): a made-up day of tests
	// counts each as a party of its own.
	Fork func(n int) func()
}

// App is the wyo server's parts, joined: it holds the data folder's lock for as long as it is open.
type App struct {
	*Services
	// Vault is the secret store of this database and key file.
	Vault *secretbox.Vault
	// Engine reads the marketplaces; Accounts are the seller's accounts on them.
	Engine   *sync.Engine
	Accounts *accounts.Service
	// Exchange is the exchange with the fulfilment centre of «Внешний API». While the connection is switched off
	// (fulfilmentCentre, every release) it is never started and none of its jobs is scheduled: the order list only reads
	// through it the exchange states a database already holds.
	Exchange *exchange.Service
	// fulfilmentCentre says whether the connection to a fulfilment centre is on (internal/fulfilment/fcswitch).
	fulfilmentCentre bool
	// Notifications receives the marketplaces' notifications; notified wakes the reading of the orders they name.
	Notifications *notify.Marketplace
	notified      *notify.Kicker

	handler  http.Handler
	log      *slog.Logger
	clock    clock.Clock
	wait     schedule.Waiter
	random   schedule.Random
	location *time.Location

	// lifetime is the wyo server's own: the readings «Обновить» starts run under it and end when the server closes.
	lifetime    context.Context
	endLifetime context.CancelFunc

	lock      *datalock.Lock
	closeOnce stdsync.Once
	closeErr  error
}

// Open starts the wyo server's parts on the data folder of the configuration. It takes the folder's lock (a second server on
// the same folder is refused), opens the database, reads the key file — made when missing in a build for development and
// tests, and in a released wyo server by `wyo init` — and builds the handler.
func Open(ctx context.Context, opts Options) (*App, error) {
	cfg := opts.Config

	clk := opts.Clock
	if clk == nil {
		clk = clock.Real{}
	}

	log := opts.Log
	if log == nil {
		log = slog.New(slog.NewJSONHandler(io.Discard, nil))
	}

	services, err := OpenServices(ctx, cfg.DataDir, clk, opts.Hasher)
	if err != nil {
		return nil, err
	}

	lock, err := datalock.Acquire(services.Layout.LockFile())
	if err != nil {
		_ = services.Close()

		return nil, fmt.Errorf("use the data folder %s: %w", cfg.DataDir, err)
	}

	// The time zone the owner chose is held before anything reads a marketplace, and the records' days are cut in it.
	if err := services.Settings.LoadZone(ctx); err != nil {
		return nil, errors.Join(err, lock.Release(), services.Close())
	}

	app := &App{
		Services: services, log: log, clock: clk, wait: opts.Wait, random: opts.Random, location: opts.Location, lock: lock,
		fulfilmentCentre: fcswitch.On(cfg.Test.FulfilmentCentre),
	}
	if app.location == nil {
		app.location = time.Local
	}

	app.lifetime, app.endLifetime = context.WithCancel(context.WithoutCancel(ctx))

	if err := app.assemble(ctx, opts); err != nil {
		return nil, errors.Join(err, app.Close())
	}

	return app, nil
}

func (a *App) assemble(ctx context.Context, opts Options) error {
	cfg := opts.Config

	key, err := secretbox.EnsureKey(ctx, a.Layout.KeyFile(), a.Store.Read())
	if err != nil {
		return fmt.Errorf("the key file: %w", err)
	}

	box, err := secretbox.New(key)
	if err != nil {
		return err
	}

	a.Vault = secretbox.NewVault(box, a.Store)

	registry, err := a.assembleMarketplaces(opts)
	if err != nil {
		return err
	}

	certificates := opts.Certificates
	if certificates == nil {
		certificates = defaultCertificate(cfg)
	}

	sources := []notices.Source{
		updatestate.Source{Dir: a.Layout.Dir},
		a.Backups, a.Accounts,
		purchase.Service{Store: a.Store, Settings: a.Settings, Zone: a.Zones, Clock: a.clock, Registry: registry},
		a.Engine,
	}
	if a.fulfilmentCentre {
		sources = append(sources, a.Exchange)
	}

	api, err := httpapi.New(httpapi.Deps{
		Info:         httpapi.Info{Version: opts.Version, Mode: cfg.Mode, FulfilmentCentre: a.fulfilmentCentre},
		Auth:         a.Auth,
		Settings:     a.Settings,
		Backups:      a.Backups,
		DataDir:      a.Layout.Dir,
		Certificates: certificates,
		Notices:      append(sources, opts.Notices...),
		Store:        a.Store,
		Marketplaces: registry,
		Accounts:     a.Accounts,
		Refresher:    a.Engine,
		Exchange:     a.Exchange,
		Hooks:        a.Notifications,
		Lifetime:     a.lifetime,
		Zone:         a.Zones,
		Clock:        a.clock,
		Log:          a.log,
		// Plain http reaches only a build for development and tests (with a domain, https is served even there).
		SecureCookie: !buildinfo.TestBuild || cfg.Domain != "",
		TrustProxy:   cfg.BehindProxy,
	})
	if err != nil {
		return fmt.Errorf("api: %w", err)
	}

	a.handler = a.routes(api, webui.New(opts.Files, opts.Web))

	return nil
}

// assembleMarketplaces builds what reads the marketplaces: the adapters, pointed at the fake marketplace when the
// configuration (or the gate given) names one; the outbound gate, which lists the adapters' hosts; the one caller, with
// the gate's client of the marketplaces; the engine; and the accounts.
func (a *App) assembleMarketplaces(opts Options) (*marketplace.Registry, error) {
	gate := opts.Gate

	testBase := opts.Config.Test.MarketplaceURL
	if gate != nil {
		testBase = gate.MarketplaceURL()
	}

	registry, err := adapters(testBase, a.clock, a.wait)
	if err != nil {
		return nil, err
	}

	if gate == nil {
		gate, err = outbound.New(outbound.Options{
			Version: opts.Version, MarketplaceURL: opts.Config.Test.MarketplaceURL, MarketplaceHosts: hostsOf(registry),
		})
		if err != nil {
			return nil, fmt.Errorf("the outbound gate: %w", err)
		}
	}

	client, err := gate.Client(outbound.PurposeMarketplace)
	if err != nil {
		return nil, err
	}

	logbook := journal.New(a.Store, a.clock, a.log)
	caller := sync.NewCaller(sync.CallerOptions{
		Client: client, Keys: a.Vault, Journal: logbook, Clock: a.clock, Wait: a.wait, Random: a.random, Log: a.log,
	})

	a.Engine = sync.NewEngine(sync.EngineOptions{
		Store: a.Store, Caller: caller, Registry: registry, Journal: logbook, Clock: a.clock, Log: a.log, Location: a.location,
		Zone:       a.Zones,
		ExchangeOn: func() bool { return a.fulfilmentCentre && a.Exchange != nil && a.Exchange.Filled() },
		NewLock:    opts.NewLock,
		Fork:       opts.Fork,
	})
	a.notified = notify.NewKicker()
	a.Notifications = notify.NewMarketplace(notify.Options{
		Store: a.Store, Registry: registry, Clock: a.clock, Kicker: a.notified, Version: opts.Version, Log: a.log,
	})

	if buildinfo.TestBuild {
		// A build for development and tests takes the notifications of a fake marketplace, which sends them from this machine;
		// a released wyo server takes them only from the networks each adapter declares.
		a.Notifications.AllowAlso(netip.MustParsePrefix("127.0.0.0/8"), netip.MustParsePrefix("::1/128"))
	}
	a.Accounts = accounts.New(accounts.Options{
		Store: a.Store, Keys: a.Vault, Engine: a.Engine, Registry: registry, Clock: a.clock, Log: a.log,
	})

	fcClient, err := gate.Client(outbound.PurposeFulfilment)
	if err != nil {
		return nil, err
	}

	a.Exchange = exchange.New(exchange.Options{
		Store: a.Store, Keys: a.Vault, Engine: a.Engine, Registry: registry, Gate: gate, Clock: a.clock, Log: a.log,
		Location: a.location,
		// A build for development and tests takes the fake fulfilment centre's plain http address.
		Dialer: fulfilment.Dialer{Caller: caller, HTTP: fcClient, AllowHTTP: buildinfo.TestBuild},
	})

	return registry, nil
}

// defaultCertificate is the state of the certificate when no part that obtains one reports it: behind the seller's web
// server that web server holds it; otherwise there is none.
func defaultCertificate(cfg config.Config) certstatus.Reporter {
	mode := certstatus.ModeNone
	if cfg.BehindProxy {
		mode = certstatus.ModeProxy
	}

	return certstatus.Fixed{Mode: mode, State: certstatus.StateNotApplicable, Domain: cfg.Domain}
}

// routes joins the pages that are not the API, the API, and the interface.
func (a *App) routes(api, web http.Handler) http.Handler {
	mux := http.NewServeMux()

	// /healthz says the process answers; /readyz says it can also work: its database is open and migrated.
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = io.WriteString(w, "ok\n")
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")

		if err := a.Store.Ready(r.Context()); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = io.WriteString(w, "not ready\n")

			return
		}

		_, _ = io.WriteString(w, "ok\n")
	})

	if buildinfo.TestBuild && a.fulfilmentCentre {
		// A build for development and tests runs the exchange's jobs at once on request, while the connection is switched
		// on: a browser test drives the exchange through the fakes without waiting for the jobs' periods. A released wyo
		// server has no such address.
		mux.HandleFunc("POST /__test/exchange/run", func(w http.ResponseWriter, r *http.Request) {
			if err := a.Exchange.RunNow(r.Context()); err != nil {
				a.log.Warn("the exchange's jobs run on request failed", "err", err)
			}

			w.WriteHeader(http.StatusNoContent)
		})
	}

	if buildinfo.TestBuild {
		// A build for development and tests also runs the readings of the orders on request, without the 5 minutes
		// «Обновить» waits between two presses: a browser test reads again what it changed in a fake marketplace.
		mux.HandleFunc("POST /__test/orders/run", func(w http.ResponseWriter, r *http.Request) {
			if err := a.Engine.RunOrders(r.Context()); err != nil {
				a.log.Warn("the readings of the orders run on request failed", "err", err)
			}

			w.WriteHeader(http.StatusNoContent)
		})

		// And the money documents (Plan 11), read once a day otherwise: the recent ones at once, and the next of the history.
		mux.HandleFunc("POST /__test/money/run", func(w http.ResponseWriter, r *http.Request) {
			if err := a.Engine.ReadMoneyNow(r.Context()); err != nil {
				a.log.Warn("the readings of the money documents run on request failed", "err", err)
			}

			w.WriteHeader(http.StatusNoContent)
		})

		// And the advertising (Plan 12), read once a day otherwise: the recent days at once, and the next window of the history.
		mux.HandleFunc("POST /__test/advertising/run", func(w http.ResponseWriter, r *http.Request) {
			if err := a.Engine.ReadAdvertisingNow(r.Context()); err != nil {
				a.log.Warn("the readings of the advertising run on request failed", "err", err)
			}

			w.WriteHeader(http.StatusNoContent)
		})
	}

	mux.Handle("/api/", api)
	// The fulfilment centre's signed notifications (the access table's one "signed" call).
	mux.Handle("/hooks/", api)
	// "/api" alone would otherwise be redirected to "/api/"; the interface's handler answers it with a refusal.
	mux.Handle("/api", web)
	mux.Handle("/", web)

	return mux
}

// Handler is the whole wyo server's handler.
func (a *App) Handler() http.Handler { return a.handler }

// Run serves on ln and runs the scheduled jobs beside it, until ctx ends. It returns nil after a clean stop.
func (a *App) Run(ctx context.Context, ln net.Listener) error {
	return a.RunWith(ctx, func(ctx context.Context) error { return Serve(ctx, ln, a.handler, a.log) })
}

// RunWith runs the scheduled jobs — the daily copy and the readings of the marketplaces — beside serve until serve
// returns; serve is how the handler is served (on one plain listener, or on ports 80 and 443 with the certificate the wyo
// server obtains itself).
func (a *App) RunWith(ctx context.Context, serve func(ctx context.Context) error) error {
	jobs, stop := context.WithCancel(ctx)
	defer stop()

	// While the connection is switched off the exchange is not started: the fulfilment centre's address of a filled
	// «Внешний API» never joins the outbound gate's list, and the notifications it announced are never read.
	if a.fulfilmentCentre {
		if err := a.Exchange.Start(jobs); err != nil {
			return err
		}
	}

	// The orders a marketplace's notification names are read a moment after it arrives, so that the notifications sent
	// together make one reading.
	go a.notified.Listen(jobs, a.wait, notifiedGather, a.Engine.ReadNotified, a.log)

	var group stdsync.WaitGroup

	group.Add(1)

	go func() {
		defer group.Done()

		_ = schedule.New(a.clock, a.random, a.wait, a.log).Run(jobs, a.Jobs()...)
	}()

	err := serve(ctx)

	stop()
	group.Wait()

	return err
}

// notifiedGather is how long the reading of notified orders waits after the first notification, for the ones sent with it.
const notifiedGather = 2 * time.Second

// Jobs are every scheduled job: the daily copy, the readings of the marketplaces and, only while the connection to a
// fulfilment centre is on, the exchange.
func (a *App) Jobs() []schedule.Job {
	jobs := append([]schedule.Job{a.Backups.Job(a.location)}, a.Engine.Jobs()...)
	if a.fulfilmentCentre {
		jobs = append(jobs, a.Exchange.Jobs()...)
	}

	return jobs
}

// Close ends the readings «Обновить» started, closes the database and lets the data folder's lock go; closing twice is
// harmless.
func (a *App) Close() error {
	a.closeOnce.Do(func() {
		a.endLifetime()

		if a.Engine != nil {
			a.Engine.Wait()
		}

		a.closeErr = errors.Join(a.Services.Close(), a.lock.Release())
	})

	return a.closeErr
}
