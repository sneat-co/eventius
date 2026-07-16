package eventius

import (
	"context"
	"fmt"
)

// BusinessRegistrar creates a company space with the venue as a location
// contact and makes the registering user the first member/owner.
// Eventius/backend cannot import spaceus/contactus; the host (sneat-go)
// wires the real adapter; tests inject a fake.
//
// Design: two-method port mirrors the spaceus/contactus composition pattern:
// CreateCompanySpace creates the space and returns its ID;
// CreateLocationContact creates the venue contact inside that space.
type BusinessRegistrar interface {
	// CreateCompanySpace creates a SpaceTypeCompany space with the given name
	// and makes userID the first member/owner. Returns the new spaceID.
	CreateCompanySpace(ctx context.Context, userID, spaceName string) (spaceID string, err error)
	// CreateLocationContact creates a ContactTypeLocation in the given space
	// representing the venue. Returns the new contactID.
	CreateLocationContact(ctx context.Context, spaceID, userID, venueName, venueAddress string) (contactID string, err error)
}

// RegisterBusinessRequest carries the parameters for the register-business flow.
type RegisterBusinessRequest struct {
	UserID       string
	BusinessName string
	VenueName    string
	VenueAddress string // optional
}

// RegisterBusinessResult carries the IDs created by register-business.
type RegisterBusinessResult struct {
	SpaceID        string
	VenueContactID string
}

// RegisterBusiness composes CreateCompanySpace + CreateLocationContact into the
// atomic business-registration flow. No new "merchant" or "vendor" record is
// created — the company space IS the vendor identity, the location contact IS
// the venue.
func RegisterBusiness(ctx context.Context, req RegisterBusinessRequest, registrar BusinessRegistrar) (RegisterBusinessResult, error) {
	if req.UserID == "" {
		return RegisterBusinessResult{}, fmt.Errorf("userID is required")
	}
	if req.BusinessName == "" {
		return RegisterBusinessResult{}, fmt.Errorf("businessName is required")
	}
	spaceID, err := registrar.CreateCompanySpace(ctx, req.UserID, req.BusinessName)
	if err != nil {
		return RegisterBusinessResult{}, fmt.Errorf("create company space: %w", err)
	}
	venueContactID, err := registrar.CreateLocationContact(ctx, spaceID, req.UserID, req.VenueName, req.VenueAddress)
	if err != nil {
		return RegisterBusinessResult{}, fmt.Errorf("create venue contact: %w", err)
	}
	return RegisterBusinessResult{SpaceID: spaceID, VenueContactID: venueContactID}, nil
}

// AssertMembership checks if the user is a member and returns ErrNotMember if not.
func AssertMembership(ctx context.Context, userID, spaceID string, membership Membership) error {
	ok, err := membership.IsMember(ctx, userID, spaceID)
	if err != nil {
		return fmt.Errorf("check membership: %w", err)
	}
	if !ok {
		return fmt.Errorf("%w: user %q in space %q", ErrNotMember, userID, spaceID)
	}
	return nil
}
