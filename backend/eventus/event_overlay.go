package eventus

import (
	"context"
	"errors"
	"time"
)

// Sentinel errors returned by CreateEvent so the HTTP layer can map them to
// status codes (401 / 403) without importing net/http here.
var (
	// ErrUnauthorized — no authenticated caller.
	ErrUnauthorized = errors.New("unauthorized")
	// ErrForbidden — caller is not a member of the space.
	ErrForbidden = errors.New("forbidden")
)

// EventOverlay is eventus's hosting overlay on a Calendarius happening. Its
// document id EQUALS the happeningID, so the overlay both marks a happening as
// an eventus-hosted event (the interim "is-event" marker until the shared
// 'event' HappeningKind lands) and carries eventus-only extras. Display fields
// (title, start, location, status) live on the happening, not here.
type EventOverlay struct {
	SpaceID          string
	CreatedAt        time.Time
	CreatedBy        string
	BringAlongListID string
}

// OverlayStore persists eventus event overlays keyed by happeningID (within a
// space). Writes go through the backend (Admin SDK) because prod Firestore
// rules deny client writes.
type OverlayStore interface {
	Create(ctx context.Context, happeningID string, o EventOverlay) error
}

// CreateEvent creates an eventus-hosted event: it creates the backing single
// happening (via HappeningCreator — reused Calendarius logic in the host) and
// writes the eventus overlay marking it as an event, returning the happeningID.
// The caller must be a member of the space.
func CreateEvent(
	ctx context.Context,
	membership Membership,
	happenings HappeningCreator,
	overlays OverlayStore,
	now Clock,
	userID, spaceID string,
	spec HappeningSpec,
) (happeningID string, err error) {
	if userID == "" {
		return "", ErrUnauthorized
	}
	member, err := membership.IsMember(ctx, userID, spaceID)
	if err != nil {
		return "", err
	}
	if !member {
		return "", ErrForbidden
	}
	happeningID, err = happenings.CreateHappening(ctx, userID, spaceID, spec)
	if err != nil {
		return "", err
	}
	if err = overlays.Create(ctx, happeningID, EventOverlay{
		SpaceID:   spaceID,
		CreatedAt: now().UTC(),
		CreatedBy: userID,
	}); err != nil {
		return "", err
	}
	return happeningID, nil
}
