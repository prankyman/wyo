package megamarket

import (
	"cmp"
	"errors"
	"slices"
	"strconv"
	"strings"

	"github.com/prankyman/wyo/internal/adapterkit"
	"github.com/prankyman/wyo/internal/marketplace"
)

// Reading the file of a report (MMC F3, «Состав отчета»): its first sheet, found by its header row, which holds the titles of the
// columns; the order of the columns is not relied on, and a title is compared without the capitals and the spaces around it. A row is
// one search phrase of one advertisement for the day of the report. The rows are summed, because the wyo server keeps the spend and the
// statistics of a campaign and of a product, never of a phrase: the billed spend of each campaign (every row of it), the attributed
// spend of each product of a campaign (the rows that name a product), and the statistics of each (campaign, product).
//
// CTR, ДРР, CR, CPM, CPC and CR Корзина are never read: wyo counts them on the screen from the numbers it keeps. The columns the
// adapter does not need (the category, the status of the advertisement, the period) are not read either.

// The titles of the columns the adapter reads.
const (
	adsTitleCampaign     = "ID кампании"
	adsTitleCampaignName = "Название кампании"
	adsTitleKind         = "Тип объявления"
	adsTitleProduct      = "ID товара из объявления"
	adsTitleShows        = "Показы"
	adsTitleClicks       = "Клики"
	adsTitleToCart       = "Добавление в корзину"
	adsTitleOrders       = "Продажи (шт)"
	adsTitleOrderSum     = "Продажи"
	adsTitleSpend        = "Расход"
	adsTitleBonus        = "Оплата бонусами, ₽"
	adsTitlePrepaid      = "Предоплата, ₽"
	adsTitleOffset       = "Оплата по взаимозачету, ₽"
)

const (
	// adsPart is the reading the statistics come from: the one report.
	adsPart = "report"

	// adsSpendBefore is the first day of the report that holds the three payments in place of «Расход» (MMC F3: «Расход» is only in a
	// report of a period before 01.08.2024).
	adsSpendBefore = "2024-08-01"

	// adsGapSheet is the sheet of the file the gaps name: the first, the only one the reader reads.
	adsGapSheet = "1"

	// adsMinTitles is how many known titles a row holds to be the header.
	adsMinTitles = 3
)

// adsKnown are the titles of the columns the file is known by, so that its header is found among the rows above it: the ones the adapter
// reads and the ones of the numbers it does not (an advertisement's number, the phrase, the percentages).
var adsKnown = []string{
	adsTitleCampaign, adsTitleCampaignName, adsTitleKind, adsTitleProduct, adsTitleShows, adsTitleClicks, adsTitleToCart, adsTitleOrders, adsTitleOrderSum, adsTitleSpend,
	adsTitleBonus, adsTitlePrepaid, adsTitleOffset, "Поисковый запрос", "Название товара", "Название категории", "ID объявления", "ID категории",
	"Текущий статус объявления", "CTR, %", "ДРР", "CR, %", "CPM", "CPC", "CR Корзина, %", "Период от", "Период до",
}

// adsTitle is a title as it is compared: without the spaces around it and in lower case.
func adsTitle(text string) string { return strings.ToLower(strings.TrimSpace(text)) }

// adsTie is what a row's numbers are summed by: the campaign and the product of the advertisement (empty for none).
type adsTie struct{ campaign, product string }

// adsMoney is an amount of kopecks and the part of it paid by bonuses.
type adsMoney struct{ kopecks, bonus int64 }

// adsTally is a number summed over rows: given is false while no row gave it.
type adsTally struct {
	sum   int64
	given bool
}

func (t *adsTally) add(n int64) { t.sum, t.given = t.sum+n, true }

func (t adsTally) pointer() *int64 {
	if !t.given {
		return nil
	}

	n := t.sum

	return &n
}

// adsStatistics are the numbers of one (campaign, product) of one day.
type adsStatistics struct{ shows, clicks, toCart, orders, orderSum adsTally }

// adsCampaignSeen is what the rows of a campaign say of it: its name, and the kinds of its advertisements.
type adsCampaignSeen struct {
	name  string
	kinds []string
}

