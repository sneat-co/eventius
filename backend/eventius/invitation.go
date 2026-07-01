package eventius

import (
	"context"
	"errors"
	"time"
)

// InviteeType discriminates whether an invitation targets a whole family
// (a spaceus space of type family) or a single person (a contactus contact).
type InviteeType string

const (
	// InviteeFamily references the invited family by FamilySpaceID.
	InviteeFamily InviteeType = "family"
	// InviteePerson references the invited contact by ContactID.
	InviteePerson InviteeType = "person"
)

// Invitation is an invitation of a family or person to an event, recorded by
// identifier only. Sneat (spaceus/contactus) stays the source of truth for the
// invitee's name and details, so an invitation never copies them. The JSON tags
// match the frozen wire contract (typespec/api4eventius-invitations.tsp).
type Invitation struct {
	ID            string      `json:"id"`
	InviteeType   InviteeType `json:"inviteeType"`
	FamilySpaceID string      `json:"familySpaceID,omitempty"`
	ContactID     string      `json:"contactID,omitempty"`
	CreatedAt     time.Time   `json:"createdAt"`
}

// ErrInvitationNotFound is returned by an InvitationStore when no invitation
// exists at the key.
var ErrInvitationNotFound = errors.New("invitation not found")

// InvitationStore persists an event's invitations as a child collection of the
// event, keyed by (spaceID, eventID, invitationID).
type InvitationStore interface {
	Create(ctx context.Context, spaceID, eventID string, inv Invitation) error
	ListByEvent(ctx context.Context, spaceID, eventID string) ([]Invitation, error)
	// Get returns one invitation; ErrInvitationNotFound if it does not exist.
	Get(ctx context.Context, spaceID, eventID, invitationID string) (Invitation, error)
}
