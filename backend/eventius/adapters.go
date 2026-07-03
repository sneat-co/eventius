package eventius

import (
	"context"
	"errors"
)

// denyAllMembership is a placeholder Membership adapter.
//
// TODO(eventius-mvp): replace with a real adapter backed by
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
// TODO(eventius-mvp): replace with real bearer-token verification (the Sneat
// auth/identity layer) that maps a verified token to the caller's userID. For
// now no request is authenticated; tests inject the userID directly via their
// own UserIdentity fake.
type unauthenticatedIdentity struct{}

func (unauthenticatedIdentity) UserID(_ context.Context, _ string) (string, bool) {
	return "", false
}

// NewIdentityTODO returns the placeholder UserIdentity adapter.
func NewIdentityTODO() UserIdentity { return unauthenticatedIdentity{} }

// noopGraphEnricher is a placeholder GraphEnricher adapter that records nothing.
//
// TODO(eventius-mvp): replace with a real adapter that calls
// linkage.UpdateRelatedAndIDsOfSpaceItem (github.com/sneat-co/sneat-core-modules/linkage)
// with a RelationshipItemRolesCommand carrying RoleAttendee (and its registered
// opposite RoleHost) to add the host↔responder event-attendance edge. The live
// linkage/identity stack is deferred — the same way membership and bearer-token
// identity are deferred behind their ports — so this fresh module does not pull
// the whole linkage stack before the persistence slice is proven. The handler
// already consults the GraphEnricher port, so swapping the adapter is the only
// remaining work.
type noopGraphEnricher struct{}

func (noopGraphEnricher) RecordAttendance(_ context.Context, _ RecordAttendanceRequest) error {
	return nil
}

// NewGraphEnricherTODO returns the placeholder GraphEnricher adapter. It records
// no attendance edge until the real linkage-backed adapter is wired in.
func NewGraphEnricherTODO() GraphEnricher { return noopGraphEnricher{} }

// unwiredHappeningCreator is a placeholder HappeningCreator for the standalone
// eventiusd scaffold. The real adapter lives in the host (sneat-go), where it
// calls facade4calendarius.CreateHappening; the standalone command cannot create
// happenings, so it fails closed.
type unwiredHappeningCreator struct{}

func (unwiredHappeningCreator) CreateHappening(_ context.Context, _, _ string, _ HappeningSpec) (string, error) {
	return "", errors.New("happening creation is not wired in the standalone eventiusd scaffold")
}

// NewHappeningCreatorTODO returns the placeholder HappeningCreator adapter used
// by the standalone scaffold; the host (sneat-go) supplies the real one.
func NewHappeningCreatorTODO() HappeningCreator { return unwiredHappeningCreator{} }
