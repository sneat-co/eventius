package eventius

import (
	"context"
	"time"
)

// ContactCreator creates a walk-in customer contact in the business space and
// returns the contact ID. Eventius/backend cannot import contactus; the host
// wires the real contactus adapter; tests inject a fake.
type ContactCreator interface {
	CreateContact(ctx context.Context, spaceID string, spec ContactSpec) (contactID string, err error)
}

// AvailabilityOccurrence is a single expanded occurrence of an availability
// happening, carrying the timing and residual capacity after locks.
type AvailabilityOccurrence struct {
	HappeningID     string
	OccurrenceStart time.Time
	OccurrenceEnd   time.Time
	// AvailableCapacity is capacity minus current lock count (>= 0).
	AvailableCapacity int
}

// AvailabilityExpander expands an availability happening occurrences for a
// date range. Eventius/backend does not import calendarius/backend; the host
// wires the real calendarius adapter; tests inject a fake.
//
// Design decision (2026-07-16): port over re-implementation — keeps eventius
// decoupled from calendarius internals and consistent with the HappeningCreator
// port pattern already in use for event creation.
type AvailabilityExpander interface {
	// ExpandAvailability returns all occurrences of availability happenings
	// referencing assetID in the given date range [from, to).
	ExpandAvailability(ctx context.Context, spaceID, assetID string, from, to time.Time) ([]AvailabilityOccurrence, error)
}
