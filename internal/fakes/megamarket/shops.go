package megamarket

import "net/http"

// maxShops is what a store/find with a limit of 0 or without one answers: the C&C file says «если вы не укажите лимит или укажите
// значение 0, система установит максимальный параметр — 9 999 штук».
const maxShops = 9999

type storesRequest struct {
	Data struct {
		Filter *struct {
			// IsActive is required by the C&C file: only the shops whose isActive equals it are answered.
			IsActive *bool `json:"isActive"`
			Limit    int   `json:"limit"`
			Offset   int   `json:"offset"`
			// Fields is accepted and ignored: the fake answers every field of a shop.
			Fields []any `json:"fields"`
		} `json:"filter"`
	} `json:"data"`
}

type storesAnswer struct {
	Success int        `json:"success"`
	Data    storesData `json:"data"`
}

type storesData struct {
	Stores []storeView `json:"stores"`
}

// storeView is a shop as the C&C file's store/find writes it. The fake writes the fields the wyo server reads (its id, whether it
// is active, its name, its address, its time zone and its scheme); the file's other fields are optional.
type storeView struct {
	ID            string        `json:"id"`
	IsActive      bool          `json:"isActive"`
	Label         storeLabel    `json:"label"`
	Location      storeLocation `json:"location"`
	ServiceScheme string        `json:"serviceScheme"`
}

type storeLabel struct {
	Caption string `json:"caption"`
}

type storeLocation struct {
	Timezone string       `json:"timezone"`
	Address  storeAddress `json:"address"`
}

type storeAddress struct {
	Source string `json:"source"`
}

// storeFind answers store/find: the shops whose isActive is the one asked, by pages of limit from offset. When setup closed the
// list, it answers 403 in Мегамаркет's words (the C&C file lists 403 among its answers).
func (c *call) storeFind() {
	if c.st.shopsClosed {
		writeRefusal(c.w, refusalForbidden)

		return
	}

	var req storesRequest
	if !c.body(&req) {
		return
	}

	filter := req.Data.Filter
	if filter == nil || filter.IsActive == nil {
		badRequest(c.w, "data.filter.isActive is required")

		return
	}

	if filter.Limit < 0 || filter.Offset < 0 {
		badRequest(c.w, "limit and offset cannot be negative")

		return
	}

	limit := filter.Limit
	if limit == 0 || limit > maxShops {
		limit = maxShops
	}

	stores := []storeView{}
	skipped := 0

	for _, s := range c.st.shops {
		if s.active != *filter.IsActive {
			continue
		}

		if skipped < filter.Offset {
			skipped++

			continue
		}

		if len(stores) == limit {
			break
		}

		stores = append(stores, s.view())
	}

	c.json(http.StatusOK, storesAnswer{Success: 1, Data: storesData{Stores: stores}})
}

func (s shop) view() storeView {
	return storeView{
		ID: s.id, IsActive: s.active, Label: storeLabel{Caption: s.caption},
		Location:      storeLocation{Timezone: s.timezone, Address: storeAddress{Source: s.address}},
		ServiceScheme: schemeCollect,
	}
}
