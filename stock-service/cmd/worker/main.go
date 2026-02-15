package main

import (
	"context"
	"log"
	stocklogger "stock/internal/adapters/logger/std"
	"stock/internal/adapters/repository/memory"
	"stock/internal/domain/entity"
	ordercreated "stock/internal/domain/use-case/order-created"
)

func main() {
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
	logger := stocklogger.New()

	useCase := ordercreated.NewUseCase(stockRepo, reservationRepo, logger)

	orders := []entity.Order{
		{OrderID: entity.OrderID(1001), ProductID: entity.ProductID(21), ProductCount: 3},
		{OrderID: entity.OrderID(1002), ProductID: entity.ProductID(21), ProductCount: 6},
	}

	for _, order := range orders {
		reserved, err := useCase.Execute(ctx, order)
		if err != nil {
			log.Printf("order=%s failed: %v", order.OrderID.String(), err)
			continue
		}

		if !reserved {
			log.Printf("order=%s skipped: not enough stock", order.OrderID.String())
			continue
		}

		log.Printf("order=%s reserved", order.OrderID.String())
	}

	finalStock, err := stockRepo.GetByProductID(ctx, entity.ProductID(21))
	if err != nil {
		log.Fatalf("read stock state: %v", err)
	}

	if finalStock != nil {
		log.Printf(
			"stock product=%s total=%d reserved=%d available=%d",
			finalStock.ProductID.String(),
			finalStock.TotalCount,
			finalStock.ReservedCount,
			finalStock.AvailableCount(),
		)
	}

	reservations := store.ListReservations()
	log.Printf("created reservations=%d", len(reservations))
}
