package ordercreated

import (
	"context"
	"fmt"
	"stock/internal/domain/entity"
	cerror "stock/internal/pkg/errors"
)

type UseCase struct {
	stockRepo            StockRepo
	orderReservationRepo OrderReservationRepo
	logger               Logger
}

func NewUseCase(stockRepoInstance StockRepo, orderReservationRepoInstance OrderReservationRepo, logger Logger) UseCase {
	return UseCase{
		stockRepo:            stockRepoInstance,
		orderReservationRepo: orderReservationRepoInstance,
		logger:               logger,
	}
}

func (uc UseCase) Execute(ctx context.Context, order entity.Order) (bool, error) {
	stock, err := uc.stockRepo.GetByProductID(ctx, order.ProductID)
	if err != nil {
		return false, fmt.Errorf("stockRepo.GetByProductID: %w", err)
	}

	if stock == nil {
		return false, cerror.NotFoundErr{
			EntityName: "stock",
			ID:         order.ProductID.String(),
		}
	}

	availableCount := stock.AvailableCount()
	if availableCount < order.ProductCount {
		if uc.logger != nil {
			// Business rule from homework: log and stop when stock is not enough.
			uc.logger.Errorf(
				"not enough stock for product=%s: required=%d available=%d",
				order.ProductID.String(),
				order.ProductCount,
				availableCount,
			)
		}

		return false, nil
	}

	reservation := entity.OrderReservation{
		ProductID: order.ProductID,
		OrderID:   order.OrderID,
		Count:     order.ProductCount,
		Status:    entity.OrderReservationStatusReserved,
	}

	err = uc.orderReservationRepo.Create(ctx, reservation)
	if err != nil {
		return false, fmt.Errorf("orderReservationRepo.Create: %w", err)
	}

	err = uc.stockRepo.IncreaseReservedCount(ctx, stock.ID, order.ProductCount)
	if err != nil {
		return false, fmt.Errorf("stockRepo.IncreaseReservedCount: %w", err)
	}

	return true, nil
}
