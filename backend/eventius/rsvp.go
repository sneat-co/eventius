package eventius

import (
	"context"
	"errors"
	"time"

	"github.com/sneat-co/sneat-ext-contracts/eventius/participation"
)

// RsvpStatus is the responder's answer. It is the shared three-point
// participation vocabulary (participation.Coarse) from the sneat-ext-contracts/eventius
// module — one vocabulary across the Eventius occasion family (ToGethered,
// RSVP.express verticals, GameBoard, invitus). It is an alias, not a new type,
// so the frozen wire values (yes/no/maybe, typespec/api4eventius-rsvp.tsp) are
// unchanged and any participation.Coarse value flows in without conversion.
type RsvpStatus = participation.Coarse

const (
	// RsvpYes — the responder is attending. Forces the headcount to be counted.
	RsvpYes = participation.CoarseYes
	// RsvpNo — the responder is not attending. Forces headcounts to zero.
	RsvpNo = participation.CoarseNo
	// RsvpMaybe — the responder is undecided.
	RsvpMaybe = participation.CoarseMaybe
)

// Rsvp is a submitted RSVP. The JSON tags match the frozen TypeSpec wire
// contract (typespec/api4eventius-rsvp.tsp). Submitting an RSVP is pure event
// attendance: it NEVER adds the responder to the host's space — attend-not-join
// is structural here because the eventius backend owns its own RSVP store and
// never invokes any join-space path.
type Rsvp struct {
	ID           string `json:"id"`
	InvitationID string `json:"invitationID,omitempty"`
	// SelfIdentifiedName is the open-link responder's free-text name. It carries
	// attribution for an open-link RSVP (which has no invitationID).
	SelfIdentifiedName string `json:"selfIdentifiedName,omitempty"`
	// SelfIdentifiedFamilyName is the optional open-link family name.
	SelfIdentifiedFamilyName string     `json:"selfIdentifiedFamilyName,omitempty"`
	Status                   RsvpStatus `json:"status"`
	Adults                   int32      `json:"adults"`
	Children                 int32      `json:"children"`
	Dietary                  string     `json:"dietary,omitempty"`
	Comment                  string     `json:"comment,omitempty"`
	ViaAccount               bool       `json:"viaAccount"`
	SubmittedAt              time.Time  `json:"submittedAt"`
}

// ErrRsvpNotFound is returned by a RsvpStore when no RSVP exists for an id.
var ErrRsvpNotFound = errors.New("rsvp not found")

// ErrEventFull is returned when a yes response would push the confirmed
// headcount over the event's capacity cap. maybe/no responses are always
// accepted. (feature: organiser-wedge/event-capacity)
var ErrEventFull = errors.New("event full: yes headcount would exceed capacity")

// RsvpStore persists RSVPs under their event at
// /spaces/{spaceID}/ext/eventius/events/{eventID}/rsvps/{rsvpID}.
type RsvpStore interface {
	// Create persists the RSVP under (spaceID, eventID), keyed by rsvp.ID. A
	// per-invitee RSVP is keyed by its invitationID, so a re-submit overwrites the
	// invitee's prior RSVP rather than duplicating it.
	Create(ctx context.Context, spaceID, eventID string, rsvp Rsvp) error
	// Get returns the RSVP identified by rsvpID for the event, or
	// ErrRsvpNotFound if none exists.
	Get(ctx context.Context, spaceID, eventID, rsvpID string) (Rsvp, error)
	// Update replaces the RSVP identified by rsvp.ID for the event. Returns
	// ErrRsvpNotFound if no such RSVP exists.
	Update(ctx context.Context, spaceID, eventID string, rsvp Rsvp) error
	// ListByEvent returns all RSVPs for the event (host view).
	ListByEvent(ctx context.Context, spaceID, eventID string) ([]Rsvp, error)
}
