// Package eventius implements the event aggregate: create / read / update /
// cancel of an Eventius event, persisted as a Sneat space module at
// /spaces/{spaceID}/ext/eventius/events/{eventID}.
package eventius

import (
	"context"
	"errors"
	"time"
)

// Status is the lifecycle status of an event.
type Status string

const (
	// StatusActive — open for RSVPs and edits.
	StatusActive Status = "active"
	// StatusCancelled — cancelled by the host.
	StatusCancelled Status = "cancelled"
)

// Event is the persisted event aggregate. The JSON tags match the frozen
// TypeSpec wire contract (typespec/api4eventius.tsp).
type Event struct {
	ID          string    `json:"id"`
	SpaceID     string    `json:"spaceID"`
	Title       string    `json:"title"`
	Start       time.Time `json:"start"`
	Location    string    `json:"location"`
	Description string    `json:"description,omitempty"`
	Status      Status    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`

	// CreatedBy is the userID of the host (the creator). It is the authority
	// for host-only edit/cancel. It is not part of the wire contract and is
	// not serialised to API responses.
	CreatedBy string `json:"-"`
}

// ErrNotFound is returned by an EventStore when no event exists at the key.
var ErrNotFound = errors.New("event not found")

// EventStore persists events keyed by (spaceID, eventID).
type EventStore interface {
	Create(ctx context.Context, e Event) error
	Get(ctx context.Context, spaceID, eventID string) (Event, error)
	Update(ctx context.Context, e Event) error
	// ListBySpace returns all events of a space ordered most-recent-first by
	// start. It returns an empty slice (not nil) when the space has no events.
	ListBySpace(ctx context.Context, spaceID string) ([]Event, error)
}
