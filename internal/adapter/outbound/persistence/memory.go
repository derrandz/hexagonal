package persistence

import (
	"sync"

	"github.com/derrandz/hexagonal/internal/domain"
	"github.com/derrandz/hexagonal/internal/ports"
)

// MemoryItemRepository is an outbound adapter: it implements the repository
// port using in-memory storage. Swapping to PostgreSQL would mean a new
// adapter implementing the same port.
type MemoryItemRepository struct {
	mu    sync.RWMutex
	items map[string]*domain.Item
}

// NewMemoryItemRepository returns an in-memory implementation of ItemRepository.
func NewMemoryItemRepository() ports.ItemRepository {
	return &MemoryItemRepository{
		items: make(map[string]*domain.Item),
	}
}

// Save stores an item.
func (r *MemoryItemRepository) Save(item *domain.Item) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items[item.ID] = item
	return nil
}

// FindByID retrieves an item by ID.
func (r *MemoryItemRepository) FindByID(id string) (*domain.Item, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	item, ok := r.items[id]
	if !ok {
		return nil, nil
	}
	return item, nil
}
