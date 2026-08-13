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

// VerticalPersonalEvents is the launch RSVP vertical (birthdays, anniversaries,
// dinners, parties, showers, reunions). A vertical selects the identity mode
// (see package verticals) and the response shape. It is stored on the occasion
// so RSVP.express and the engine agree on how to render/route the response
// (occasion-family shared-code research §4b: occasions carry their
// source/vertical; the engine stores ONLY eventius occasions).
const VerticalPersonalEvents = "personal-events"

// Known personal-celebration labels. Label is an OPEN string — a vertical MAY
// carry any label — but these are the documented known set for personal-events
// (rsvp-express/personal-events REQ:personal-occasion-label). The label
// personalizes the invite + page and adds no response fields.
const (
	// LabelBirthday — a birthday celebration.
	LabelBirthday = "birthday"
	// LabelAnniversary — an anniversary.
	LabelAnniversary = "anniversary"
	// LabelDinner — a dinner.
	LabelDinner = "dinner"
	// LabelParty — a party.
	LabelParty = "party"
	// LabelShower — a baby/bridal shower.
	LabelShower = "shower"
	// LabelReunion — a reunion.
	LabelReunion = "reunion"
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

	// Vertical is the RSVP.express vertical this occasion belongs to (e.g.
	// "personal-events"). It routes the occasion (occasion-family §4b) and, via
	// the verticals registry, selects the response identity mode. Empty for a
	// plain engine event created without a vertical.
	Vertical string `json:"vertical,omitempty"`
	// Label is the occasion's free-text celebration label (e.g. "birthday"). It
	// is an OPEN string; the known personal-events set is Label* above. It
	// personalizes the invite/page and carries no response semantics.
	Label string `json:"label,omitempty"`

	// CreatedBy is the userID of the host (the creator). It is the authority
	// for host-only edit/cancel. It is not part of the wire contract and is
	// not serialised to API responses.
	CreatedBy string `json:"-"`

	// MinParticipants is the minimum counted against CONFIRMED attendance =
	// sum(adults+children) over status=yes RSVPs. 0 or absent means no minimum.
	MinParticipants int `json:"minParticipants,omitempty"`

	// Capacity is the optional maximum confirmed yes-headcount (adults+children).
	// 0 or absent means uncapped. When set, a yes response whose headcount would
	// push the total over this cap is rejected; maybe/no and lowering an existing
	// yes remain accepted. (feature: organiser-wedge/event-capacity)
	Capacity int `json:"capacity,omitempty"`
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
	// ListUpcoming returns events starting after now and within the given
	// horizon (now+horizon), ordered by start ascending.
	ListUpcoming(ctx context.Context, spaceID string, now time.Time, horizon time.Duration) ([]Event, error)
}
