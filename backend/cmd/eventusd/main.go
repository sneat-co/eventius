// Command eventusd is the eventus backend service.
//
// It exposes the event aggregate endpoints (create / get / update / cancel)
// plus a health check. Persistence currently uses dalgo's in-memory database;
// the Firestore binding and the live spaceus membership / bearer-token
// identity adapters are TODOs (see eventus/adapters.go).
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/dal-go/dalgo/adapters/dalgo2memory"

	"github.com/sneat-co/eventus/backend/eventus"
	"github.com/sneat-co/eventus/backend/internal/health"
)

func main() {
	addr := os.Getenv("EVENTUS_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	mux := http.NewServeMux()
	mux.Handle("GET /health", health.Handler())

	// TODO(eventus-mvp): replace dalgo2memory with a Firestore-backed dalgo DB.
	db := dalgo2memory.NewDB()
	events := eventus.NewHandler(
		eventus.NewDalgoStore(db),
		eventus.NewDalgoInvitationStore(db),
		eventus.NewDalgoSlotStore(db),
		eventus.NewDalgoLinkStore(db),
		eventus.NewDalgoRsvpStore(db),
		eventus.NewMembershipTODO(),
		eventus.NewIdentityTODO(),
		eventus.NewGraphEnricherTODO(),
		eventus.NewHappeningCreatorTODO(),
		eventus.NewDalgoOverlayStore(db),
		nil,                                  // default wall clock
		nil,                                  // default random id generator
		os.Getenv("EVENTUS_PUBLIC_BASE_URL"), // empty => default https://eventus.sneat.app
	)
	events.Register(mux)

	log.Printf("eventusd listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("eventusd failed: %v", err)
	}
}
