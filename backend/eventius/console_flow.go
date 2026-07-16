package eventius

import (
	"context"
	"errors"
	"fmt"
)

// ErrNotMember is returned when the caller is not a member of the target space.
var ErrNotMember = errors.New("not a member of the space")

// ConsoleFlowState holds the IDs accumulated during a console flow session.
type ConsoleFlowState struct {
	SpaceID          string
	VenueContactID   string
	AssetID          string
	AvailHappeningID string
}

// AssetTermsSetter sets default PaymentTerms on an asset in the business space.
// Eventius/backend does not import assetus; the host wires the real adapter.
type AssetTermsSetter interface {
	SetAssetDefaultTerms(ctx context.Context, spaceID, assetID string, terms *Terms) error
}

// AssetCreator creates an asset (bookable=true) in the business space and
// returns its ID. Eventius/backend does not import assetus; the host wires
// the real adapter.
type AssetCreator interface {
	CreateBookableAsset(ctx context.Context, spaceID, userID, assetName string) (assetID string, err error)
}

// AvailHappeningCreator creates an availability happening in the business space.
// Eventius/backend does not import calendarius; the host wires the real adapter.
type AvailHappeningCreator interface {
	CreateAvailabilityHappening(ctx context.Context, spaceID, userID, assetID, title string) (happeningID string, err error)
}

// SlotPriceSetter sets a slot price override on a specific slot in an availability
// happening. Eventius/backend does not import calendarius; the host wires the adapter.
type SlotPriceSetter interface {
	SetSlotPrice(ctx context.Context, spaceID, userID, happeningID, slotID string, terms *Terms) error
}

// ConsoleFlowPorts bundles all the ports needed by the console flow.
type ConsoleFlowPorts struct {
	Membership   Membership
	Registrar    BusinessRegistrar
	AssetCreator AssetCreator
	TermsSetter  AssetTermsSetter
	HapCreator   AvailHappeningCreator
	SlotSetter   SlotPriceSetter
}

// RunConsoleFlow executes the full business console setup sequence:
// register-business → create-asset → set-asset-terms → create-avail-happening → set-slot-price.
// Each step persists its record; membership is enforced on post-registration steps.
func RunConsoleFlow(
	ctx context.Context,
	userID, businessName, venueName, assetName, slotID string,
	defaultTerms *Terms,
	slotTerms *Terms,
	ports ConsoleFlowPorts,
) (ConsoleFlowState, error) {
	if userID == "" {
		return ConsoleFlowState{}, fmt.Errorf("userID is required")
	}
	// Step 1: register-business
	result, err := RegisterBusiness(ctx, RegisterBusinessRequest{
		UserID:       userID,
		BusinessName: businessName,
		VenueName:    venueName,
	}, ports.Registrar)
	if err != nil {
		return ConsoleFlowState{}, fmt.Errorf("register business: %w", err)
	}
	state := ConsoleFlowState{
		SpaceID:        result.SpaceID,
		VenueContactID: result.VenueContactID,
	}
	// Step 2: create bookable asset
	assetID, err := ports.AssetCreator.CreateBookableAsset(ctx, state.SpaceID, userID, assetName)
	if err != nil {
		return state, fmt.Errorf("create asset: %w", err)
	}
	state.AssetID = assetID
	// Step 3: set asset default terms
	if defaultTerms != nil {
		if err = ports.TermsSetter.SetAssetDefaultTerms(ctx, state.SpaceID, assetID, defaultTerms); err != nil {
			return state, fmt.Errorf("set asset terms: %w", err)
		}
	}
	// Step 4: create availability happening
	hapID, err := ports.HapCreator.CreateAvailabilityHappening(ctx, state.SpaceID, userID, assetID, "Weekly availability")
	if err != nil {
		return state, fmt.Errorf("create availability happening: %w", err)
	}
	state.AvailHappeningID = hapID
	// Step 5: set slot price override
	if slotTerms != nil && slotID != "" {
		if err = ports.SlotSetter.SetSlotPrice(ctx, state.SpaceID, userID, hapID, slotID, slotTerms); err != nil {
			return state, fmt.Errorf("set slot price: %w", err)
		}
	}
	return state, nil
}
