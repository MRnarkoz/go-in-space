package memory

import (
	"sort"
	"stock/internal/domain/entity"
	"sync"
)

type Store struct {
	mu               sync.RWMutex
	stocksByID       map[entity.StockID]entity.Stock
	productToStockID map[entity.ProductID]entity.StockID
	reservations     map[entity.OrderReservationID]entity.OrderReservation
	nextReservation  entity.OrderReservationID
}

func NewStore(initialStocks []entity.Stock) *Store {
	store := &Store{
		stocksByID:       make(map[entity.StockID]entity.Stock, len(initialStocks)),
		productToStockID: make(map[entity.ProductID]entity.StockID, len(initialStocks)),
		reservations:     make(map[entity.OrderReservationID]entity.OrderReservation),
		nextReservation:  1,
	}

	for _, stock := range initialStocks {
		store.stocksByID[stock.ID] = stock
		store.productToStockID[stock.ProductID] = stock.ID
	}

	return store
}

func (s *Store) ListReservations() []entity.OrderReservation {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]entity.OrderReservation, 0, len(s.reservations))
	for _, reservation := range s.reservations {
		result = append(result, reservation)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].ID < result[j].ID
	})

	return result
}
