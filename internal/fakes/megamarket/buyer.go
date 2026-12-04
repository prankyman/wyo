package megamarket

// The made-up buyer every shipment carries. Мегамаркет's order/get returns the buyer's name, address, telephone, e-mail and comment
// and the details of the entrance (customerFullName, customerAddress, customer and access of the schema orderGetResponse); the wyo
// server drops all of it at the adapter's edge. The values are made up and recognisable, so that a test elsewhere can search the
// wyo server's database, journal and logs for them with BuyerValues and find nothing. The fake fills every one of them in every
// shipment, whatever its scheme: which of them Мегамаркет fills for which scheme is not sourced, so this is the fake's choice.
const (
	buyerFirstName  = "Анна"
	buyerLastName   = "Покупателева"
	buyerMiddleName = "Тестовна"
	buyerFullName   = buyerLastName + " " + buyerFirstName + " " + buyerMiddleName
	buyerAddress    = "г. Москва, ул. Покупательская, д. 7, кв. 13"
	buyerPhone      = "+79990001122"
	buyerEmail      = "buyer.megamarket@example.test"
	buyerComment    = "Позвонить за час до доставки"
	buyerIntercom   = "13К4567"
	buyerEntrance   = "3"
	buyerFloor      = 5
)

// BuyerValues lists the made-up personal values of every shipment: the full name, the buyer's last name, the address, the
// telephone, the e-mail, the comment and the intercom code. The comment is the buyer's comment of both customer and access.
func BuyerValues() []string {
	return []string{buyerFullName, buyerLastName, buyerAddress, buyerPhone, buyerEmail, buyerComment, buyerIntercom}
}
