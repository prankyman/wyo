package megamarket

import "strconv"

// shipmentView is a shipment as order/get writes it: the fields of the schema orderGetResponse of the DBS file, under its own
// names. A field the schema requires is always written; a date a test did not give is written as an empty text.
type shipmentView struct {
	ShipmentID            string       `json:"shipmentId"`
	OrderCode             string       `json:"orderCode"`
	Status                string       `json:"status"`
	StatusDate            string       `json:"statusDate"`
	ConfirmedTimeLimit    string       `json:"confirmedTimeLimit"`
	PackingTimeLimit      string       `json:"packingTimeLimit"`
	ShippingTimeLimit     string       `json:"shippingTimeLimit"`
	ShipmentDateFrom      string       `json:"shipmentDateFrom"`
	ShipmentDateTo        string       `json:"shipmentDateTo"`
	PackingDate           string       `json:"packingDate"`
	ReserveExpirationDate string       `json:"reserveExpirationDate"`
	DeliveryID            string       `json:"deliveryId"`
	CustomerOrderID       string       `json:"customerOrderId"`
	ShipmentDateShift     bool         `json:"shipmentDateShift"`
	ShipmentIsChangeable  bool         `json:"shipmentIsChangeable"`
	CustomerFullName      string       `json:"customerFullName"`
	CustomerAddress       string       `json:"customerAddress"`
	ShippingPoint         string       `json:"shippingPoint"`
	CreationDate          string       `json:"creationDate"`
	DeliveryDate          string       `json:"deliveryDate"`
	DeliveryDateFrom      string       `json:"deliveryDateFrom"`
	DeliveryDateTo        string       `json:"deliveryDateTo"`
	FulfillmentMethod     string       `json:"fulfillmentMethod"`
	Items                 []lotView    `json:"items"`
	DeliveryMethodID      string       `json:"deliveryMethodId"`
	DeliveryOperator      string       `json:"deliveryOperator"`
	ServiceScheme         string       `json:"serviceScheme"`
	DepositedAmount       int          `json:"depositedAmount"`
	Customer              customerView `json:"customer"`
	ShippingPointInfo     pointView    `json:"shippingPointInfo"`
	Access                accessView   `json:"access"`
	PartnerID             string       `json:"partnerId"`
}

type lotView struct {
	ItemIndex        string        `json:"itemIndex"`
	ItemID           string        `json:"itemId"`
	Status           string        `json:"status"`
	SubStatus        string        `json:"subStatus"`
	StatusDate       string        `json:"statusDate"`
	Price            int           `json:"price"`
	FinalPrice       int           `json:"finalPrice"`
	Discounts        []struct{}    `json:"discounts"`
	Quantity         int           `json:"quantity"`
	OfferID          string        `json:"offerId"`
	GoodsID          string        `json:"goodsId"`
	DigitalMark      string        `json:"digitalMark"`
	GoodsData        goodsDataView `json:"goodsData"`
	Boxes            []struct{}    `json:"boxes"`
	PriceAdjustments []struct{}    `json:"priceAdjustments"`
	Events           []struct{}    `json:"events"`
	ItemIsChangeable bool          `json:"itemIsChangeable"`
}

type goodsDataView struct {
	Name                  string `json:"name"`
	CategoryName          string `json:"categoryName"`
	IsDelivery            bool   `json:"isDelivery"`
	IsDigitalMarkRequired bool   `json:"isDigitalMarkRequired"`
}

type customerView struct {
	FirstName  string `json:"firstName"`
	LastName   string `json:"lastName"`
	MiddleName string `json:"middleName"`
	Email      string `json:"email"`
	Phone      string `json:"phone"`
	Comment    string `json:"comment"`
}

type pointView struct {
	Name       string `json:"name"`
	LocationID int    `json:"locationId"`
	Address    string `json:"address"`
	ExternalID string `json:"externalId"`
}

type accessView struct {
	DetachedHouse bool   `json:"detachedHouse"`
	Entrance      string `json:"entrance"`
	Floor         int    `json:"floor"`
	Intercom      string `json:"intercom"`
	Comment       string `json:"comment"`
}

// deliveryMethodCollect is the deliveryMethodId of a shipment the buyer collects in a shop. The documents list no other value, so a
// shipment of another scheme is written with an empty deliveryMethodId; this is the fake's choice, not Мегамаркет's.
const deliveryMethodCollect = "CLICK_COLLECT"

const (
	fulfilmentByMerchant = "FULFILLMENT_BY_MERCHANT"
	fulfilmentByGoods    = "FULFILLMENT_BY_GOODS"

	// categoryName is the category every goods lot is written with; the fake keeps no categories.
	categoryName = "Тестовая категория"
)

func (s *shipment) view() shipmentView {
	method, fulfilment := "", fulfilmentByMerchant

	switch s.scheme {
	case schemeCollect:
		method = deliveryMethodCollect
	case schemeGoods:
		fulfilment = fulfilmentByGoods
	}

	items := make([]lotView, len(s.lots))
	for i, l := range s.lots {
		items[i] = l.view(s.id)
	}

	return shipmentView{
		ShipmentID: s.id, OrderCode: "ORDER-" + s.id, Status: s.status, StatusDate: stamp(s.statusAt),
		ConfirmedTimeLimit: stamp(s.confirmedLimit), PackingTimeLimit: stamp(s.packingLimit), ShippingTimeLimit: stamp(s.shippingLimit),
		ReserveExpirationDate: stamp(s.reserveUntil),
		DeliveryID:            "DELIVERY-" + s.id, CustomerOrderID: "CUSTOMER-ORDER-" + s.id,
		CustomerFullName: buyerFullName, CustomerAddress: buyerAddress,
		ShippingPoint: s.location.externalID, CreationDate: stamp(s.created),
		DeliveryDate: stamp(s.deliveryDate), DeliveryDateFrom: stamp(s.deliveryFrom), DeliveryDateTo: stamp(s.deliveryTo),
		FulfillmentMethod: fulfilment, Items: items,
		DeliveryMethodID: method, DeliveryOperator: s.operator, ServiceScheme: s.scheme,
		Customer: customerView{
			FirstName: buyerFirstName, LastName: buyerLastName, MiddleName: buyerMiddleName,
			Email: buyerEmail, Phone: buyerPhone, Comment: buyerComment,
		},
		ShippingPointInfo: pointView{Name: s.location.name, LocationID: s.location.number, Address: s.location.address, ExternalID: s.location.externalID},
		Access:            accessView{Entrance: buyerEntrance, Floor: buyerFloor, Intercom: buyerIntercom, Comment: buyerComment},
		PartnerID:         "PARTNER-1",
	}
}

func (l *lot) view(shipmentID string) lotView {
	goods := ""
	if l.goodsID > 0 {
		goods = strconv.FormatInt(l.goodsID, 10)
	}

	data := goodsDataView{Name: l.name, IsDelivery: l.delivery, IsDigitalMarkRequired: l.markRequired}
	if !l.delivery {
		data.CategoryName = categoryName
	}

	return lotView{
		ItemIndex: l.index, ItemID: shipmentID + "_" + l.index, Status: l.status, StatusDate: stamp(l.statusAt),
		Price: l.price, FinalPrice: l.price, Discounts: []struct{}{}, Quantity: 1,
		OfferID: l.offerID, GoodsID: goods, GoodsData: data,
		Boxes: []struct{}{}, PriceAdjustments: []struct{}{}, Events: []struct{}{},
	}
}
