//go:build wyotest

package server_test

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/prankyman/wyo/internal/fakes/fakekit"
)

// moneyReadings are the methods the wyo server reads the money documents with (Plan 11, sections B to D), each as its method and
// path, a part in braces standing for any one part: Wildberries' weekly realization reports, Ozon's accruals of a day with the
// names of their types and the balance, and Яндекс Маркет's report «Отчет по стоимости услуг» with its file, which the fake
// serves from its own address, and, since Plan 13 (section I), the three reports of the advertising statistics, which only read.
var moneyReadings = []string{
	"POST /api/finance/v1/sales-reports/list",
	"POST /api/finance/v1/sales-reports/detailed/{reportId}",
	"POST /v1/finance/accrual/by-day",
	"POST /v1/finance/accrual/types",
	"POST /v1/finance/balance",
	"POST /v2/reports/united-marketplace-services/generate",
	"POST /v2/reports/shows-boost/generate",
	"POST /v2/reports/boost-consolidated/generate",
	"POST /v2/reports/shelf-statistics/generate",
	"GET /v2/reports/info/{reportId}",
	"GET /report-files/{file}",
}

// inTheMoneyArea says whether a call of a marketplace's API is about its money or its reports: a part of its path names
// finance or reports, or it is a file of a report. The path may begin with the host, as in the call log of an in-process fake.
func inTheMoneyArea(path string) bool {
	return strings.Contains(path, "/finance/") || strings.Contains(path, "/reports/") || strings.Contains(path, "/report-files/")
}

// readsMoney says whether a call is one of moneyReadings. The path may begin with the host.
func readsMoney(method, path string) bool {
	path, _, _ = strings.Cut(path, "?")
	if first, rest, found := strings.Cut(strings.TrimPrefix(path, "/"), "/"); found && strings.Contains(first, ".") {
		path = "/" + rest
	}

	parts := strings.Split(path, "/")

	return slices.ContainsFunc(moneyReadings, func(reading string) bool {
		verb, template, _ := strings.Cut(reading, " ")
		pattern := strings.Split(template, "/")

		if verb != method || len(pattern) != len(parts) {
			return false
		}

		for i, p := range pattern {
			if p != parts[i] && (!strings.HasPrefix(p, "{") || parts[i] == "") {
				return false
			}
		}

		return true
	})
}

// Rule R3, alone (Plan 11, section G): nothing is written to any marketplace's money. A made-up day of readings with an account at
// each of the three fakes, each holding a sale whose money its document carries, leaves in the money and report area of every
// fake's call log, and of the journal, only the methods the money documents are read with; the day's readings did reach each
// fake and kept its documents, so the look is made on calls that exist.
func TestNoMoneyDocumentIsWrittenToAnyMarketplace(t *testing.T) {
	t.Parallel()

	day := runAMadeUpDay(t, dayCase{wildberries: 1, ozon: 1, yandex: 1})

	for code, controls := range day.controls {
		for i, control := range controls {
			calls, err := control.Calls(t.Context())
			if err != nil {
				t.Fatalf("Calls of the %s fake: %v", code, err)
			}

			reads := 0

			for _, c := range calls {
				if !inTheMoneyArea(c.Path) {
					continue
				}

				if !readsMoney(c.Method, c.Path) {
					t.Errorf("the wyo server called a method of the %s fake's money that is not a reading of it: %s %s", code, c.Method, c.Path)
				}

				reads++
			}

			kept, err := day.app.Store.Read().MoneyDocumentsOfAccount(t.Context(), day.accounts[code][i])
			if err != nil || reads == 0 || len(kept) == 0 {
				t.Errorf("the %s account: %d readings of the money, %d documents kept (%v); want its documents read", code, reads, len(kept), err)
			}
		}
	}

	for _, row := range day.rows {
		if inTheMoneyArea(row.Path) && !readsMoney(row.Method, row.Path) {
			t.Errorf("the journal holds a method of a marketplace's money that is not a reading of it: %s %s", row.Method, row.Path)
		}
	}

	if len(day.controls) != 3 {
		t.Fatalf("the day ran with %s; want an account at each of the three fakes", fmt.Sprint(day.accounts))
	}
}

// TestTheReadingsOfMoneyAreToldFromEveryOtherCall proves the eye of TestNoMoneyDocumentIsWrittenToAnyMarketplace: the money
// documents' readings are recognised with or without the host and the query, and another method or path of the money area is
// not one of them.
func TestTheReadingsOfMoneyAreToldFromEveryOtherCall(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		method string
		path   string
		area   bool
		reads  bool
	}{
		{name: "Wildberries lists its reports", method: http.MethodPost, path: "/finance-api.wildberries.ru/api/finance/v1/sales-reports/list", area: true, reads: true},
		{name: "Wildberries gives a report's rows", method: http.MethodPost, path: "/api/finance/v1/sales-reports/detailed/42", area: true, reads: true},
		{name: "Ozon gives a day's accruals", method: http.MethodPost, path: "/api-seller.ozon.ru/v1/finance/accrual/by-day", area: true, reads: true},
		{name: "Ozon gives the balance", method: http.MethodPost, path: "/v1/finance/balance", area: true, reads: true},
		{name: "Яндекс Маркет generates the report", method: http.MethodPost, path: "/v2/reports/united-marketplace-services/generate?format=JSON", area: true, reads: true},
		{name: "Яндекс Маркет generates a statistics report", method: http.MethodPost, path: "/v2/reports/shows-boost/generate?format=JSON", area: true, reads: true},
		{name: "Яндекс Маркет gives the report's state", method: http.MethodGet, path: "/v2/reports/info/r-1", area: true, reads: true},
		{name: "the report's file", method: http.MethodGet, path: "/api.partner.market.yandex.ru/report-files/r-1.zip", area: true, reads: true},
		{name: "a method of the money that is not read", method: http.MethodPost, path: "/v1/finance/compensation", area: true},
		{name: "a report's state asked to change", method: http.MethodPost, path: "/v2/reports/info/r-1", area: true},
		{name: "a report's rows without the report", method: http.MethodPost, path: "/api/finance/v1/sales-reports/detailed/", area: true},
		{name: "the sales, outside the money", method: http.MethodGet, path: "/statistics-api.wildberries.ru/api/v1/supplier/sales"},
		{name: "Wildberries' own stock, outside the money", method: http.MethodPost, path: "/api/analytics/v1/stocks-report/wb-warehouses"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if area, reads := inTheMoneyArea(tc.path), readsMoney(tc.method, tc.path); area != tc.area || reads != tc.reads {
				t.Fatalf("%s %s: in the money area %v, a reading %v; want %v, %v", tc.method, tc.path, area, reads, tc.area, tc.reads)
			}
		})
	}
}

// theReportFilesWereFetchedWithoutAKey fails unless the fake Яндекс Маркет behind control served a file of a report (Plan 11,
// rule R4) and none of its files was asked for with a key: a file link is fetched as it is, its signature its only pass.
func theReportFilesWereFetchedWithoutAKey(t *testing.T, control *fakekit.Control) {
	t.Helper()

	var got struct {
		Files []struct {
			Path    string `json:"path"`
			WithKey bool   `json:"with_key"`
		} `json:"files"`
	}

	if err := control.Do(t.Context(), http.MethodGet, "/__control/report-files", nil, &got); err != nil {
		t.Fatalf("the report files: %v", err)
	}

	if len(got.Files) == 0 {
		t.Fatal("no file of a report was fetched, so the canary proves nothing of the file's download")
	}

	for _, f := range got.Files {
		if f.WithKey {
			t.Errorf("the file %s was asked for with a key", f.Path)
		}
	}
}
