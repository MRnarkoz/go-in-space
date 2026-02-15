package entity

type Stock struct {
	ID            StockID
	ProductID     ProductID
	TotalCount    uint64
	ReservedCount uint64
}

type StockID uint64

func (s Stock) AvailableCount() uint64 {
	if s.ReservedCount >= s.TotalCount {
		return 0
	}

	return s.TotalCount - s.ReservedCount
}
