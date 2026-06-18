package eventus

import (
	"context"
	"time"
)

// RsvpStatus is the responder's answer. It mirrors the frozen contract enum
// (typespec/api4eventus-rsvp.tsp).
type RsvpStatus string

const (
	// RsvpYes — the responder is attending.
	RsvpYes RsvpStatus = "yes"
	// RsvpNo — the responder is not attending. Forces headcounts to zero.
	RsvpNo RsvpStatus = "no"
	// RsvpMaybe — the responder is undecided.
	RsvpMaybe RsvpStatus = "maybe"
)

// Rsvp is a submitted RSVP. The JSON tags match the frozen TypeSpec wire
// contract (typespec/api4eventus-rsvp.tsp). Submitting an RSVP is pure event
// attendance: it NEVER adds the responder to the host's space — attend-not-join
// is structural here because the eventus backend owns its own RSVP store and
// never invokes any join-space path.
type Rsvp struct {
	ID           string     `json:"id"`
	InvitationID string     `json:"invitationID,omitempty"`
	Status       RsvpStatus `json:"status"`
	Adults       int32      `json:"adults"`
	Children     int32      `json:"children"`
	Dietary      string     `json:"dietary,omitempty"`
	Comment      string     `json:"comment,omitempty"`
	ViaAccount   bool       `json:"viaAccount"`
	SubmittedAt  time.Time  `json:"submittedAt"`
}

// RsvpStore persists RSVPs under their event at
// /spaces/{spaceID}/ext/eventus/events/{eventID}/rsvps/{rsvpID}.
type RsvpStore interface {
	// Create persists the RSVP under (spaceID, eventID), keyed by rsvp.ID.
	Create(ctx context.Context, spaceID, eventID string, rsvp Rsvp) error
	// ListByEvent returns all RSVPs for the event (host view).
	ListByEvent(ctx context.Context, spaceID, eventID string) ([]Rsvp, error)
}
