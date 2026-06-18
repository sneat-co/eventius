// Command eventusd is the eventus backend service.
//
// This is a scaffold: it currently exposes only a health endpoint. Eventus
// domain endpoints are intentionally not implemented yet.
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/sneat-co/eventus/backend/internal/health"
)

func main() {
	addr := os.Getenv("EVENTUS_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	mux := http.NewServeMux()
	mux.Handle("GET /health", health.Handler())

	log.Printf("eventusd listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("eventusd failed: %v", err)
	}
}