// adsDayRead is what the file of one day's report gives: the billed spend of each campaign, the attributed spend of each tie, the
// statistics of each tie, the campaigns, whether the file holds every column the spend is made of, and the titles it lacks.
type adsDayRead struct {
	day        string
	campaigns  map[string]*adsCampaignSeen
	billed     map[string]adsMoney
	attributed map[adsTie]adsMoney
	stats      map[adsTie]*adsStatistics
	spendRead  bool
	missing    []string
}

// readAdsDay reads the file of the report of a day. A file that is not a workbook, or that holds an amount or a number of shows that
// is not one, is a refusal that names the row and never its value; a file with no row at all holds no advertising that day.
func readAdsDay(file []byte, day string) (adsDayRead, error) {
	read := adsDayRead{
		day: day, campaigns: map[string]*adsCampaignSeen{}, billed: map[string]adsMoney{}, attributed: map[adsTie]adsMoney{}, stats: map[adsTie]*adsStatistics{},
	}

	var header map[string]int

	err := adapterkit.Sheet(file, func(n int, cells []string) error {
		if header == nil {
			header = adsHeaderOf(cells)
			if header != nil {
				read.setHeader(header)
			}

			return nil
		}

		return read.addRow(n, header, cells)
	})

	var sheetErr *adapterkit.SheetError

	switch {
	case errors.As(err, &sheetErr):
		return adsDayRead{}, adsUnreadable(sheetErr.Row, string(sheetErr.Code))
	case err != nil:
		return adsDayRead{}, err
	case header == nil && len(read.campaigns) == 0:
		// A sheet with no header row at all is an empty one: Мегамаркет gave no advertising for the day.
		read.spendRead = true

		return read, nil
	case header == nil:
		return adsDayRead{}, adsUnreadable(0, "no_header")
	}

	return read, nil
}

// adsHeaderOf is the header row of the sheet when the cells are it: the first row with at least adsMinTitles known titles, the position of
// each title by the title in lower case. A row that is none gives nil.
func adsHeaderOf(cells []string) map[string]int {
	positions := map[string]int{}
	titles := 0

	for i, cell := range cells {
		t := adsTitle(cell)
		if t == "" || !slices.ContainsFunc(adsKnown, func(k string) bool { return adsTitle(k) == t }) {
			continue
		}

		if _, twice := positions[t]; !twice {
			positions[t] = i
		}

		titles++
	}

	if titles < adsMinTitles {
		return nil
	}

	return positions
}

// adsSpendTitles are the titles of the columns the spend of the day is made of, by the layout of the day's report.
func adsSpendTitles(day string) []string {
	if day < adsSpendBefore {
		return []string{adsTitleSpend}
	}

	return []string{adsTitleBonus, adsTitlePrepaid, adsTitleOffset}
}

// setHeader notes which of the titles the adapter reads the file lacks, and whether the spend can be read: it can when every column
// it is made of is there.
func (d *adsDayRead) setHeader(header map[string]int) {
	wanted := slices.Concat([]string{adsTitleCampaign, adsTitleCampaignName, adsTitleKind, adsTitleProduct}, adsSpendTitles(d.day),
		[]string{adsTitleShows, adsTitleClicks, adsTitleToCart, adsTitleOrders, adsTitleOrderSum})

	for _, t := range wanted {
		if _, ok := header[adsTitle(t)]; !ok {
			d.missing = append(d.missing, t)
		}
	}

	d.spendRead = true

	for _, t := range adsSpendTitles(d.day) {
		_, ok := header[adsTitle(t)]
		d.spendRead = d.spendRead && ok
	}
}

// adsCell is the text of a row under a title, empty when the file has no such column or the row ends before it.
func adsCell(header map[string]int, cells []string, name string) string {
	at, ok := header[adsTitle(name)]
	if !ok || at >= len(cells) {
		return ""
	}

	return strings.TrimSpace(cells[at])
}

// adsAmount reads an amount of roubles under a title: an empty cell is nothing (0, not given); a cell that is not roubles and kopecks,
// or is below nothing, refuses the file at the row.
func adsAmount(header map[string]int, cells []string, name string, row int) (kopecks int64, given bool, err error) {
	text := adsCell(header, cells, name)
	if text == "" {
		return 0, false, nil
	}

	kopecks, err = adapterkit.Kopecks(text)
	if err != nil || kopecks < 0 {
		return 0, false, adsUnreadable(row, "amount")
	}

	return kopecks, true, nil
}

