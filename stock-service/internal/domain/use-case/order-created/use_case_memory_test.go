package ordercreated_test

import (
	"context"
	"stock/internal/adapters/repository/memory"
	"stock/internal/domain/entity"
	ordercreated "stock/internal/domain/use-case/order-created"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestUseCase_Execute_WithMemoryRepositories(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	store := memory.NewStore([]entity.Stock{
		{
			ID:            entity.StockID(1),
			ProductID:     entity.ProductID(21),
			TotalCount:    10,
			ReservedCount: 2,
		},
	})

	stockRepo := memory.NewStockRepo(store)
	reservationRepo := memory.NewOrderReservationRepo(store)
	useCase := ordercreated.NewUseCase(stockRepo, reservationRepo, nil)

	reserved, err := useCase.Execute(ctx, entity.Order{
		OrderID:      entity.OrderID(1001),
		ProductID:    entity.ProductID(21),
		ProductCount: 3,
	})

	assert.NoError(t, err)
	assert.Equal(t, true, reserved)

	reserved, err = useCase.Execute(ctx, entity.Order{
		OrderID:      entity.OrderID(1002),
		ProductID:    entity.ProductID(21),
		ProductCount: 6,
	})

	assert.NoError(t, err)
	assert.Equal(t, false, reserved)

	stock, err := stockRepo.GetByProductID(ctx, entity.ProductID(21))
	assert.NoError(t, err)
	if assert.NotNil(t, stock) {
		assert.Equal(t, uint64(5), stock.ReservedCount)
		assert.Equal(t, uint64(5), stock.AvailableCount())
	}

	reservations := store.ListReservations()
	if assert.Len(t, reservations, 1) {
		assert.Equal(t, entity.OrderID(1001), reservations[0].OrderID)
		assert.Equal(t, entity.ProductID(21), reservations[0].ProductID)
		assert.Equal(t, uint64(3), reservations[0].Count)
		assert.Equal(t, entity.OrderReservationStatusReserved, reservations[0].Status)
	}
}
