package http

import (
	"net/http"
	"strings"
)

// Router is a minimal router that dispatches to ItemHandler.
func Router(h *ItemHandler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := strings.Trim(r.URL.Path, "/")
		parts := strings.Split(path, "/")

		switch {
		case path == "items" && r.Method == http.MethodPost:
			h.Create(w, r)
			return
		case len(parts) == 2 && parts[0] == "items" && r.Method == http.MethodGet:
			h.GetByID(w, r, parts[1])
			return
		default:
			http.NotFound(w, r)
		}
	})
}
