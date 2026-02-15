package memory

import (
	"context"
	"stock/internal/domain/entity"
	cerror "stock/internal/pkg/errors"
)

type OrderReservationRepo struct {
	store *Store
}

func NewOrderReservationRepo(store *Store) *OrderReservationRepo {
	return &OrderReservationRepo{store: store}
}

func (r *OrderReservationRepo) Create(ctx context.Context, reservation entity.OrderReservation) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	if reservation.Count == 0 {
		return cerror.ValidationErr{Reason: "reservation count must be greater than zero"}
	}

	r.store.mu.Lock()
	defer r.store.mu.Unlock()

	if _, exists := r.store.productToStockID[reservation.ProductID]; !exists {
		return cerror.NotFoundErr{
			EntityName: "stock by product",
			ID:         reservation.ProductID.String(),
		}
	}

	if reservation.ID == 0 {
		reservation.ID = r.store.nextReservation
		r.store.nextReservation++
	}

	r.store.reservations[reservation.ID] = reservation

	return nil
}
