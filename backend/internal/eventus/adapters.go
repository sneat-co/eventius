package eventus

import "context"

// denyAllMembership is a placeholder Membership adapter.
//
// TODO(eventus-mvp): replace with a real adapter backed by
// spaceus.GetSpace(ctx, spaceID) from sneat-core-modules, mapping the space's
// member list to (userID, spaceID) membership. The live membership binding is
// deferred so this fresh module does not pull the whole spaceus stack before
// the persistence slice is proven. The handler already consults the Membership
// port, so swapping the adapter is the only remaining work.
type denyAllMembership struct{}

func (denyAllMembership) IsMember(_ context.Context, _, _ string) (bool, error) {
	return false, nil
}

// NewMembershipTODO returns the placeholder Membership adapter. It denies all
// access until the real spaceus-backed adapter is wired in.
func NewMembershipTODO() Membership { return denyAllMembership{} }

// unauthenticatedIdentity is a placeholder UserIdentity adapter.
//
// TODO(eventus-mvp): replace with real bearer-token verification (the Sneat
// auth/identity layer) that maps a verified token to the caller's userID. For
// now no request is authenticated; tests inject the userID directly via their
// own UserIdentity fake.
type unauthenticatedIdentity struct{}

func (unauthenticatedIdentity) UserID(_ context.Context, _ string) (string, bool) {
	return "", false
}

// NewIdentityTODO returns the placeholder UserIdentity adapter.
func NewIdentityTODO() UserIdentity { return unauthenticatedIdentity{} }
