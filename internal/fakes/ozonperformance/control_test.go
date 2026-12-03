package ozonperformance_test

import (
	"strings"
	"testing"
)

func TestTheControlCallsRefuseWhatTheyCannotDoInWords(t *testing.T) {
	t.Parallel()

	r := ready(t, nil)
	first := r.advertise(yesterday, nil)

	cases := []struct {
		name string
		path string
		in   map[string]any
		want string
	}{
		{name: "a setup with no secret", path: "setup", in: map[string]any{}, want: "client_secret is required"},
		{name: "a setup below zero", path: "setup", in: map[string]any{"client_secret": "x", "token_seconds": -1}, want: "not below zero"},
		{name: "a campaign twice", path: "campaigns", in: map[string]any{"id": first}, want: "exists"},
		{name: "a day that is not one", path: "advertise", in: map[string]any{"day": "soon"}, want: "not YYYY-MM-DD"},
		{name: "a day that has not come", path: "advertise", in: map[string]any{"day": "2026-10-02"}, want: "has not come"},
		{name: "a campaign that does not exist", path: "advertise", in: map[string]any{"day": yesterday, "campaign": "nope"}, want: "no campaign nope"},
		{name: "a bonus above the bill", path: "advertise", in: map[string]any{"day": yesterday, "kopecks": 100, "bonus": 200}, want: "not above"},
		{name: "a field the call does not have", path: "advertise", in: map[string]any{"day": yesterday, "colour": "red"}, want: "colour"},
		{name: "order spend on a day that is not one", path: "order-spend", in: map[string]any{"day": "x", "report": "all"}, want: "not YYYY-MM-DD"},
		{name: "order spend in no report", path: "order-spend", in: map[string]any{"day": yesterday, "order": "1", "sku": "2", "kopecks": 1, "report": "some"}, want: "is not"},
		{name: "order spend with no amount", path: "order-spend", in: map[string]any{"day": yesterday, "report": "all"}, want: "required"},
		{name: "a control call that does not exist", path: "nothing", in: map[string]any{}, want: "no such control call"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, words := r.controlRefused(tc.path, tc.in); !strings.Contains(words, tc.want) {
				t.Fatalf("%s was refused with %q, want words holding %q", tc.name, words, tc.want)
			}
		})
	}
}

func TestACampaignMadeWithoutDetailsIsAPayPerClickOneRunningWithANumberOfItsOwn(t *testing.T) {
	t.Parallel()

	r := ready(t, nil)
	token := r.token()

	one, two := r.advertise(yesterday, nil), r.advertise(yesterday, nil)
	if one == "" || one == two {
		t.Fatalf("the campaigns are numbered %q and %q, want two numbers", one, two)
	}

	r.control("campaigns", map[string]any{"id": "13880003"}, nil) // the next number the fake would have chosen: it must pass it by

	third := r.advertise(yesterday, nil)
	if third == "13880003" {
		t.Fatalf("a campaign was given the number %s, which a test made on its own", third)
	}

	if got := campaignPage(t, r, token, 1, 100); len(got) != 4 || !strings.Contains(got[0], ":SKU:Кампания ") {
		t.Fatalf("the campaigns are %v, want four, the first a pay-per-click one with a title of the fake's own", got)
	}
}

func TestACampaignThatClickedNothingHasNoPartTiedToAProduct(t *testing.T) {
	t.Parallel()

	r := ready(t, nil)
	token := r.token()

	campaign := r.advertise(yesterday, map[string]any{"clicked": 0})

	got := r.send("POST", "/api/client/statistics/products/sku", token,
		`{"campaignIds":["`+campaign+`"],"dateFrom":"`+yesterday+`","dateTo":"`+yesterday+`"}`)
	if got.body != `{"rows":[]}`+"\n" {
		t.Fatalf("the rows of a campaign with no part tied to a product are %q", got.body)
	}
}
