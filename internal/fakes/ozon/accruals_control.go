package ozon

import (
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/prankyman/wyo/internal/adapterkit"
)

// The control calls of the money documents (accruals.go), besides the setup's `accrual_page` (the largest page of the accruals of a
// day, to read pages without hundreds of accruals):
//
//	POST /__control/accruals              accruals [{date, unit_number, accrued_category, posting, item_fees, non_item_fee,
//	                                      container_fees, total_amount}]: accruals of the key, in the shape the method answers them;
//	                                      the fake gives each its number, the currency of an amount that names none (RUB) and, when
//	                                      none is given, the total of the accrual (the sum of its amounts)
//	POST /__control/accruals/settle       posting_number: the accruals of the day the clock stands at for a posting made with its
//	                                      money (a price at least): the posting's accrual with each product's sale, commission (a
//	                                      deduction) and one delivery service, an ITEM fee of its products and a NON_ITEM fee
//	POST /__control/accruals/correct      posting_number: one more ITEM fee of the posting's first product, on the same day
//	POST /__control/accrual-types         types [{id, name, description}]: replaces the types the types method answers
//	POST /__control/balance               shift: an amount (a text such as "10.00") the balance adds to the sum of the accruals, so
//	                                      that the balance disagrees with the days
//
// The amounts of the made-up day (the fake's choice, not Ozon's): the sale is the product's price times its units; the commission
// is the product's commission times its units, written as a deduction; one delivery service of -60.00 for each product; an ITEM
// fee of -15.00 for each product; a NON_ITEM fee of -100.00; a correction is an ITEM fee of -5.00.
const (
	settledServiceAmount = "-60.00"
	settledItemFee       = "-15.00"
	settledNonItemFee    = "-100.00"
	correctedItemFee     = "-5.00"
)

func (s *Server) accrualControlRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /__control/accruals", controlCall(s, (*state).addAccrualsOf))
	mux.HandleFunc("POST /__control/accruals/settle", controlCall(s, (*state).settle))
	mux.HandleFunc("POST /__control/accruals/correct", controlCall(s, (*state).correct))
	mux.HandleFunc("POST /__control/accrual-types", controlCall(s, (*state).setAccrualTypes))
	mux.HandleFunc("POST /__control/balance", controlCall(s, (*state).shiftBalance))
}

type accrualsRequest struct {
	Accruals []wireAccrual `json:"accruals"`
}

func (st *state) addAccrualsOf(in accrualsRequest) error { return st.addAccruals(in.Accruals) }

type postingRef struct {
	PostingNumber string `json:"posting_number"`
}

// moneyOfPosting finds an FBS posting or an FBO posting by its number: its lines and the money its control calls gave them.
func (st *state) moneyOfPosting(number string) ([]lineItem, []financeLine, error) {
	if p := st.postingOf(number); p != nil {
		return p.items, p.finance, nil
	}

	for _, p := range st.fbo {
		if p.number == number {
			return p.items, p.finance, nil
		}
	}

	return nil, nil, fmt.Errorf("the posting %q does not exist", number)
}

// settle makes the accruals of a posting's day.
func (st *state) settle(in postingRef) error {
	items, lines, err := st.moneyOfPosting(in.PostingNumber)
	if err != nil {
		return err
	}

	var (
		products []wirePostingProduct
		fees     []wireItemFee
	)

	for _, it := range items {
		f := financeOf(lines, it.SKU)

		if f.Price == nil {
			return fmt.Errorf("the money of the SKU %d has no price: the sale of the posting cannot be settled", it.SKU)
		}

		price, err := adapterkit.Kopecks(f.Price.String())
		if err != nil {
			return err
		}

		var commission int64
		if f.Commission != nil {
			if commission, err = adapterkit.Kopecks(f.Commission.String()); err != nil {
				return err
			}
		}

		units := int64(it.Quantity)

		products = append(products, wirePostingProduct{
			SKU: it.SKU, Quantity: it.Quantity,
			Commission: &wireCommissionParts{
				SaleAmount: &wireMoney{Amount: kopecksText(price * units)}, Commission: &wireMoney{Amount: kopecksText(-commission * units)},
			},
			Delivery: &wireDelivery{Services: []wireService{{TypeID: typeDelivery, Accrued: wireMoney{Amount: settledServiceAmount}}}},
		})
		fees = append(fees, wireItemFee{
			SKU: it.SKU, Quantity: it.Quantity, Fees: []wireService{{TypeID: typeItemFee, Accrued: wireMoney{Amount: settledItemFee}}},
		})
	}

	day := st.now().Format(accrualLayout)

	return st.addAccruals([]wireAccrual{
		{Date: day, UnitNumber: in.PostingNumber, AccruedCategory: categoryPostingAccrual, Posting: &wireAccrualPosting{Products: products}},
		{Date: day, UnitNumber: in.PostingNumber, AccruedCategory: categoryItemAccrual, ItemFees: &wireFees[wireItemFee]{Fees: fees}},
		{
			Date: day, UnitNumber: "subscription-" + in.PostingNumber, AccruedCategory: categoryNonItem,
			NonItemFee: &wireService{TypeID: typeNonItemFee, Accrued: wireMoney{Amount: settledNonItemFee}},
		},
	})
}

// correct adds one more item fee of the posting's first product.
func (st *state) correct(in postingRef) error {
	items, _, err := st.moneyOfPosting(in.PostingNumber)
	if err != nil {
		return err
	}

	first := items[0]

	return st.addAccruals([]wireAccrual{{
		Date: st.now().Format(accrualLayout), UnitNumber: in.PostingNumber, AccruedCategory: categoryItemAccrual,
		ItemFees: &wireFees[wireItemFee]{Fees: []wireItemFee{{
			SKU: first.SKU, Quantity: first.Quantity, Fees: []wireService{{TypeID: typeItemFee, Accrued: wireMoney{Amount: correctedItemFee}}},
		}}},
	}})
}

type accrualTypesRequest struct {
	Types []accrualType `json:"types"`
}

func (st *state) setAccrualTypes(in accrualTypesRequest) error {
	for _, t := range in.Types {
		if t.ID <= 0 || t.Name == "" {
			return errors.New("a type needs a positive id and a name")
		}
	}

	st.accrualKinds = slices.Clone(in.Types)

	return nil
}

type balanceShiftRequest struct {
	Shift string `json:"shift"`
}

func (st *state) shiftBalance(in balanceShiftRequest) error {
	shift, err := adapterkit.Kopecks(in.Shift)
	if err != nil {
		return fmt.Errorf("shift %q: %w", in.Shift, err)
	}

	st.balanceShift = shift

	return nil
}
