package ports

import "github.com/derrandz/hexagonal/internal/domain"

// ItemService defines the inbound port: how the outside world can trigger
// use cases. Implemented by the application layer, consumed by inbound adapters (e.g. HTTP).
type ItemService interface {
	Create(name string) (*domain.Item, error)
	GetByID(id string) (*domain.Item, error)
}
