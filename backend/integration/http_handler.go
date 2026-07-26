// Copyright 2026 Sneat.app

package integration

import (
	"net/http"

	"github.com/dal-go/dalgo/dal"
	"github.com/sneat-co/eventius/backend/eventius"
	"github.com/sneat-co/ext-eventius/backend/facade4eventius"
)

// HTTPDeps contains host-owned ports. Sneat-Go binds concrete identity,
// membership, relationship-graph, and Calendarius implementations.
type HTTPDeps struct {
	Membership eventius.Membership
	Identity   eventius.UserIdentity
	Enricher   eventius.GraphEnricher
	Happenings eventius.HappeningCreator
	// Application adds the canonical Happening + Invitus vertical at v1. The
	// legacy handler is always mounted at v0 for existing clients.
	Application facade4eventius.Service
}

// NewHTTPHandler constructs the complete Eventius HTTP handler and its stores.
// Store selection and application integration belong to Eventius, while the
// executable host supplies only external platform ports.
func NewHTTPHandler(db dal.DB, deps HTTPDeps) *http.ServeMux {
	mux := http.NewServeMux()
	h := eventius.NewHandler(
		eventius.NewDalgoStore(db),
		eventius.NewDalgoInvitationStore(db),
		eventius.NewDalgoSlotStore(db),
		eventius.NewDalgoLinkStore(db),
		eventius.NewDalgoRsvpStore(db),
		deps.Membership, deps.Identity, deps.Enricher, deps.Happenings,
		nil, nil, "",
	)
	h.Register(mux)
	if deps.Application != nil {
		eventius.NewApplicationHTTPHandler(deps.Application, deps.Identity).Register(mux)
	}
	return mux
}
