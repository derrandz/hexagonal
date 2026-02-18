package http

import (
	"encoding/json"
	"net/http"

	"github.com/derrandz/hexagonal/internal/ports"
)

// ItemHandler is an inbound adapter: it translates HTTP requests into
// calls to the application (inbound port) and writes HTTP responses.
type ItemHandler struct {
	svc ports.ItemService
}

// NewItemHandler builds the HTTP handler with the application service.
func NewItemHandler(svc ports.ItemService) *ItemHandler {
	return &ItemHandler{svc: svc}
}

// CreateItemRequest is the JSON body for creating an item.
type CreateItemRequest struct {
	Name string `json:"name"`
}

// Create handles POST /items.
func (h *ItemHandler) Create(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req CreateItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	item, err := h.svc.Create(req.Name)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(item)
}

// GetByID handles GET /items/:id.
func (h *ItemHandler) GetByID(w http.ResponseWriter, r *http.Request, id string) {
	item, err := h.svc.GetByID(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if item == nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(item)
}
