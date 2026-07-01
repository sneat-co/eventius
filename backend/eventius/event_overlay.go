package eventius

import (
	"context"
	"errors"
)

// Sentinel errors returned by CreateEvent so the HTTP layer can map them to
// status codes (401 / 403) without importing net/http here.
var (
	// ErrUnauthorized — no authenticated caller.
	ErrUnauthorized = errors.New("unauthorized")
	// ErrForbidden — caller is not a member of the space.
	ErrForbidden = errors.New("forbidden")
)

// CreateEvent creates an eventius-hosted event: it creates the backing single
// happening (via HappeningCreator — reused Calendarius logic in the host) and
// returns the happeningID. The happening itself carries the eventius marker
// (Calendarius HappeningKind "event") and any eventius extras, so there is NO
// separate overlay document: an eventius event IS a happening of kind "event".
// The caller must be a member of the space.
func CreateEvent(
	ctx context.Context,
	membership Membership,
	happenings HappeningCreator,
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
	return happenings.CreateHappening(ctx, userID, spaceID, spec)
}
