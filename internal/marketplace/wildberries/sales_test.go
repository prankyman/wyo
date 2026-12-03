package wildberries_test

import (
	"errors"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	fakewb "github.com/prankyman/wyo/internal/fakes/wildberries"
	"github.com/prankyman/wyo/internal/marketplace"
	"github.com/prankyman/wyo/internal/marketplace/contracttest"
	"github.com/prankyman/wyo/internal/marketplace/wildberries"
	"github.com/prankyman/wyo/internal/testkit/synckit"
)

var moscow = time.FixedZone("MSK", 3*60*60)

// sell makes the fake sell one unit and gives the sale's number and its order's srid.
func (r *rig) sell(t *testing.T, token string, spec map[string]any) (string, string) {
	t.Helper()

	var made struct {
		SaleID string `json:"sale_id"`
		Srid   string `json:"srid"`
	}

	r.control(t, token, http.MethodPost, "/__control/sales", spec, &made)

	return made.SaleID, made.Srid
}

// giveBack makes the buyer return the sale, with the return's amounts of the sign the test names, and gives the return's number.
func (r *rig) giveBack(t *testing.T, token, sale string, negative bool) string {
	t.Helper()

	var made struct {
		SaleID string `json:"sale_id"`
	}

	r.control(t, token, http.MethodPost, "/__control/sales/"+sale+"/return", map[string]any{"negative": negative}, &made)

	return made.SaleID
}

// salesFixture is the control calls of the fake Wildberries for the cases of sales.read. The contract names an order by the
// number the records name it by: Wildberries' srid.
func salesFixture(r *rig) contracttest.SalesFixture {
	sold := map[string]string{} // the key's srid -> the sale's number

	return contracttest.SalesFixture{
		Sell: func(t *testing.T, key map[string]string) string {
			sale, srid := r.sell(t, key["token"], map[string]any{})
			sold[key["token"]+"/"+srid] = sale

			return srid
		},
		Return: func(t *testing.T, key map[string]string, order string) {
			r.giveBack(t, key["token"], sold[key["token"]+"/"+order], false)
		},
		SellWithoutPayout: func(t *testing.T, key map[string]string) string {
			_, srid := r.sell(t, key["token"], map[string]any{"for_pay": 0, "price_with_disc": 0, "finished_price": 0})

			return srid
		},
		Change: func(t *testing.T, key map[string]string, order string) {
			r.control(t, key["token"], http.MethodPost, "/__control/sales/"+sold[key["token"]+"/"+order]+"/amounts", map[string]any{"for_pay": 77700}, nil)
		},
	}
}

// minute lets a minute pass: the sales list is asked once a minute, and the caller never waits that long in place (it hands the
// job back, to come again when the budget allows), so a test that reads twice lets the clock move between its readings.
func (r *rig) minute() { r.kit.Clock.Advance(time.Minute) }

// everyMinute is the engine's caller as the contract's cases meet it, with a minute passing before each request of the sales
// list, of the finance reports and of the deliveries: a case reads them several times in a row, which the engine's job would do on several turns.
type everyMinute struct {
	marketplace.Doer
	rig *rig
}

func (d everyMinute) Do(req *http.Request) (*http.Response, error) {
	if strings.HasSuffix(req.URL.Path, "/api/v1/supplier/sales") || strings.Contains(req.URL.Path, "/api/finance/v1/sales-reports/") ||
		strings.Contains(req.URL.Path, "/api/v1/supplies") {
		d.rig.minute()
	}

	return d.Doer.Do(req)
}

// connEveryMinute is conn with a minute passing before each request of the sales list and of the finance reports.
func (r *rig) connEveryMinute(t *testing.T, token string) marketplace.Conn {
	t.Helper()

	conn := r.conn(t, token, false)
	conn.Doer = everyMinute{Doer: conn.Doer, rig: r}

	return conn
}

func askedFrom(t *testing.T, r *rig, token string) []string {
	t.Helper()

	var asked []string

	for _, c := range r.callsTo(t, token, http.MethodGet, "/api/v1/supplier/sales") {
		query, _ := url.ParseQuery(c.Query)
		asked = append(asked, query.Get("dateFrom"))
	}

	return asked
}

