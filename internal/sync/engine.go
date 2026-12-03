package sync

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	stdsync "sync"
	"time"

	"github.com/prankyman/wyo/internal/clock"
	"github.com/prankyman/wyo/internal/journal"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/schedule"
	"github.com/prankyman/wyo/internal/store"
	"github.com/prankyman/wyo/internal/zone"
)

const (
	// Spread is the most a job's moment is shifted at random, only so that many installations do not ask in the same
	// second (rule R5).
	Spread = 10 * time.Second
	// RefreshEvery is how often «Обновить» is answered at most.
	RefreshEvery = 5 * time.Minute
	// failuresForNoConnection is how many failed readings in a row make an account «Нет связи».
	failuresForNoConnection = 5
	// expiringWithin is how long before its end a key makes the account «Ключ истекает».
	expiringWithin = 14 * 24 * time.Hour
)

// The periods of the jobs (plan 3 section C; the high-level plan, «How often it asks»).
const (
	ordersPeriod     = 30 * time.Minute
	warehousesPeriod = 24 * time.Hour
	// The catalogue every hour, read whole once a day; the stock of every place every 30 minutes, the names of the
	// marketplaces' own warehouses once a day (Plan 9, section E).
	productsPeriod = time.Hour
	wholeCatalogue = 24 * time.Hour
	stockPeriod    = 30 * time.Minute
	ownNamesPeriod = 24 * time.Hour
	keyCheckPeriod = 24 * time.Hour
)

var (
	// ErrTooSoon is «Обновить» pressed before RefreshEvery has passed.
	ErrTooSoon = errors.New("the orders were refreshed less than five minutes ago")
	// ErrUnknownMarketplace is a code no adapter has.
	ErrUnknownMarketplace = errors.New("no adapter has this code")
)

// EngineOptions builds an Engine.
type EngineOptions struct {
	Store    *store.Store
	Caller   *Caller
	Registry *marketplace.Registry
	Journal  *journal.Journal
	Clock    clock.Clock
	Log      *slog.Logger
	// Location is the installation's time zone: the journal is pruned at night there.
	Location *time.Location
	// Zone holds the time zone the owner chose (Plan 12, section J): a record's day is its moment's day there, read when the
	// record is written; nil is Moscow's.
	Zone *zone.Holder
	// ExchangeOn says whether «Внешний API» is filled; nil is never.
	ExchangeOn func() bool
	// NewLock makes an account's lock; nil makes a sync.Mutex. A made-up day of tests gives its own (daykit.Day.NewLock), so
	// that a reading waiting for its account's lock — held by another reading of the account that waits for its budget —
	// counts as waiting there.
	NewLock func() stdsync.Locker
	// Fork counts the goroutines a job starts for its accounts, n at once, as parties of a made-up day of tests (daykit.Day.Fork)
	// and gives the function each calls when it ends; nil counts nothing.
	Fork func(n int) func()
}

// RefreshState is when «Обновить» was last answered and when it may be again (zero: now).
type RefreshState struct {
	LastAt        time.Time
	NextAllowedAt time.Time
}

// Engine reads every account on its jobs' periods and on «Обновить».
type Engine struct {
	opts EngineOptions

	locksMu stdsync.Mutex
	locks   map[int64]stdsync.Locker // one reading of an account's orders at a time, per account
	// moneyLocks: one reading of an account's money documents at a time, apart from its other readings (Plan 11), because
	// it may wait minutes for its marketplace's budget.
	moneyLocks map[int64]stdsync.Locker
	// advertisingLocks: one reading of an account's advertising at a time, apart from its other readings (Plan 12).
	advertisingLocks map[int64]stdsync.Locker

	orders refresher
	stock  refresher
	sales  refresher
	runs   stdsync.WaitGroup

	// lastDue is when each account was last read by a job that reads at its adapter's own period (RunNewOrdersDue,
	// RunStatesDue), by the job's name and the account.
	dueMu   stdsync.Mutex
	lastDue map[dueKey]time.Time
}

// dueKey names one account's reading by one job.
type dueKey struct {
	job     string
	account int64
}

