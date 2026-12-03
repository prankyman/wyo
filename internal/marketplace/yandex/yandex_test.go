package yandex_test

import (
	"fmt"
	"net/http"
	"net/netip"
	"slices"
	"strconv"
	stdsync "sync"
	"testing"
	"time"

	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/contracttest"
	"github.com/prankyman/wyo/internal/marketplace/yandex"
	"github.com/prankyman/wyo/internal/testkit/synckit"
)

func TestTheAdapterKeepsTheContractAgainstTheFake(t *testing.T) {
	t.Parallel()

	r := newRig(t)

	// The shipments a case made, by each of their orders: the control calls that follow name the shipment by its number.
	var shipments stdsync.Map

	// The returns a case made, by their orders: the notification of a return names the return by its number.
	var returns stdsync.Map

	// The keys the suite asked for that lack the level of supplies: the engine gives such a key's connection the category it lacks.
	var lacking stdsync.Map

	shipmentOf := func(orders []string) int64 {
		id, _ := shipments.Load(orders[0])

		number, _ := id.(int64)

		return number
	}

	contracttest.RunAdapterContract(t, contracttest.Fixture{
		Adapter:          r.adapter,
		Now:              synckit.Noon(),
		ProfileFromCheck: true,
		Key:              func(t *testing.T) map[string]string { return r.key(t) },
		Conn: func(t *testing.T, key map[string]string) marketplace.Conn {
			if _, lacks := lacking.Load(key["api_key"]); lacks {
				return r.conn(t, key, "supplies")
			}

			return r.conn(t, key)
		},
		NewOrder: func(t *testing.T, key map[string]string) string { return r.order(t, key, map[string]any{}) },
		CancelOrder: func(t *testing.T, key map[string]string, number string) {
			var id int64
			_, _ = fmt.Sscan(number, &id)
			r.control(t, key, "/__control/orders/cancel", map[string]any{"order_id": id, "substatus": "USER_CHANGED_MIND"})
		},
		NewTestOrder: func(t *testing.T, key map[string]string) string { return r.order(t, key, map[string]any{"fake": true}) },
		OrderNotification: func(number string) []byte {
			return []byte(`{"notificationType":"ORDER_CREATED","campaignId":5001,"orderId":` + number + `,"createdAt":"2026-11-18T09:00:00Z","items":[]}`)
		},
		PingNotification: func() []byte { return []byte(`{"notificationType":"PING","time":"2026-11-18T09:00:00Z"}`) },

		// The parts of Plan 8.
		NewMarkedOrder: func(t *testing.T, key map[string]string) string {
			return r.order(t, key, map[string]any{"items": []map[string]any{item("SHIRT", 2, "CIS")}})
		},
		SetVerdict: func(t *testing.T, key map[string]string, number string, kind marketplace.VerdictKind) {
			status := map[marketplace.VerdictKind]string{
				marketplace.VerdictAccepted: "OK", marketplace.VerdictPending: "IN_PROGRESS", marketplace.VerdictRefused: "INVALID",
				marketplace.VerdictAgain: "FAILED",
			}[kind]
			r.control(t, key, "/__control/orders/verdict", map[string]any{"order_id": orderID(t, number), "status": status})
		},
		ExtraVerdicts: []marketplace.VerdictKind{marketplace.VerdictAgain},
		// Яндекс Маркет has no word for «unfinished»: a check that is not over is pending.
		NoVerdicts: []marketplace.VerdictKind{marketplace.VerdictUnfinished},
		NeedsOtherIdentifier: func(t *testing.T, key map[string]string) (string, string) {
			return r.order(t, key, map[string]any{"items": []map[string]any{item("SHIRT", 1, "UIN")}}), marketplace.IdentifierUIN
		},
		LabelSizes:      []marketplace.LabelSize{{WidthMM: 58, HeightMM: 40}, {WidthMM: 40, HeightMM: 58}, {WidthMM: 75, HeightMM: 120}, {WidthMM: 210, HeightMM: 297}},
		UnsupportedSize: marketplace.LabelSize{WidthMM: 100, HeightMM: 100},
		NewCourierOrder: func(t *testing.T, key map[string]string) string {
			return r.order(t, key, map[string]any{"campaign_id": shopExpress, "program_type": "EXPRESS"})
		},
		ExpectCourierCode: func(t *testing.T, key map[string]string, number, code string, attempts int, replacing bool) {
			r.control(t, key, "/__control/orders/courier-code",
				map[string]any{"order_id": orderID(t, number), "code": code, "attempts_left": attempts, "need_update": replacing})
		},
		// The parts of Plan 9. A product's number is its article; a number in a warehouse of the seller is one of AVAILABLE, and one in
		// a warehouse of Яндекс Маркет is read as AVAILABLE too (the first shop of FBY at the fake).
		Stock: contracttest.StockFixture{
			PageSize: 100,
			NewProduct: func(t *testing.T, key map[string]string, p marketplace.Product) string {
				r.control(t, key, "/__control/products", map[string]any{"offer_id": p.Article, "name": p.Name, "barcodes": p.Barcodes})

				return p.Article
			},
			RemoveProduct: func(t *testing.T, key map[string]string, number string) {
				r.control(t, key, "/__control/products/remove", map[string]any{"offer_id": number})
			},
			SetStock: func(t *testing.T, key map[string]string, own bool, warehouse, product string, count int64) {
				id, err := strconv.Atoi(warehouse)
				if err != nil {
					t.Fatalf("the warehouse number %q is not a number", warehouse)
				}

				if own {
					r.control(t, key, "/__control/stock/own", map[string]any{
						"warehouse_id": id, "warehouse_name": "Склад Маркета " + warehouse, "offer_id": product, "stocks": map[string]int64{"AVAILABLE": count},
					})

					return
				}

				r.control(t, key, "/__control/stock", map[string]any{"warehouse_id": id, "offer_id": product, "stocks": map[string]int64{"AVAILABLE": count}})
			},
			OwnWarehouse: "9001",
		},

		// The parts of Plan 10. A sale is an order of two shirts delivered with its prices and one fee; Яндекс Маркет has the refusals
		// before receipt, a test order and a change of the fees, and has no daily reading.
		Sales: contracttest.SalesFixture{
			Sell: func(t *testing.T, key map[string]string) string { return r.sold(t, key) },
			Return: func(t *testing.T, key map[string]string, order string) {
				id := r.returnOf(t, key, order, nil)
				r.moveReturn(t, key, id, nil)
				returns.Store(order, id)
			},
			Refuse: func(t *testing.T, key map[string]string) string {
				order := r.order(t, key, map[string]any{})
				r.returnOf(t, key, order, map[string]any{"type": "UNREDEEMED", "amount": "0"})

				return order
			},
			Change: func(t *testing.T, key map[string]string, order string) {
				r.control(t, key, "/__control/sales/fees", map[string]any{"order_id": orderID(t, order), "fees": []map[string]any{{"type": "FEE", "actual": "200"}}})
			},
			SellTest: func(t *testing.T, key map[string]string) string {
				order := r.order(t, key, map[string]any{"fake": true})
				r.deliver(t, key, order, shirts())

				return order
			},
			SellWithoutPayout: func(t *testing.T, key map[string]string) string {
				order := r.order(t, key, map[string]any{})
				r.deliver(t, key, order, nil)

				return order
			},
			ReturnNotification: func(t *testing.T, key map[string]string, order string) []byte {
				id, _ := returns.Load(order)

				return []byte(fmt.Sprintf(`{"notificationType":"ORDER_RETURN_CREATED","campaignId":%d,"orderId":%s,"returnId":%d,"returnType":"RETURN","items":[],"createdAt":"2026-11-18T09:00:00Z"}`,
					shopFBS, order, id))
			},
		},

		// The part of Plan 11. The report puts the money of a delivered order in the sheets of its services; Яндекс Маркет gives no payout
		// of a sale in it (the wyo server works it out), so there is no way to leave it out; a cabinet without the subscription «Медиум»
		// is refused the days older than 90 days.
		Money: contracttest.MoneyFixture{
			Settle: func(t *testing.T, key map[string]string, order string) { r.settle(t, key, order) },
			Correct: func(t *testing.T, key map[string]string, order string) {
				r.control(t, key, "/__control/money/correct", map[string]any{"order_id": orderID(t, order)})
			},
			RefuseOld: func(t *testing.T, key map[string]string) time.Time {
				out := r.control(t, key, "/__control/money/old", map[string]any{})

				earliest, err := time.Parse("2006-01-02", fmt.Sprint(out["earliest"]))
				if err != nil {
					t.Fatalf("the first day the cabinet may ask for: %v", out)
				}

				return earliest
			},
		},

		// The statistics of the advertising (Plan 13, section I): a campaign of the boost of shows that has its numbers on the day. The
		// reading gives no spend (the money is the services report's). A key without the financial level is the account's own check:
		// the Conn of the suite does not mark it, so it is tried in the adapter's own test.
		Advertising: contracttest.AdvertisingFixture{
			StatsOnly: true,
			Advertise: func(t *testing.T, key map[string]string, day string) string {
				r.control(t, key, "/__control/advertising/stats", map[string]any{
					"report": "shows_boost", "day": day, "campaign": "88001", "name": "Буст показов", "shows": 1200, "clicks": 45, "orders": 3, "order_sum": 450000,
				})

				return "88001"
			},
			RefuseOld: func(t *testing.T, key map[string]string) time.Time {
				out := r.control(t, key, "/__control/money/old", map[string]any{})

				earliest, err := time.Parse("2006-01-02", fmt.Sprint(out["earliest"]))
				if err != nil {
					t.Fatalf("the first day the cabinet may ask for: %v", out)
				}

				return earliest
			},
		},

		// The part of Plan 14: a delivery is a supply request of the shop of FBY, made to Яндекс Маркет's own warehouse. A key without the
		// level of supplies is the account's own check, which gives the engine's Conn the category it lacks: the suite's Conn is told
		// here which keys lack it.
		Supplies: contracttest.SuppliesFixture{
			NewDelivery: func(t *testing.T, key map[string]string, d contracttest.DeliverySpec) string {
				status := "ARRIVED_TO_SERVICE"
				if d.Stage == marketplace.StagePlanned {
					status = "CREATED"
				}

				return r.supply(t, key, map[string]any{
					"offer_id": d.Product, "units": d.Units, "status": status, "day": d.Day,
					"warehouse_id": 9001, "warehouse_name": "Склад Маркета 9001",
				})
			},
			Accept: func(t *testing.T, key map[string]string, number string, units int64) {
				id, err := strconv.ParseInt(number, 10, 64)
				if err != nil {
					t.Fatalf("the delivery number %q is not a number", number)
				}

				r.control(t, key, "/__control/supplies/accept", map[string]any{"request_id": id, "units": units})
			},
			Lacking: func(t *testing.T) map[string]string {
				key := r.key(t, scopes("INVENTORY_AND_ORDER_PROCESSING_READ_ONLY", "OFFERS_AND_CARDS_MANAGEMENT_READ_ONLY"))
				lacking.Store(key["api_key"], true)

				return key
			},
		},

		ShipmentKinds: []string{"WITHDRAW", "IMPORT"},
		MakeShipment: func(t *testing.T, key map[string]string, spec contracttest.ShipmentSpec) {
			warehouse, _ := strconv.ParseInt(spec.Warehouse, 10, 64)

			var ids []int64
			for _, n := range spec.Orders {
				ids = append(ids, orderID(t, n))
			}

			out := r.control(t, key, "/__control/shipments", map[string]any{
				"warehouse_id": warehouse, "date": spec.Day.Format("2006-01-02"), "kind": spec.Kind, "order_ids": ids,
			})

			id, _ := out["shipment_id"].(float64)
			for _, n := range spec.Orders {
				shipments.Store(n, int64(id))
			}
		},
		PassCutoff: func(t *testing.T, key map[string]string, orders []string) {
			r.control(t, key, "/__control/shipments/update", map[string]any{"shipment_id": shipmentOf(orders), "cutoff_passed": true})
		},
		ExcludeFromShipment: func(t *testing.T, key map[string]string, orders []string) {
			var ids []int64
			for _, n := range orders {
				ids = append(ids, orderID(t, n))
			}

			r.control(t, key, "/__control/shipments/update", map[string]any{"shipment_id": shipmentOf(orders), "excluding_order_ids": ids})
		},
	})
}