func TestASaleIsReadWithItsAmountsInKopecksItsOrderItsProductAndTheMomentInMoscowTime(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)
	conn := r.conn(t, token, false)
	soldAt := time.Date(2026, 11, 17, 18, 8, 31, 0, moscow)
	sale, srid := r.sell(t, token, map[string]any{
		"article": "ART-7", "nm_id": 555, "barcode": "4600000000017", "tech_size": "42", "date": soldAt,
		"price_with_disc": 154700, "finished_price": 114500, "for_pay": 128401,
	})

	since := synckit.Noon().Add(-24 * time.Hour)

	page, err := r.adapter.Sales(t.Context(), conn, "", since)
	if err != nil || page.Done || len(page.Sales) != 1 || page.Mark != "2026-11-18T12:00:00" {
		t.Fatalf("the first reading: %+v, %v", page, err)
	}

	want := marketplace.Sale{
		Number: sale, Kind: marketplace.SaleSold, Order: srid, Card: "555", Size: "42", Barcode: "4600000000017", Article: "ART-7",
		Units: 1, At: soldAt.UTC(), Revenue: count(154700), Payout: count(128401), BuyerPrice: count(114500), Currency: "RUB", Status: "S",
	}

	if got := page.Sales[0]; !reflect.DeepEqual(got, want) {
		t.Fatalf("the sale\n got  %+v\n want %+v", got, want)
	}

	// Read on from the mark: nothing is later, so the reading is done and its mark stays.
	r.minute()

	end, err := r.adapter.Sales(t.Context(), conn, page.Mark, time.Time{})
	if err != nil || !end.Done || len(end.Sales) != 0 || end.Mark != page.Mark {
		t.Fatalf("reading on from the mark: %+v, %v", end, err)
	}

	// «dateFrom»: since in Moscow time, then «полное значение поля lastChangeDate из последней строки ответа» as it is.
	if got := askedFrom(t, r, token); !reflect.DeepEqual(got, []string{"2026-11-17T12:00:00", "2026-11-18T12:00:00"}) {
		t.Fatalf("dateFrom of the two requests: %v", got)
	}
}

func TestTheSalesAreReadOnePageACallFromTheMarkOfTheLastRowToTheEmptyArray(t *testing.T) {
	t.Parallel()

	r := newRigWith(t, func(o *fakewb.Options) { o.SalesPage = 2 })
	token := r.token(t)
	conn := r.conn(t, token, false)

	var numbers []string

	for i := range 5 {
		sale, _ := r.sell(t, token, map[string]any{"last_change_date": time.Date(2026, 11, 18, 10, i, 0, 0, moscow)})
		numbers = append(numbers, sale)
	}

	since := synckit.Noon().Add(-24 * time.Hour)
	mark := ""

	for i, want := range []struct {
		sales []string
		mark  string
		done  bool
	}{
		{numbers[0:2], "2026-11-18T10:01:00", false},
		{numbers[2:4], "2026-11-18T10:03:00", false},
		{numbers[4:5], "2026-11-18T10:04:00", false},
		{nil, "2026-11-18T10:04:00", true},
	} {
		r.minute()

		page, err := r.adapter.Sales(t.Context(), conn, mark, since)
		if err != nil {
			t.Fatalf("page %d: %v", i+1, err)
		}

		var got []string
		for _, s := range page.Sales {
			got = append(got, s.Number)
		}

		if !reflect.DeepEqual(got, want.sales) || page.Mark != want.mark || page.Done != want.done {
			t.Fatalf("page %d: sales %v, mark %q, done %v; want %v, %q, %v", i+1, got, page.Mark, page.Done, want.sales, want.mark, want.done)
		}

		mark = page.Mark
	}

	if got := askedFrom(t, r, token); len(got) != 4 || got[1] != "2026-11-18T10:01:00" || got[3] != "2026-11-18T10:04:00" {
		t.Fatalf("dateFrom of the four requests: %v; each names the last row's lastChangeDate as it is", got)
	}
}