// adsCount reads a count under a title the same way.
func adsCount(header map[string]int, cells []string, name string, row int) (n int64, given bool, err error) {
	text := adsCell(header, cells, name)
	if text == "" {
		return 0, false, nil
	}

	n, err = strconv.ParseInt(text, 10, 64)
	if err != nil || n < 0 {
		return 0, false, adsUnreadable(row, "count")
	}

	return n, true, nil
}

// addRow reads one row below the header: a row with no cell at all is skipped.
func (d *adsDayRead) addRow(n int, header map[string]int, cells []string) error {
	if !slices.ContainsFunc(cells, func(c string) bool { return strings.TrimSpace(c) != "" }) {
		return nil
	}

	campaign, product := adsCell(header, cells, adsTitleCampaign), adsCell(header, cells, adsTitleProduct)
	d.note(campaign, adsCell(header, cells, adsTitleCampaignName), adsCell(header, cells, adsTitleKind))

	if d.spendRead {
		spend, err := d.spendOf(n, header, cells)
		if err != nil {
			return err
		}

		d.billed[campaign] = adsMoney{d.billed[campaign].kopecks + spend.kopecks, d.billed[campaign].bonus + spend.bonus}

		if product != "" {
			k := adsTie{campaign, product}
			d.attributed[k] = adsMoney{d.attributed[k].kopecks + spend.kopecks, d.attributed[k].bonus + spend.bonus}
		}
	}

	return d.addStatistics(n, header, cells, adsTie{campaign, product})
}

// note remembers a campaign's name and the kind of one of its advertisements. A row of no campaign names none.
func (d *adsDayRead) note(campaign, name, kind string) {
	if campaign == "" {
		return
	}

	c, ok := d.campaigns[campaign]
	if !ok {
		c = &adsCampaignSeen{}
		d.campaigns[campaign] = c
	}

	c.name = cmp.Or(c.name, name)

	if kind != "" && !slices.Contains(c.kinds, kind) {
		c.kinds = append(c.kinds, kind)
	}
}

// spendOf is what a row cost: «Расход» in a report of a day before 1 August 2024, else the three payments added, the bonuses being
// the first of them.
func (d *adsDayRead) spendOf(n int, header map[string]int, cells []string) (adsMoney, error) {
	var spend adsMoney

	for _, t := range adsSpendTitles(d.day) {
		kopecks, _, err := adsAmount(header, cells, t, n)
		if err != nil {
			return adsMoney{}, err
		}

		spend.kopecks += kopecks

		if t == adsTitleBonus {
			spend.bonus += kopecks
		}
	}

	return spend, nil
}

// addStatistics adds the numbers of a row to the statistics of its tie.
func (d *adsDayRead) addStatistics(n int, header map[string]int, cells []string, k adsTie) error {
	s, ok := d.stats[k]
	if !ok {
		s = &adsStatistics{}
		d.stats[k] = s
	}

	for _, field := range []struct {
		title string
		into  *adsTally
	}{
		{adsTitleShows, &s.shows}, {adsTitleClicks, &s.clicks}, {adsTitleToCart, &s.toCart}, {adsTitleOrders, &s.orders},
	} {
		value, given, err := adsCount(header, cells, field.title, n)
		if err != nil {
			return err
		}

		if given {
			field.into.add(value)
		}
	}

	sum, given, err := adsAmount(header, cells, adsTitleOrderSum, n)
	if err != nil {
		return err
	}

	if given {
		s.orderSum.add(sum)
	}

	return nil
}

// adsWindow is the days a window is made of, read one after another, newest first.
type adsWindow struct {
	days      []adsDayRead
	campaigns map[string]*adsCampaignSeen
	gaps      []marketplace.Gap
}

// add adds a day: its campaigns, merged with the ones of the days before it, and its gaps, once for each title of the window.
func (w *adsWindow) add(d adsDayRead) {
	w.days = append(w.days, d)

	if w.campaigns == nil {
		w.campaigns = map[string]*adsCampaignSeen{}
	}

	for id, c := range d.campaigns {
		seen, ok := w.campaigns[id]
		if !ok {
			seen = &adsCampaignSeen{}
			w.campaigns[id] = seen
		}

		seen.name = cmp.Or(seen.name, c.name)

		for _, kind := range c.kinds {
			if !slices.Contains(seen.kinds, kind) {
				seen.kinds = append(seen.kinds, kind)
			}
		}
	}

	for _, t := range d.missing {
		gap := marketplace.Gap{Path: pathReportFile, Sheet: adsGapSheet, Column: t}
		if !slices.Contains(w.gaps, gap) {
			w.gaps = append(w.gaps, gap)
		}
	}
}

