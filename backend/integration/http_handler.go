// Copyright 2026 Sneat.app

package integration

import (
	"net/http"

	"github.com/dal-go/dalgo/dal"
	"github.com/sneat-co/eventius/backend/eventius"
)

// HTTPDeps contains host-owned ports. Sneat-Go binds concrete identity,
// membership, relationship-graph, and Calendarius implementations.
type HTTPDeps struct {
	Membership eventius.Membership
	Identity   eventius.UserIdentity
	Enricher   eventius.GraphEnricher
	Happenings eventius.HappeningCreator
	// CalendarEvents verifies the externally supplied canonical happening for
	// Competios attendance. Eventius cannot create or infer it.
	CalendarEvents eventius.CalendarEventVerifier
	// PublicBaseURL is the deployed public origin used to mint RSVP share
	// links (e.g. "https://eventius.app"). Hosts must set it explicitly;
	// empty falls back to eventius.DefaultPublicBaseURL.
	PublicBaseURL string
}

// NewCompetiosAttendanceService wires the durable Eventius provider port. The
// supplied dalgo DB is Firestore in production; tests use the same code with
// dalgo2memory. No process-local RSVP state is used.
func NewCompetiosAttendanceService(db dal.DB, deps HTTPDeps) *eventius.CompetiosAttendance {
	return eventius.NewCompetiosAttendance(db, deps.CalendarEvents, nil, nil)
}

// NewHTTPHandler constructs the complete Eventius HTTP handler and its stores.
// Store selection and application integration belong to Eventius, while the
// executable host supplies only external platform ports.
func NewHTTPHandler(db dal.DB, deps HTTPDeps) *http.ServeMux {
	attendance := NewCompetiosAttendanceService(db, deps)
	h := eventius.NewHandler(
		eventius.NewDalgoStore(db),
		eventius.NewDalgoInvitationStore(db),
		eventius.NewDalgoSlotStore(db),
		eventius.NewDalgoLinkStore(db),
		eventius.NewDalgoRsvpStore(db),
		deps.Membership, deps.Identity, deps.Enricher, deps.Happenings,
		nil, nil, deps.PublicBaseURL,
		eventius.WithInvitationSubmissionAuthorizer(attendance),
	)
	mux := http.NewServeMux()
	h.Register(mux)
	return mux
}