func TestAnAmountThatIsZeroIsKeptEmptyAndFilledByTheNextChangeOfTheSale(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)
	conn := r.conn(t, token, false)
	sale, _ := r.sell(t, token, map[string]any{"for_pay": 0, "price_with_disc": 0, "finished_price": 0})
	since := synckit.Noon().Add(-24 * time.Hour)

	first, err := r.adapter.Sales(t.Context(), conn, "", since)
	if err != nil || len(first.Sales) != 1 {
		t.Fatalf("the first reading: %+v, %v", first, err)
	}

	// «Поля finishedPrice, priceWithDisc, forPay могут временно иметь значение 0»: not a payout of nothing, but no payout yet.
	if s := first.Sales[0]; s.Revenue != nil || s.Payout != nil || s.BuyerPrice != nil || s.Kind != marketplace.SaleSold || s.Waiting {
		t.Fatalf("a sale whose amounts are 0 keeps them empty: %+v", s)
	}

	r.kit.Clock.Advance(time.Hour)
	r.control(t, token, http.MethodPost, "/__control/sales/"+sale+"/amounts", map[string]any{"for_pay": 128401, "price_with_disc": 154700}, nil)

	next, err := r.adapter.Sales(t.Context(), conn, first.Mark, since)
	if err != nil || len(next.Sales) != 1 || next.Sales[0].Number != sale {
		t.Fatalf("the change is read on from the mark: %+v, %v", next, err)
	}

	if s := next.Sales[0]; !reflect.DeepEqual(s.Revenue, count(154700)) || !reflect.DeepEqual(s.Payout, count(128401)) || s.BuyerPrice != nil {
		t.Fatalf("the filled amounts, the buyer's price still empty: %+v", s)
	}
}

func TestAReturnTakesBackTheAbsoluteValuesOfItsAmountsWhateverTheirSign(t *testing.T) {
	t.Parallel()

	for _, negative := range []bool{false, true} {
		name := "positive"
		if negative {
			name = "negative"
		}

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			r := newRig(t)
			token := r.token(t)
			sale, srid := r.sell(t, token, map[string]any{"price_with_disc": 154700, "finished_price": 114500, "for_pay": 128401})
			back := r.giveBack(t, token, sale, negative)

			page, err := r.adapter.Sales(t.Context(), r.conn(t, token, false), "", synckit.Noon().Add(-time.Hour))
			if err != nil || len(page.Sales) != 2 {
				t.Fatalf("Sales = %+v, %v", page, err)
			}

			got := page.Sales[1]
			if got.Number != back || got.Kind != marketplace.SaleReturned || got.Order != srid || got.Units != 1 || got.Status != "R" ||
				!reflect.DeepEqual(got.Revenue, count(154700)) || !reflect.DeepEqual(got.Payout, count(128401)) ||
				!reflect.DeepEqual(got.BuyerPrice, count(114500)) || got.Waiting {
				t.Fatalf("the return %+v; want its amounts positive, of the order %s", got, srid)
			}

			if sold := page.Sales[0]; sold.Kind != marketplace.SaleSold || !reflect.DeepEqual(sold.Payout, count(128401)) {
				t.Fatalf("the sale stays as it was: %+v", sold)
			}
		})
	}
}

// salesStub is a handler that answers the sales list with the status and the body the test gives.
func salesStub(status int, body string, header ...string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		for i := 0; i+1 < len(header); i += 2 {
			w.Header().Set(header[i], header[i+1])
		}

		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	})
}

func TestRowsInTheShapesWildberriesMayWriteThem(t *testing.T) {
	t.Parallel()

	r := newStubRig(t, salesStub(http.StatusOK, `[
		{"saleID":"X0000000001","srid":"s-1","date":"2026-11-18T12:00:00","lastChangeDate":"2026-11-18T12:30:00","nmId":5,"barcode":"b-1",
		 "techSize":"M","supplierArticle":"A-1","forPay":10.5,"priceWithDisc":0,"finishedPrice":1284.012},
		{"srid":"s-2","date":"2026-11-18T12:00:00","lastChangeDate":"2026-11-18T12:31:00","forPay":1},
		{"saleID":"S0000000002","srid":"s-3","date":"2026-11-18T09:00:00Z","lastChangeDate":"2026-11-18T12:32:00","forPay":100,"priceWithDisc":2.5},
		{"saleID":"R0000000003","srid":"s-3","date":"garbage","lastChangeDate":"2026-11-18T12:33:00.123","forPay":-100,"priceWithDisc":-2.5}
	]`))

	page, err := r.adapter.Sales(t.Context(), r.conn(t, "a-token", false), "", synckit.Noon())
	if err != nil || len(page.Sales) != 3 || page.Mark != "2026-11-18T12:33:00.123" {
		t.Fatalf("Sales = %+v, %v", page, err)
	}

	// A prefix Wildberries does not document is listed in its letter, and counted nowhere until it is known what it is.
	unknown := page.Sales[0]
	if unknown.Number != "X0000000001" || unknown.Kind != marketplace.SaleSold || !unknown.Waiting || unknown.Status != "X" ||
		unknown.Revenue != nil || !reflect.DeepEqual(unknown.Payout, count(1050)) || unknown.BuyerPrice != nil {
		t.Fatalf("a row of an unknown kind, an amount of 0 and an amount of three decimal places: %+v", unknown)
	}

	// A row without its own number has none of the record's: it is left out.
	if sale := page.Sales[1]; sale.Number != "S0000000002" || !sale.At.Equal(time.Date(2026, 11, 18, 9, 0, 0, 0, time.UTC)) ||
		!reflect.DeepEqual(sale.Revenue, count(250)) {
		t.Fatalf("a date with a zone is taken as written: %+v", sale)
	}

	if back := page.Sales[2]; !back.At.IsZero() || back.Kind != marketplace.SaleReturned ||
		!reflect.DeepEqual(back.Payout, count(10000)) || !reflect.DeepEqual(back.Revenue, count(250)) {
		t.Fatalf("a date that cannot be read is no moment, the return's amounts are positive: %+v", back)
	}
}

