package main

import (
	"log"
	"net/http"

	httpAdapter "github.com/derrandz/hexagonal/internal/adapter/inbound/http"
	"github.com/derrandz/hexagonal/internal/adapter/outbound/persistence"
	"github.com/derrandz/hexagonal/internal/application"
)

func main() {
	// 1. Build outbound adapters (implementations of ports used by the app)
	repo := persistence.NewMemoryItemRepository()

	// 2. Build application (use cases), injecting outbound ports
	itemSvc := application.NewItemService(repo)

	// 3. Build inbound adapters (e.g. HTTP), injecting the application port
	handler := httpAdapter.NewItemHandler(itemSvc)
	router := httpAdapter.Router(handler)

	log.Println("Listening on :8080")
	if err := http.ListenAndServe(":8080", router); err != nil {
		log.Fatal(err)
	}
}
