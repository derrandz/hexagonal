package ports

import "github.com/derrandz/hexagonal/internal/domain"

// ItemRepository is an outbound port: the application defines what it needs
// from persistence. Adapters (e.g. in-memory, PostgreSQL) implement this.
type ItemRepository interface {
	Save(item *domain.Item) error
	FindByID(id string) (*domain.Item, error)
}