func TestEachRefusalOfTheSalesListIsReadInWildberriesWords(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		status int
		body   string
		want   marketplace.Refusal
	}{
		{
			name: "dateFrom is required", status: http.StatusBadRequest, body: `{"errors":["dateFrom: field required"]}`,
			want: marketplace.Refusal{Code: "request_refused", Status: 400, Params: map[string]any{"status": 400, "text": `["dateFrom: field required"]`}},
		},
		{
			name: "dateFrom is not valid", status: http.StatusBadRequest, body: `{"errors":"dateFrom: Value not validated"}`,
			want: marketplace.Refusal{Code: "request_refused", Status: 400, Params: map[string]any{"status": 400, "text": `"dateFrom: Value not validated"`}},
		},
		{
			name: "a token that has ended", status: http.StatusUnauthorized, body: `{"title":"Unauthorized","detail":"token expired","status":401}`,
			want: marketplace.Refusal{Code: "key_expired", Field: "key.token", Status: 401, State: marketplace.AccountKeyExpired, StopsJobs: true},
		},
		{
			name: "a token not taken", status: http.StatusUnauthorized, body: `{"title":"Unauthorized","detail":"unauthorized","status":401}`,
			want: marketplace.Refusal{Code: "key_refused", Field: "key.token", Status: 401, State: marketplace.AccountKeyRefused, StopsJobs: true},
		},
		{
			name: "payment required", status: http.StatusPaymentRequired, body: `{"title":"payment required","detail":"wb solution for business has insufficient funds on its balance"}`,
			want: marketplace.Refusal{
				Code: "request_refused", Status: 402,
				Params: map[string]any{"status": 402, "text": "wb solution for business has insufficient funds on its balance"},
			},
		},
		{
			name: "a token without the category", status: http.StatusForbidden, body: `{"title":"Forbidden","detail":"scope is not allowed for this resource","status":403}`,
			want: marketplace.Refusal{Code: "category_missing", Field: "key.token", Status: 403, Params: map[string]any{"category": "statistics"}},
		},
		{
			name: "an answer without words", status: http.StatusNotFound, body: "",
			want: marketplace.Refusal{Code: "request_refused", Status: 404, Params: map[string]any{"status": 404}},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			r := newStubRig(t, salesStub(tc.status, tc.body))

			_, err := r.adapter.Sales(t.Context(), r.conn(t, "a-token", false), "", synckit.Noon())
			if got := refusalOf(t, err); !reflect.DeepEqual(*got, tc.want) {
				t.Fatalf("the refusal\n got  %+v\n want %+v", *got, tc.want)
			}
		})
	}
}

func TestTooManyRequestsBeyondTheWaitIsTheCallersErrorAndABrokenBodyIsAnError(t *testing.T) {
	t.Parallel()

	r := newStubRig(t, salesStub(http.StatusTooManyRequests, `{"title":"Too Many Requests","detail":"too many requests"}`, "X-Ratelimit-Retry", "7200"))

	_, err := r.adapter.Sales(t.Context(), r.conn(t, "a-token", false), "", synckit.Noon())

	var called *marketplace.CallError
	if !errors.As(err, &called) || called.Status != http.StatusTooManyRequests || called.RetryAt.IsZero() {
		t.Fatalf("a 429 that asks for two hours: %v; want the caller's error with the moment to come back", err)
	}

	for name, body := range map[string]string{"cut short": `[{"saleID":"S1","srid":`, "an object": `{"saleID":"S1"}`, "not JSON": "Bad Gateway"} {
		broken := newStubRig(t, salesStub(http.StatusOK, body))

		page, err := broken.adapter.Sales(t.Context(), broken.conn(t, "a-token", false), "", synckit.Noon())
		if err == nil || len(page.Sales) != 0 {
			t.Errorf("%s: %+v, %v; want an error and no sale", name, page, err)
		}
	}
}

