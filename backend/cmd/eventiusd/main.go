// Command eventiusd is the eventius backend service.
//
// It exposes the event aggregate endpoints (create / get / update / cancel)
// plus a health check. Persistence currently uses dalgo's in-memory database;
// the Firestore binding and the live spaceus membership / bearer-token
// identity adapters are TODOs (see eventius/adapters.go).
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/dal-go/dalgo/adapters/dalgo2memory"

	"github.com/sneat-co/eventius/backend/eventius"
	"github.com/sneat-co/eventius/backend/internal/health"
)

func main() {
	addr := os.Getenv("EVENTIUS_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	mux := http.NewServeMux()
	mux.Handle("GET /health", health.Handler())

	// TODO(eventius-mvp): replace dalgo2memory with a Firestore-backed dalgo DB.
	db := dalgo2memory.NewDB()
	events := eventius.NewHandler(
		eventius.NewDalgoStore(db),
		eventius.NewDalgoInvitationStore(db),
		eventius.NewDalgoSlotStore(db),
		eventius.NewDalgoLinkStore(db),
		eventius.NewDalgoRsvpStore(db),
		eventius.NewMembershipTODO(),
		eventius.NewIdentityTODO(),
		eventius.NewGraphEnricherTODO(),
		eventius.NewHappeningCreatorTODO(),
		nil,                                   // default wall clock
		nil,                                   // default random id generator
		os.Getenv("EVENTIUS_PUBLIC_BASE_URL"), // empty => default https://eventius.sneat.app
	)
	events.Register(mux)

	log.Printf("eventiusd listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("eventiusd failed: %v", err)
	}
}