// result turns the days read into the window of the engine: the campaigns by their numbers; for each day, the day given whole (its
// spend, when the file holds every column of it, and its statistics), the billed spend of each campaign and the attributed spend of
// each product, and the statistics of each (campaign, product), each in the order of the campaign and the product.
func (w *adsWindow) result() marketplace.AdvertisingWindow {
	var out marketplace.AdvertisingWindow

	for id, c := range w.campaigns {
		slices.Sort(c.kinds)
		out.Campaigns = append(out.Campaigns, marketplace.Campaign{Number: id, Name: c.name, Kind: strings.Join(c.kinds, ", ")})
	}

	slices.SortFunc(out.Campaigns, func(a, b marketplace.Campaign) int {
		return cmp.Or(cmp.Compare(len(a.Number), len(b.Number)), strings.Compare(a.Number, b.Number))
	})

	for _, d := range w.days {
		day := marketplace.DaySpan{From: d.day, To: d.day}

		out.StatSpans = append(out.StatSpans, marketplace.StatSpan{DaySpan: day, Part: adsPart})

		if d.spendRead {
			out.Spans = append(out.Spans,
				marketplace.SpendSpan{DaySpan: day, Role: marketplace.SpendBilled}, marketplace.SpendSpan{DaySpan: day, Role: marketplace.SpendAttributed})
			out.Spend = append(out.Spend, d.spend()...)
		}

		out.Stats = append(out.Stats, d.adsStatistics()...)
	}

	out.Gaps = w.gaps

	return out
}

// spend lists the day's billed and attributed spend. An amount of nothing is not kept.
func (d adsDayRead) spend() []marketplace.Spend {
	var out []marketplace.Spend

	for _, campaign := range adsSortedKeys(d.billed, func(a, b string) int { return strings.Compare(a, b) }) {
		if m := d.billed[campaign]; m.kopecks > 0 {
			out = append(out, marketplace.Spend{
				Role: marketplace.SpendBilled, Campaign: campaign, Day: d.day, Kopecks: m.kopecks, Bonus: m.bonus, Currency: adsCurrency,
			})
		}
	}

	for _, k := range adsSortedKeys(d.attributed, compareAdsTies) {
		if m := d.attributed[k]; m.kopecks > 0 {
			// «ID товара из объявления» is the card's number or the seller's article, which is not documented (MMC J18): it is given as
			// both, and the catalogue finds the product by the card's number first and by the article after.
			out = append(out, marketplace.Spend{
				Role: marketplace.SpendAttributed, Campaign: k.campaign, Day: d.day, Card: k.product, Article: k.product,
				Kopecks: m.kopecks, Bonus: m.bonus, Currency: adsCurrency,
			})
		}
	}

	return out
}

// statistics lists the day's statistics, of each (campaign, product) that gave at least one number above nothing.
func (d adsDayRead) adsStatistics() []marketplace.Stat {
	var out []marketplace.Stat

	for _, k := range adsSortedKeys(d.stats, compareAdsTies) {
		s := d.stats[k]

		stat := marketplace.Stat{
			Part: adsPart, Campaign: k.campaign, Day: d.day, Card: k.product, Article: k.product, Shows: s.shows.pointer(),
			Clicks: s.clicks.pointer(), ToCart: s.toCart.pointer(), Orders: s.orders.pointer(), OrderSum: s.orderSum.pointer(),
		}

		if stat.OrderSum != nil {
			stat.Currency = adsCurrency
		}

		if !stat.Empty() {
			out = append(out, stat)
		}
	}

	return out
}

func compareAdsTies(a, b adsTie) int {
	return cmp.Or(strings.Compare(a.campaign, b.campaign), strings.Compare(a.product, b.product))
}

// adsSortedKeys lists the keys of a map in an order.
func adsSortedKeys[K comparable, V any](m map[K]V, compare func(a, b K) int) []K {
	keys := make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}

	slices.SortFunc(keys, compare)

	return keys
}