func TestATestKeyAndAKeyWithoutStatisticsReadNothingAndAskNobody(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)
	r.sell(t, token, map[string]any{})

	for name, conn := range map[string]marketplace.Conn{
		"a test key":                 r.conn(t, token, true),
		"a key without «Статистика»": r.connLacking(t, token, false, "statistics"),
	} {
		page, err := r.adapter.Sales(t.Context(), conn, "the-mark", synckit.Noon())
		if err != nil || len(page.Sales) != 0 || !page.Done || page.Mark != "the-mark" {
			t.Errorf("%s: %+v, %v; want an empty last page that keeps the mark", name, page, err)
		}
	}

	if len(r.callsTo(t, token, http.MethodGet, "/api/v1/supplier/sales")) != 0 {
		t.Fatal("a request was sent that the key cannot make")
	}
}

func TestTheAdapterClaimsTheSalesAndReadsNinetyDaysOfThemWithoutATestKey(t *testing.T) {
	t.Parallel()

	a := wildberries.New(wildberries.Options{})

	if !a.Describe().Supports(marketplace.SalesRead) || a.Describe().SalesHistory != 90*24*time.Hour {
		t.Fatalf("the description: %+v; want sales.read and 90 days («Информация о заказе хранится 90 дней»)", a.Describe())
	}

	// «Тестовый токен работает только с песочницей»: the sales methods have no sandbox.
	if a.Capable(marketplace.SalesRead, true) || !a.Capable(marketplace.SalesRead, false) {
		t.Fatalf("sales.read: a test key %v, a real key %v; want false and true", a.Capable(marketplace.SalesRead, true), a.Capable(marketplace.SalesRead, false))
	}

	limit, ok := a.Limit("statistics_sales", false)
	if !ok || limit.Burst != 1 || limit.Interval != time.Minute {
		t.Fatalf("the sales list's limit group: %+v, %v; want «1 мин | 1 запрос | 1 мин | 1 запрос»", limit, ok)
	}

	found := false

	for _, route := range a.Routes() {
		if route.Template == "/api/v1/supplier/sales" {
			found = route.Method == http.MethodGet && route.Group == "statistics_sales" && route.Category == "statistics" && !route.Write
		}
	}

	if !found {
		t.Fatalf("the routes %+v lack the sales list, a reading in the category «Статистика»", a.Routes())
	}
}

func TestTheSalesListHasItsOwnBudgetSoReadingItNeverUsesTheOrdersFeedsBurst(t *testing.T) {
	t.Parallel()

	r := newRig(t)
	token := r.token(t)
	conn := r.conn(t, token, false)

	for range 3 {
		if _, err := r.adapter.Feed(t.Context(), conn, "", synckit.Noon().Add(-time.Hour)); err != nil {
			t.Fatalf("Feed: %v", err)
		}
	}

	if _, err := r.adapter.Sales(t.Context(), conn, "", synckit.Noon().Add(-time.Hour)); err != nil {
		t.Fatalf("Sales: %v", err)
	}

	for _, c := range r.callList(t, token) {
		if c.Status == http.StatusTooManyRequests && strings.Contains(c.Path, "supplier/sales") {
			t.Fatalf("the sales list was refused although it was asked once: %+v", c)
		}
	}
}

func TestAPageWhoseLastRowHasNoChangeDateEndsTheReadingAtTheMarkItWasGiven(t *testing.T) {
	t.Parallel()

	r := newStubRig(t, salesStub(http.StatusOK, `[{"saleID":"S0000000001","srid":"s-1","forPay":1}]`))

	page, err := r.adapter.Sales(t.Context(), r.conn(t, "a-token", false), "the-mark", synckit.Noon())
	if err != nil || len(page.Sales) != 1 || !page.Done || page.Mark != "the-mark" {
		t.Fatalf("Sales = %+v, %v; want the row read and the reading ended, never read again from the same mark", page, err)
	}
}
