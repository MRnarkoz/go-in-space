package ordercreated

import (
	"context"
	"errors"
	"stock/internal/domain/entity"
	"stock/internal/domain/use-case/order-created/mocks"
	"testing"

	gomock "github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

func TestUseCase_Execute(t *testing.T) {
	t.Parallel()

	t.Run("success cases", func(t *testing.T) {
		t.Run("stock reserved", func(t *testing.T) {
			kit := setUp(t)

			var (
				ctx = context.Background()
				order = entity.Order{
					OrderID:      entity.OrderID(11),
					ProductID:    entity.ProductID(21),
					ProductCount: 3,
				}
				existingStock = entity.Stock{
					ID:            entity.StockID(1),
					ProductID:     entity.ProductID(21),
					TotalCount:    10,
					ReservedCount: 2,
				}
				expectedReservation = entity.OrderReservation{
					ProductID: entity.ProductID(21),
					OrderID:   entity.OrderID(11),
					Count:     3,
					Status:    entity.OrderReservationStatusReserved,
				}
			)

			kit.stockRepoMock.EXPECT().
				GetByProductID(ctx, entity.ProductID(21)).
				Return(&existingStock, nil)

			kit.orderReservationRepoMock.EXPECT().
				Create(ctx, expectedReservation).
				Return(nil)

			kit.stockRepoMock.EXPECT().
				IncreaseReservedCount(ctx, entity.StockID(1), uint64(3)).
				Return(nil)

			result, err := kit.useCase.Execute(ctx, order)

			assert.NoError(t, err)
			assert.Equal(t, true, result)
		})
	})

	t.Run("error cases", func(t *testing.T) {
		t.Run("get stock repo error", func(t *testing.T) {
			kit := setUp(t)

			var (
				ctx = context.Background()
				order = entity.Order{
					OrderID:      entity.OrderID(11),
					ProductID:    entity.ProductID(21),
					ProductCount: 3,
				}
			)

			kit.stockRepoMock.EXPECT().
				GetByProductID(ctx, entity.ProductID(21)).
				Return(nil, errors.New("some_err"))

			_, err := kit.useCase.Execute(ctx, order)

			assert.EqualError(t, err, "stockRepo.GetByProductID: some_err")
		})

		t.Run("stock not found", func(t *testing.T) {
			kit := setUp(t)

			var (
				ctx = context.Background()
				order = entity.Order{
					OrderID:      entity.OrderID(11),
					ProductID:    entity.ProductID(21),
					ProductCount: 3,
				}
			)

			kit.stockRepoMock.EXPECT().
				GetByProductID(ctx, entity.ProductID(21)).
				Return(nil, nil)

			_, err := kit.useCase.Execute(ctx, order)

			assert.EqualError(t, err, "entity stock id=21 not found")
		})

		t.Run("not enough stock", func(t *testing.T) {
			kit := setUp(t)

			var (
				ctx = context.Background()
				order = entity.Order{
					OrderID:      entity.OrderID(11),
					ProductID:    entity.ProductID(21),
					ProductCount: 10,
				}
				existingStock = entity.Stock{
					ID:            entity.StockID(1),
					ProductID:     entity.ProductID(21),
					TotalCount:    5,
					ReservedCount: 2,
				}
			)

			kit.stockRepoMock.EXPECT().
				GetByProductID(ctx, entity.ProductID(21)).
				Return(&existingStock, nil)

			kit.loggerMock.EXPECT().
				Errorf("not enough stock for product=%s: required=%d available=%d", "21", uint64(10), uint64(3))

			result, err := kit.useCase.Execute(ctx, order)

			assert.NoError(t, err)
			assert.Equal(t, false, result)
		})

		t.Run("create reservation error", func(t *testing.T) {
			kit := setUp(t)

			var (
				ctx = context.Background()
				order = entity.Order{
					OrderID:      entity.OrderID(11),
					ProductID:    entity.ProductID(21),
					ProductCount: 3,
				}
				existingStock = entity.Stock{
					ID:            entity.StockID(1),
					ProductID:     entity.ProductID(21),
					TotalCount:    10,
					ReservedCount: 2,
				}
				expectedReservation = entity.OrderReservation{
					ProductID: entity.ProductID(21),
					OrderID:   entity.OrderID(11),
					Count:     3,
					Status:    entity.OrderReservationStatusReserved,
				}
			)

			kit.stockRepoMock.EXPECT().
				GetByProductID(ctx, entity.ProductID(21)).
				Return(&existingStock, nil)

			kit.orderReservationRepoMock.EXPECT().
				Create(ctx, expectedReservation).
				Return(errors.New("create_err"))

			_, err := kit.useCase.Execute(ctx, order)

			assert.EqualError(t, err, "orderReservationRepo.Create: create_err")
		})

		t.Run("increase reserved count error", func(t *testing.T) {
			kit := setUp(t)

			var (
				ctx = context.Background()
				order = entity.Order{
					OrderID:      entity.OrderID(11),
					ProductID:    entity.ProductID(21),
					ProductCount: 3,
				}
				existingStock = entity.Stock{
					ID:            entity.StockID(1),
					ProductID:     entity.ProductID(21),
					TotalCount:    10,
					ReservedCount: 2,
				}
				expectedReservation = entity.OrderReservation{
					ProductID: entity.ProductID(21),
					OrderID:   entity.OrderID(11),
					Count:     3,
					Status:    entity.OrderReservationStatusReserved,
				}
			)

			kit.stockRepoMock.EXPECT().
				GetByProductID(ctx, entity.ProductID(21)).
				Return(&existingStock, nil)

			kit.orderReservationRepoMock.EXPECT().
				Create(ctx, expectedReservation).
				Return(nil)

			kit.stockRepoMock.EXPECT().
				IncreaseReservedCount(ctx, entity.StockID(1), uint64(3)).
				Return(errors.New("update_err"))

			_, err := kit.useCase.Execute(ctx, order)

			assert.EqualError(t, err, "stockRepo.IncreaseReservedCount: update_err")
		})
	})
}

type testKit struct {
	useCase UseCase

	stockRepoMock            *mocks.MockStockRepo
	orderReservationRepoMock *mocks.MockOrderReservationRepo
	loggerMock               *mocks.MockLogger
}

func setUp(t *testing.T) testKit {
	ctrl := gomock.NewController(t)

	stockRepoMock := mocks.NewMockStockRepo(ctrl)
	orderReservationRepoMock := mocks.NewMockOrderReservationRepo(ctrl)
	loggerMock := mocks.NewMockLogger(ctrl)

	return testKit{
		useCase: UseCase{
			stockRepo:            stockRepoMock,
			orderReservationRepo: orderReservationRepoMock,
			logger:               loggerMock,
		},
		stockRepoMock:            stockRepoMock,
		orderReservationRepoMock: orderReservationRepoMock,
		loggerMock:               loggerMock,
	}
}
