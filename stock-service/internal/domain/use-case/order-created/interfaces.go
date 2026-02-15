package ordercreated

import (
	"context"
	"stock/internal/domain/entity"
)

type StockRepo interface {
	GetByProductID(ctx context.Context, productID entity.ProductID) (*entity.Stock, error)
	IncreaseReservedCount(ctx context.Context, stockID entity.StockID, incrementBy uint64) error
}

type OrderReservationRepo interface {
	Create(ctx context.Context, reservation entity.OrderReservation) error
}

type Logger interface {
	Errorf(format string, args ...any)
}
