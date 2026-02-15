package memory

import (
	"context"
	"strconv"
	"stock/internal/domain/entity"
	cerror "stock/internal/pkg/errors"
)

type StockRepo struct {
	store *Store
}

func NewStockRepo(store *Store) *StockRepo {
	return &StockRepo{store: store}
}

func (r *StockRepo) GetByProductID(ctx context.Context, productID entity.ProductID) (*entity.Stock, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	stockID, exists := r.store.productToStockID[productID]
	if !exists {
		return nil, nil
	}

	stock := r.store.stocksByID[stockID]

	return &stock, nil
}

func (r *StockRepo) IncreaseReservedCount(ctx context.Context, stockID entity.StockID, incrementBy uint64) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	r.store.mu.Lock()
	defer r.store.mu.Unlock()

	stock, exists := r.store.stocksByID[stockID]
	if !exists {
		return cerror.NotFoundErr{
			EntityName: "stock",
			ID:         strconv.FormatUint(uint64(stockID), 10),
		}
	}

	if stock.AvailableCount() < incrementBy {
		return cerror.ValidationErr{Reason: "not enough stock to reserve"}
	}

	stock.ReservedCount += incrementBy
	r.store.stocksByID[stockID] = stock

	return nil
}
