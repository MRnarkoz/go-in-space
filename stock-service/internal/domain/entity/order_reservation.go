package entity

type OrderReservation struct {
	ID        OrderReservationID
	ProductID ProductID
	OrderID   OrderID
	Count     uint64
	Status    OrderReservationStatus
}

type OrderReservationID uint64

type OrderReservationStatus string

const (
	OrderReservationStatusReserved  OrderReservationStatus = "reserved"
	OrderReservationStatusCancelled OrderReservationStatus = "cancelled"
	OrderReservationStatusReleased  OrderReservationStatus = "released"
)
