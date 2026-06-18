package eventus

import "context"

// Membership reports whether a user is a member of a space. The real adapter
// is backed by spaceus.GetSpace; tests inject a fake.
type Membership interface {
	IsMember(ctx context.Context, userID, spaceID string) (bool, error)
}

// UserIdentity extracts the authenticated caller's userID from a request's
// bearer token. Real extraction is a stub for this slice; tests inject the
// userID directly.
type UserIdentity interface {
	// UserID returns the caller's id and true when authenticated, or "" and
	// false when the request carries no valid identity.
	UserID(ctx context.Context, bearerToken string) (string, bool)
}