// NewEngine returns the engine.
func NewEngine(o EngineOptions) *Engine {
	if o.Location == nil {
		o.Location = time.UTC
	}

	return &Engine{
		opts: o, locks: map[int64]stdsync.Locker{}, moneyLocks: map[int64]stdsync.Locker{},
		advertisingLocks: map[int64]stdsync.Locker{}, lastDue: map[dueKey]time.Time{},
	}
}

// lockOf is the lock of an account's readings of orders: one at a time for each account, so an account that waits for
// its marketplace's budget never holds up another account's readings.
func (e *Engine) lockOf(accountID int64) stdsync.Locker { return e.lockIn(e.locks, accountID) }

// moneyLockOf is the lock of an account's readings of money documents: one at a time for each account, and none of them
// holds up the account's other readings while it waits for its marketplace's budget.
func (e *Engine) moneyLockOf(accountID int64) stdsync.Locker {
	return e.lockIn(e.moneyLocks, accountID)
}

// lockIn is an account's lock among locks, made at its first use (EngineOptions.NewLock).
func (e *Engine) lockIn(locks map[int64]stdsync.Locker, accountID int64) stdsync.Locker {
	e.locksMu.Lock()
	defer e.locksMu.Unlock()

	l := locks[accountID]
	if l == nil {
		l = e.newLock()
		locks[accountID] = l
	}

	return l
}

// Jobs are the engine's scheduled jobs: the orders every 30 minutes, the safety read of the accounts read by changes at
// their own periods (it wakes every minute), the warehouses and the key check once a day, the catalogue every hour, the
// stock, the deliveries on their way to the marketplaces' own warehouses (Plan 14) and the sales every 30 minutes, the money
// documents every 10 minutes (Plan 11: the recent ones once a day, the history a few at a time), the advertising every 10
// minutes (Plan 12: the recent days once a day, the history a window at a time), each shifted by up to Spread, the journal's
// nightly prune and the nightly prune of the record of stock (Plan 13).
func (e *Engine) Jobs() []schedule.Job {
	every := func(name string, period time.Duration, run func(context.Context) error) schedule.Job {
		return schedule.Job{Name: name, Plan: schedule.Every{Period: period, Spread: Spread}, Run: run}
	}

	return []schedule.Job{
		every("orders", ordersPeriod, e.runScheduledOrders),
		{Name: changesMark, Plan: schedule.Every{Period: time.Minute, Spread: Spread}, Run: e.RunChangesDue},
		every("warehouses", warehousesPeriod, e.RunWarehouses),
		every("products", productsPeriod, e.RunProducts),
		every("stock", stockPeriod, e.RunStock),
		every("supplies", stockPeriod, e.RunSupplies),
		every("sales", salesPeriod, e.RunSales),
		every("money", moneyPeriod, e.RunMoney),
		every("advertising", advertisingPeriod, e.RunAdvertising),
		every("key.check", keyCheckPeriod, e.RunKeyChecks),
		e.opts.Journal.Job(e.opts.Location),
		{Name: "stock.days.prune", Plan: schedule.Nightly{From: 3 * time.Hour, To: 4 * time.Hour, Loc: e.opts.Location}, Run: e.PruneStockDays},
	}
}

// KeyState is the state a key's end of life gives a working account: «Ключ истёк» from its end on, «Ключ истекает»
// in the 14 days before it, «Работает» otherwise or when the key names no end.
func KeyState(expiresAt, now time.Time) marketplace.AccountState {
	switch {
	case expiresAt.IsZero():
		return marketplace.AccountWorking
	case !now.Before(expiresAt):
		return marketplace.AccountKeyExpired
	case expiresAt.Sub(now) <= expiringWithin:
		return marketplace.AccountKeyExpiring
	default:
		return marketplace.AccountWorking
	}
}

// running says whether an account is read: not switched off and its key neither refused nor ended.
func running(a store.Account) bool {
	switch marketplace.AccountState(a.State) {
	case marketplace.AccountWorking, marketplace.AccountKeyExpiring, marketplace.AccountNoConnection:
		return true
	case marketplace.AccountKeyExpired, marketplace.AccountKeyRefused, marketplace.AccountDisabled:
	}

	return false
}