func TestTheAdapterDescribesItsLimitsHostsAndProgramHeader(t *testing.T) {
	t.Parallel()

	a := yandex.New(yandex.Options{})
	d := a.Describe()

	if d.Code != "yandex" || d.Mark != "yellow" || d.MaxInFlight != 4 || d.ProgramHeader != "X-Market-Integration" || !d.GivesDeadline ||
		len(d.KeyFields) != 1 || d.KeyFields[0].Name != "api_key" || !d.KeyFields[0].Secret {
		t.Fatalf("the description: %+v", d)
	}

	for _, c := range []marketplace.Capability{
		marketplace.ProductsRead, marketplace.StockRead, marketplace.SalesRead, marketplace.SalesNamed,
		marketplace.OrdersPack, marketplace.OrdersReady, marketplace.LabelsFetch, marketplace.CodesVerdict, marketplace.OrdersCourierCode,
		marketplace.HandoverGroup, marketplace.HandoverClose, marketplace.HandoverDocuments, marketplace.MoneyRead, marketplace.AdvertisingRead,
		marketplace.SuppliesRead,
	} {
		if !d.Supports(c) {
			t.Errorf("the adapter does not claim %s", c)
		}
	}

	if !d.CodesInPack || !d.CodesReplace || !d.BatchFound || !slices.Equal(d.CourierSchemes, []marketplace.Scheme{marketplace.SchemeExpress}) ||
		!slices.Equal(d.HandoverSteps, []string{marketplace.StepBatch, marketplace.StepMove, marketplace.StepClose, marketplace.StepDocuments}) ||
		!slices.Equal(d.WaitStatuses, []string{"UNPAID", "PENDING"}) {
		t.Errorf("the description of the writing half: %+v", d)
	}

	// The units on their way are read from the supply requests: a key without the level of supplies shows none of them.
	if d.OnTheWayInStock || d.OnTheWayCategory != "supplies" {
		t.Errorf("the units on the way: in the stock %v, the key's category %q; want read from the requests, the category supplies", d.OnTheWayInStock, d.OnTheWayCategory)
	}

	if _, ok := any(a).(marketplace.SuppliesReader); !ok {
		t.Error("the adapter reads the deliveries")
	}

	if d.SalesHistory != 365*24*time.Hour || d.OwnOrdersWindow != 0 {
		t.Errorf("the history of sales is %v and the window of own orders %v, want 365 days and none", d.SalesHistory, d.OwnOrdersWindow)
	}

	if _, ok := any(a).(marketplace.SalesWindowReader); !ok {
		t.Error("the adapter reads its history by windows")
	}

	if _, ok := any(a).(marketplace.MoneyReader); !ok {
		t.Error("the adapter reads the money documents")
	}

	if d.MoneyHistory != 365*24*time.Hour || d.MoneyPerReading != 1 || !d.MoneyByDays {
		t.Errorf("the money documents: %v back, %d a reading, replacing the days %v; want 365 days, one, and replacing the days", d.MoneyHistory, d.MoneyPerReading, d.MoneyByDays)
	}

	if hosts := a.Hosts(); len(hosts) != 1 || hosts[0] != "api.partner.market.yandex.ru" {
		t.Fatalf("hosts %v", hosts)
	}

	hourly := map[string]int{
		"/v2/auth/token": 100, "/v2/campaigns": 1000, "/v1/businesses/{businessId}/orders": 10000,
		"/v3/businesses/{businessId}/warehouses": 100,
		// The four methods of Plan 9 that are counted by the hour (the other two are counted by the minute, below).
		"/v2/warehouses": 100, "/v2/businesses/{businessId}/warehouses": 100,
		// The three methods of Plan 10, with the limit of each description file (x-resource-limit-config).
		"/v2/campaigns/{campaignId}/stats/orders":                        10000,
		"/v2/campaigns/{campaignId}/returns":                             5000,
		"/v2/campaigns/{campaignId}/orders/{orderId}/returns/{returnId}": 7000,
		// The nine methods of Plan 8, with the limit of each description file (x-resource-limit-config).
		"/v2/campaigns/{campaignId}/orders/{orderId}/boxes":                                               10000,
		"/v2/campaigns/{campaignId}/orders/{orderId}/identifiers/status":                                  1000,
		"/v2/campaigns/{campaignId}/orders/{orderId}/delivery/shipments/{shipmentId}/boxes/{boxId}/label": 10000,
		"/v2/campaigns/{campaignId}/orders/{orderId}/status":                                              10000,
		"/v2/campaigns/{campaignId}/orders/{orderId}/verifyEac":                                           10000,
		"/v2/campaigns/{campaignId}/first-mile/shipments":                                                 200,
		"/v2/campaigns/{campaignId}/first-mile/shipments/{shipmentId}":                                    200,
		"/v2/campaigns/{campaignId}/first-mile/shipments/{shipmentId}/confirm":                            200,
		"/v2/campaigns/{campaignId}/first-mile/shipments/{shipmentId}/act":                                200,
		// The two methods of Plan 14, with the limit of each description file (x-resource-limit-config).
		"/v2/campaigns/{campaignId}/supply-requests":       1000,
		"/v2/campaigns/{campaignId}/supply-requests/items": 1000,
	}

	// The requests that change something at Яндекс Маркет, and so are never repeated blindly: the boxes, the status, the
	// courier's code and the confirmation of a shipment. The other five of Plan 8 only read or make a file.
	writes := []string{
		"PUT /v2/campaigns/{campaignId}/orders/{orderId}/boxes", "PUT /v2/campaigns/{campaignId}/orders/{orderId}/status",
		"PUT /v2/campaigns/{campaignId}/orders/{orderId}/verifyEac", "POST /v2/campaigns/{campaignId}/first-mile/shipments/{shipmentId}/confirm",
	}

	// The limits counted by the minute: getOfferMappings 100 calls, getStocksOnPartnerWarehouses 500 calls and getStocks 100 000
	// products, which at a page of 100 products is 1 000 calls.
	minutely := map[string]int{
		"/v2/businesses/{businessId}/offer-mappings": 100, "/v3/businesses/{businessId}/offers/stocks": 500, "/v2/campaigns/{campaignId}/offers/stocks": 1000,
	}

	if len(a.Routes()) != 29 {
		t.Errorf("%d routes, want the twenty-one methods of the five readings, the four of Plan 9, the three of Plan 10 and the nine of Plan 8, the two of Plan 11, the three statistics reports of Plan 13, the two of Plan 14 and the file of a report", len(a.Routes()))
	}

	// The two methods of Plan 11. A report is one in two minutes (one request in a window of two minutes, so a burst of one that fills
	// again every two minutes), and the state of a report 100 a minute.
	const (
		generate = "/v2/reports/united-marketplace-services/generate"
		info     = "/v2/reports/info/{reportId}"
		file     = "/{file...}"
	)

	// The three statistics reports of Plan 13 are reports as well: the same limit, the same group, one budget.
	generates := []string{generate, "/v2/reports/shows-boost/generate", "/v2/reports/boost-consolidated/generate", "/v2/reports/shelf-statistics/generate"}

	minutely[info] = 100

	for _, route := range a.Routes() {
		if route.Write != slices.Contains(writes, route.Method+" "+route.Template) || route.NoKey != (route.Template == file) || route.Host != "api.partner.market.yandex.ru" {
			t.Errorf("%s %s: writes %v, without a key %v, host %q: want only the four listed to write, only the file of a report without a key, and every route on the host of the API", route.Method, route.Template, route.Write, route.NoKey, route.Host)
		}

		if route.Template == file && (route.Method != http.MethodGet || route.Write) {
			t.Errorf("%s %s: the file of a report is only read", route.Method, route.Template)
		}

		l, ok := a.Limit(route.Group, false)
		if !ok || l.LimitStatus != 420 || !l.RetryIsDate || !l.ServerErrorFree || l.ErrorCost != 1 ||
			l.RemainingHeader != "X-RateLimit-Resource-Remaining" || l.RetryHeader != "X-RateLimit-Resource-Until" {
			t.Errorf("the limit group of %s: %+v, %v", route.Template, l, ok)
		}

		if slices.Contains(generates, route.Template) {
			if route.Group != "report" || l.Burst != 1 || l.Interval != 2*time.Minute {
				t.Errorf("the limit of a report is %+v, want one request that fills again every two minutes", l)
			}

			continue
		}

		if route.Template == file {
			// The limit of the file of a report is not documented (YSM, «Not documented» 1): the adapter's own, one a second.
			if l.Burst < 1 || l.Interval != time.Second {
				t.Errorf("the limit of the file of a report is %+v, want one a second", l)
			}

			continue
		}

		window, amount := time.Hour, hourly[route.Template]
		if perMinute, ok := minutely[route.Template]; ok {
			window, amount = time.Minute, perMinute
		}

		if most := l.Burst + int(window/l.Interval); most > amount || most < amount*9/10 {
			t.Errorf("%s: at most %d calls in a %v, want at most %d and close to it", route.Template, most, window, amount)
		}
	}

	h := http.Header{}
	a.Authorize(h, marketplace.Key{"api_key": "the-key"})

	if h.Get("Api-Key") != "the-key" || len(h) != 1 {
		t.Fatalf("Authorize: %v", h)
	}

	code, text := a.ErrorOf(http.StatusForbidden, []byte(`{"status":"ERROR","errors":[{"code":"FORBIDDEN","message":"API for campaign 5 disabled"}]}`))
	if code != "FORBIDDEN" || text != "API for campaign 5 disabled" {
		t.Fatalf("ErrorOf = %q, %q", code, text)
	}

	if code, text := a.ErrorOf(http.StatusBadGateway, []byte("bad gateway")); code != "" || text != "bad gateway" {
		t.Fatalf("ErrorOf of a body that is not Яндекс Маркет's = %q, %q", code, text)
	}

	for _, ip := range []string{"5.45.207.1", "141.8.142.100", "5.255.253.127"} {
		if !contains(a.NotificationNetworks(), netip.MustParseAddr(ip)) {
			t.Errorf("%s is not in the networks of Яндекс Маркет's notifications", ip)
		}
	}

	if contains(a.NotificationNetworks(), netip.MustParseAddr("5.45.207.200")) {
		t.Error("an address outside the three networks is taken for Яндекс Маркет's")
	}
}

func contains(networks []netip.Prefix, ip netip.Addr) bool {
	for _, p := range networks {
		if p.Contains(ip) {
			return true
		}
	}

	return false
}

// The one level of a key that only the exchange's writing needs is «Обработка заказов и учёт товаров» (orders_write): the level
// whose absence makes a key read-only (the key check's tests). While the connection to a fulfilment centre is switched off, a
// key without it lacks nothing wyo uses.
func TestTheLevelOnlyTheWritingNeedsIsTheProcessingOfOrders(t *testing.T) {
	t.Parallel()

	if got := yandex.New(yandex.Options{}).Describe().WriteCategories; !slices.Equal(got, []string{"orders_write"}) {
		t.Errorf("the levels only the writing needs: %v", got)
	}
}
