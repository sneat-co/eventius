package eventius

import (
	"context"
	"errors"
)

// LinkKind discriminates an invitee-bound link from the open (shared) link.
type LinkKind string

const (
	// LinkInvitee is bound to a single invitation.
	LinkInvitee LinkKind = "invitee"
	// LinkOpen is the shared event link any recipient may use.
	LinkOpen LinkKind = "open"
)

// Link is the persisted mapping from an opaque token to the event (and, for an
// invitee link, the one invitation) it resolves to. It is keyed by token alone
// in a top-level collection so the public resolve endpoint can look it up with
// nothing but the token. It never records any other invitee.
type Link struct {
	Token        string
	SpaceID      string
	EventID      string
	InvitationID string // empty for an open link
	Kind         LinkKind
}

// ErrLinkNotFound is returned by a LinkStore when no link exists for a token.
var ErrLinkNotFound = errors.New("link not found")

// LinkStore persists token→event(+invitation) link mappings and supports an
// idempotent get-or-create keyed by the target (an invitation, or the event's
// single open link).
type LinkStore interface {
	// GetOrCreateInvitee returns the existing invitee link for the invitation,
	// or creates one with newToken and returns it. Re-issuing returns the same
	// token.
	GetOrCreateInvitee(ctx context.Context, spaceID, eventID, invitationID, newToken string) (Link, error)
	// GetOrCreateOpen returns the event's single open link, or creates one with
	// newToken. Re-issuing returns the same token.
	GetOrCreateOpen(ctx context.Context, spaceID, eventID, newToken string) (Link, error)
	// Resolve looks up a link by token alone. Returns ErrLinkNotFound if unknown.
	Resolve(ctx context.Context, token string) (Link, error)
}