// Refresh is «Обновить»: the three order jobs of every working account, started at once under ctx (the wyo server's
// own lifetime, not a request's), at most once in RefreshEvery. Too soon, it answers ErrTooSoon with the moment it may.
func (e *Engine) Refresh(ctx context.Context) (RefreshState, error) {
	return e.startRefresh(ctx, &e.orders, e.RunOrders, "the refresh of the orders failed")
}

// RefreshState says when «Обновить» of the orders was last answered and, while it may not be pressed, when it may.
func (e *Engine) RefreshState() RefreshState { return e.orders.state(e.opts.Clock.Now()) }

// RefreshStock is «Обновить» on «Остатки»: it reads the catalogue, then the stock of every place of every running account and
// then the deliveries on their way to the marketplaces' own warehouses (Plan 14), at once, in the background, at most once in
// RefreshEvery, apart from the orders' «Обновить»; earlier it answers ErrTooSoon.
func (e *Engine) RefreshStock(ctx context.Context) (RefreshState, error) {
	return e.startRefresh(ctx, &e.stock, func(ctx context.Context) error {
		if err := e.RunProducts(ctx); err != nil {
			return err
		}

		if err := e.RunStock(ctx); err != nil {
			return err
		}

		return e.RunSupplies(ctx)
	}, "the refresh of the stock failed")
}

// StockRefreshState says when «Обновить» on «Остатки» was last answered and, while it may not be pressed, when it may.
func (e *Engine) StockRefreshState() RefreshState { return e.stock.state(e.opts.Clock.Now()) }

// startRefresh starts a reading for one «Обновить» when its refresher lets it.
func (e *Engine) startRefresh(ctx context.Context, r *refresher, run func(context.Context) error, failed string) (RefreshState, error) {
	state, err := r.take(e.opts.Clock.Now())
	if err != nil {
		return state, err
	}

	e.runs.Add(1)

	go func() {
		defer e.runs.Done()

		if err := run(ctx); err != nil {
			e.opts.Log.Error(failed, "err", err)
		}
	}()

	return state, nil
}

// refresher lets one «Обновить» be answered at most once in RefreshEvery: the one rule of every «Обновить».
type refresher struct {
	mu   stdsync.Mutex
	last time.Time
}

// take answers a press at now: ErrTooSoon with the moment it may be pressed, or the press taken.
func (r *refresher) take(now time.Time) (RefreshState, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if !r.last.IsZero() && now.Before(r.last.Add(RefreshEvery)) {
		return RefreshState{LastAt: r.last, NextAllowedAt: r.last.Add(RefreshEvery)}, ErrTooSoon
	}

	r.last = now

	return RefreshState{LastAt: now, NextAllowedAt: now.Add(RefreshEvery)}, nil
}

// state says when the press was last taken and, while another may not be, when it may.
func (r *refresher) state(now time.Time) RefreshState {
	r.mu.Lock()
	defer r.mu.Unlock()

	state := RefreshState{LastAt: r.last}

	if next := r.last.Add(RefreshEvery); !r.last.IsZero() && now.Before(next) {
		state.NextAllowedAt = next
	}

	return state
}

// Wait waits for the readings Refresh started.
func (e *Engine) Wait() { e.runs.Wait() }

// account is an account with its adapter, ready to be read.
type account struct {
	row     store.Account
	adapter marketplace.Adapter
	conn    func(job string) marketplace.Conn
}

// runningAccounts lists the accounts that are read now. An account whose key has ended becomes «Ключ истёк» here and is
// left out.
func (e *Engine) runningAccounts(ctx context.Context) ([]account, error) {
	rows, err := e.opts.Store.Read().Accounts(ctx)
	if err != nil {
		return nil, fmt.Errorf("list the accounts: %w", err)
	}

	now := e.opts.Clock.Now()

	var list []account

	for _, row := range rows {
		adapter, known := e.opts.Registry.Get(row.Marketplace)
		if !known || !running(row) {
			continue
		}

		if KeyState(row.KeyExpiresAt, now) == marketplace.AccountKeyExpired {
			e.write(ctx, func(q *store.Queries) error {
				return q.SetAccountState(ctx, row.ID, string(marketplace.AccountKeyExpired))
			})

			continue
		}

		list = append(list, account{row: row, adapter: adapter, conn: e.connOf(row, adapter)})
	}

	return list, nil
}

