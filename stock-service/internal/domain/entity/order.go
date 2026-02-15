package entity

import "strconv"

type Order struct {
	OrderID      OrderID
	ProductID    ProductID
	ProductCount uint64
}

type OrderID uint64

func (o OrderID) String() string {
	return strconv.FormatUint(uint64(o), 10)
}

type ProductID uint64

func (p ProductID) String() string {
	return strconv.FormatUint(uint64(p), 10)
}
