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
	"github.com/dal-go/dalgo/dal"

	"github.com/sneat-co/eventius/backend/eventius"
	"github.com/sneat-co/eventius/backend/internal/health"
)

// eventiusdMemoryDB stands in for the not-yet-implemented Firestore backend
// (see the TODO in main below). It intentionally calls dalgo2memory.New with
// an explicit FirestoreProfile rather than sneat-go-core's
// sneatcoretesting.NewInMemoryTestDB helper: sneatcoretesting is test-only
// infrastructure (it imports the stdlib "testing" package), and this is
// production main(), not a _test.go file — pulling test infra into the
// shipped binary would be wrong even though the emulated backend is the same.
func eventiusdMemoryDB() dal.DB {
	return dalgo2memory.New(dalgo2memory.FirestoreProfile())
}

var (
	listenAndServe = http.ListenAndServe
	logFatalf      = log.Fatalf
)

func main() {
	addr := os.Getenv("EVENTIUS_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	mux := http.NewServeMux()
	mux.Handle("GET /health", health.Handler())

	// TODO(eventius-mvp): replace dalgo2memory with a Firestore-backed dalgo DB.
	db := eventiusdMemoryDB()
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
		os.Getenv("EVENTIUS_PUBLIC_BASE_URL"), // empty => default https://eventius.app
	)
	events.Register(mux)

	log.Printf("eventiusd listening on %s", addr)
	if err := listenAndServe(addr, mux); err != nil {
		logFatalf("eventiusd failed: %v", err)
	}
}