func (e *Engine) connOf(row store.Account, adapter marketplace.Adapter) func(job string) marketplace.Conn {
	return func(job string) marketplace.Conn { return e.opts.Caller.Conn(targetOf(row, adapter, job)) }
}

func targetOf(row store.Account, adapter marketplace.Adapter, job string) Target {
	return Target{
		Adapter: adapter, AccountID: row.ID, Test: row.Test, Job: job, SecretName: row.SecretName, Missing: row.MissingCategories,
		Profile: row.SellerProfileID,
	}
}

// Conn gives what reaching an account's marketplace for one job takes: the account, its adapter and the caller's Conn.
// ErrUnknownMarketplace when no adapter has the account's code.
func (e *Engine) Conn(ctx context.Context, accountID int64, job string) (store.Account, marketplace.Adapter, marketplace.Conn, error) {
	row, err := e.opts.Store.Read().Account(ctx, accountID)
	if err != nil {
		return store.Account{}, nil, marketplace.Conn{}, err
	}

	adapter, known := e.opts.Registry.Get(row.Marketplace)
	if !known {
		return store.Account{}, nil, marketplace.Conn{}, ErrUnknownMarketplace
	}

	return row, adapter, e.connOf(row, adapter)(job), nil
}

// write runs a change of the database; a failure is logged, because a job goes on with the other accounts.
func (e *Engine) write(ctx context.Context, fn func(q *store.Queries) error) {
	if err := e.opts.Store.Do(ctx, fn); err != nil {
		e.opts.Log.Error("the synchronisation could not write the database", "err", err)
	}
}

// part is one contract part read for one account.
type part struct {
	capability marketplace.Capability
	run        func(ctx context.Context, a account) error
}

// RunOrders reads the new orders, the states of the open ones, the orders feed and the changed orders of every running
// account: «Обновить» asks it.
func (e *Engine) RunOrders(ctx context.Context) error {
	return e.forEachLocked(ctx, []part{
		{capability: marketplace.OrdersNew, run: e.takeNewOrders},
		{capability: marketplace.OrdersStates, run: e.takeStates},
		{capability: marketplace.OrdersFeed, run: e.takeFeed},
		{capability: marketplace.OrdersChanges, run: e.takeChanges},
	}, nil)
}

// runScheduledOrders is RunOrders on its 30 minutes, without the changed orders: the safety read keeps their own periods
// (RunChangesDue), so that a marketplace whose notifications work is not asked more often than it needs.
func (e *Engine) runScheduledOrders(ctx context.Context) error {
	return e.forEachLocked(ctx, []part{
		{capability: marketplace.OrdersNew, run: e.takeNewOrders},
		{capability: marketplace.OrdersStates, run: e.takeStates},
		{capability: marketplace.OrdersFeed, run: e.takeFeed},
	}, nil)
}

// RunNewOrders reads only the new orders of every running account: the exchange with a fulfilment centre asks it every
// minute while «Внешний API» is filled.
func (e *Engine) RunNewOrders(ctx context.Context) error {
	return e.forEachLocked(ctx, []part{{capability: marketplace.OrdersNew, run: e.takeNewOrders}}, nil)
}

// RunStates reads only the states of the open orders of every running account: the exchange asks it every 5 minutes
// while «Внешний API» is filled, so that a cancellation is passed on.
func (e *Engine) RunStates(ctx context.Context) error {
	return e.forEachLocked(ctx, []part{{capability: marketplace.OrdersStates, run: e.takeStates}}, nil)
}

// The periods a marketplace's new orders and states are read at while «Внешний API» is filled, when its adapter names none
// (the high-level plan, «How often it asks»).
const (
	defaultOrdersPeriod = time.Minute
	defaultStatesPeriod = 5 * time.Minute
)

// RunNewOrdersDue is RunNewOrders for the accounts whose adapter's own period (Description.OrdersPeriod, a minute when it names
// none) has passed since their last reading by this call. The job wakes every minute; an account that is asked less often is
// left for a later wake-up.
func (e *Engine) RunNewOrdersDue(ctx context.Context) error {
	due := e.due("new", defaultOrdersPeriod, func(d marketplace.Description) time.Duration { return d.OrdersPeriod })

	return e.forEachLocked(ctx, []part{{capability: marketplace.OrdersNew, run: e.takeNewOrders}}, due)
}

