package application

import (
	"crypto/rand"
	"encoding/hex"
	"time"

	"github.com/derrandz/hexagonal/internal/domain"
	"github.com/derrandz/hexagonal/internal/ports"
)

// ItemService implements the inbound port using the outbound port.
// It contains use-case logic and depends only on interfaces (ports).
type ItemService struct {
	repo ports.ItemRepository
}

// NewItemService constructs the application service with its dependencies.
func NewItemService(repo ports.ItemRepository) *ItemService {
	return &ItemService{repo: repo}
}

// Create implements ports.ItemService.
func (s *ItemService) Create(name string) (*domain.Item, error) {
	id, _ := generateID()
	item := &domain.Item{
		ID:        id,
		Name:      name,
		CreatedAt: time.Now().UTC(),
	}
	if err := s.repo.Save(item); err != nil {
		return nil, err
	}
	return item, nil
}

// GetByID implements ports.ItemService.
func (s *ItemService) GetByID(id string) (*domain.Item, error) {
	return s.repo.FindByID(id)
}

func generateID() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
