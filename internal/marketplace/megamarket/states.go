package megamarket

import (
	"context"
	"time"

	"github.com/prankyman/wyo/internal/marketplace"
)

// MaxStates implements marketplace.StateReader: one order/get.
func (a *Adapter) MaxStates() int { return getPart }

// States implements marketplace.StateReader: order/get for the open orders, because Мегамаркет has no reading by the time of a
// change (MMC B2): an open order is read again until it is final. A shipment Мегамаркет does not give is left out.
func (a *Adapter) States(ctx context.Context, conn marketplace.Conn, numbers []string) ([]marketplace.OrderStatus, error) {
	client, err := a.ordersClient(conn)
	if err != nil {
		return nil, err
	}

	shipments, err := get(ctx, client, numbers)
	if err != nil {
		return nil, err
	}

	list := make([]marketplace.OrderStatus, 0, len(shipments))

	for _, s := range shipments {
		scheme, ok := schemeOf(s.ServiceScheme)
		if !ok {
			continue
		}

		list = append(list, marketplace.OrderStatus{Number: string(s.ShipmentID), Status: statusOf(s.Status), ShipBy: deadline(s, scheme)})
	}

	return list, nil
}

// statusOf puts Мегамаркет's status on the connector's states (Plan 15, section B; MMC B5, B9), with Мегамаркет's word beside.
func statusOf(status string) marketplace.Status {
	s := marketplace.Status{State: marketplace.StateUnknown, Marketplace: status}

	switch status {
	case "NEW":
		s.State = marketplace.StateNew
	case "CONFIRMED", "PACKED", "PACKING_EXPIRED":
		s.State = marketplace.StateAssembling
	case "SHIPPED":
		s.State = marketplace.StateInDelivery
	case "DELIVERED":
		s.State = marketplace.StateReceived
	case statusMerchantCanceled:
		s.State, s.CancelledBy = marketplace.StateCancelled, marketplace.CancelledBySeller
	case statusCustomerCanceled:
		s.State, s.CancelledBy = marketplace.StateCancelled, marketplace.CancelledByBuyer
	}

	return s
}

// deadline is the limit of the step a shipment is at, with its offset: confirmedTimeLimit while it waits for the seller's
// confirmation, packingTimeLimit while it is being packed, then for DBS the end of the delivery interval (deliveryDateTo, else
// deliveryDate, «когда нужно вручить его покупателю», MMC S2) and for C&C the end of the reserve in the shop
// (reserveExpirationDate, MMC B9). A field not given, and a final shipment, leave no deadline (the last one stays).
func deadline(s shipment, scheme marketplace.Scheme) time.Time {
	switch s.Status {
	case "NEW":
		return moment(s.ConfirmedTimeLimit)
	case "CONFIRMED", "PACKING_EXPIRED":
		return moment(s.PackingTimeLimit)
	case "PACKED", "SHIPPED":
		if scheme == marketplace.SchemePickup {
			return moment(s.ReserveExpirationDate)
		}

		if to := moment(s.DeliveryDateTo); !to.IsZero() {
			return to
		}

		return moment(s.DeliveryDate)
	default:
		return time.Time{}
	}
}