// RunStatesDue is RunStates for the accounts whose adapter's own period (Description.StatesPeriod, 5 minutes when it names
// none) has passed since their last reading by this call.
func (e *Engine) RunStatesDue(ctx context.Context) error {
	due := e.due("states", defaultStatesPeriod, func(d marketplace.Description) time.Duration { return d.StatesPeriod })

	return e.forEachLocked(ctx, []part{{capability: marketplace.OrdersStates, run: e.takeStates}}, due)
}

// due is the filter of a job that reads each account at its adapter's period. The moment of a wake-up is shifted by up to
// Spread, so an account is read when its period less Spread has passed.
func (e *Engine) due(job string, fallback time.Duration, periodOf func(marketplace.Description) time.Duration) func(account) bool {
	return func(a account) bool {
		period := periodOf(a.adapter.Describe())
		if period <= 0 {
			period = fallback
		}

		now := e.opts.Clock.Now()
		key := dueKey{job: job, account: a.row.ID}

		e.dueMu.Lock()
		defer e.dueMu.Unlock()

		if last, read := e.lastDue[key]; read && now.Sub(last) < period-Spread {
			return false
		}

		e.lastDue[key] = now

		return true
	}
}

// RunWarehouses reads the warehouses of every running account.
func (e *Engine) RunWarehouses(ctx context.Context) error {
	accounts, err := e.runningAccounts(ctx)
	if err != nil {
		return err
	}

	for _, a := range accounts {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		e.read(ctx, a, []part{{capability: marketplace.WarehousesRead, run: e.takeWarehouses}})
	}

	return ctx.Err()
}

// forEachLocked reads the parts of every running account, each account at the same time as the others and under its own
// lock (lockOf): a reading of an account waits only for another reading of the same account. When due is given, an account
// it refuses is left out.
func (e *Engine) forEachLocked(ctx context.Context, parts []part, due func(account) bool) error {
	return e.forEachLockedBy(ctx, parts, due, e.lockOf)
}

// forEachLockedBy is forEachLocked under the locks lockOf gives.
func (e *Engine) forEachLockedBy(ctx context.Context, parts []part, due func(account) bool, lockOf func(int64) stdsync.Locker) error {
	accounts, err := e.runningAccounts(ctx)
	if err != nil {
		return err
	}

	var (
		wg   stdsync.WaitGroup
		read []account
	)

	for _, a := range accounts {
		if due == nil || due(a) {
			read = append(read, a)
		}
	}

	done := e.fork(len(read))

	for _, a := range read {
		wg.Go(func() {
			defer done()

			lock := lockOf(a.row.ID)

			lock.Lock()
			defer lock.Unlock()

			if ctx.Err() == nil {
				e.read(ctx, a, parts)
			}
		})
	}

	wg.Wait()

	return ctx.Err()
}

// fork counts the goroutines a job starts for its accounts (EngineOptions.Fork); without it, nothing.
func (e *Engine) fork(n int) func() {
	if e.opts.Fork == nil {
		return func() {}
	}

	return e.opts.Fork(n)
}

// newLock makes an account's lock: EngineOptions.NewLock's, or a sync.Mutex.
func (e *Engine) newLock() stdsync.Locker {
	if e.opts.NewLock == nil {
		return &stdsync.Mutex{}
	}

	return e.opts.NewLock()
}

// read reads the parts of one account one after another. One reading of an account ends as one success, one failure, a
// stop (a refusal that stops the account's jobs: nothing more is asked of it) or a limit to wait out.
func (e *Engine) read(ctx context.Context, a account, parts []part) {
	result := readOK

	for _, p := range parts {
		if !a.adapter.Describe().Supports(p.capability) || !a.adapter.Capable(p.capability, a.row.Test) {
			continue
		}

		if err := p.run(ctx, a); err != nil {
			result = max(result, e.classify(ctx, a, p.capability, err))
		}

		if result == readStopped {
			break
		}
	}

	e.settle(ctx, a, result)
}
