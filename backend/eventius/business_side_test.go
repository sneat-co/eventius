package eventius

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/crediterra/money"
	"github.com/strongo/decimal"
)

// --- fakes for business-side tests ---

type fakeBusinessRegistrar struct {
	nextSpaceID   int
	nextContactID int
	spaces        map[string]string // spaceID -> spaceName
	contacts      map[string]string // contactID -> venueName
}

func newFakeBusinessRegistrar() *fakeBusinessRegistrar {
	return &fakeBusinessRegistrar{
		spaces:   make(map[string]string),
		contacts: make(map[string]string),
	}
}

func (r *fakeBusinessRegistrar) CreateCompanySpace(_ context.Context, _, spaceName string) (string, error) {
	r.nextSpaceID++
	id := fmt.Sprintf("space-%d", r.nextSpaceID)
	r.spaces[id] = spaceName
	return id, nil
}

func (r *fakeBusinessRegistrar) CreateLocationContact(_ context.Context, _, _, venueName, _ string) (string, error) {
	r.nextContactID++
	id := fmt.Sprintf("contact-%d", r.nextContactID)
	r.contacts[id] = venueName
	return id, nil
}

type fakeMapMembership struct {
	members map[string]bool // key: userID
}

func (f *fakeMapMembership) IsMember(_ context.Context, userID, _ string) (bool, error) {
	return f.members[userID], nil
}

type fakeAssetCreator struct {
	nextID int
	assets map[string]string // assetID -> assetName
}

func newFakeAssetCreator() *fakeAssetCreator {
	return &fakeAssetCreator{assets: make(map[string]string)}
}

func (a *fakeAssetCreator) CreateBookableAsset(_ context.Context, _, _, assetName string) (string, error) {
	a.nextID++
	id := fmt.Sprintf("asset-%d", a.nextID)
	a.assets[id] = assetName
	return id, nil
}

type fakeTermsSetter struct {
	terms map[string]*Terms // key: spaceID+":"+assetID
}

func newFakeTermsSetter() *fakeTermsSetter {
	return &fakeTermsSetter{terms: make(map[string]*Terms)}
}

func (s *fakeTermsSetter) SetAssetDefaultTerms(_ context.Context, spaceID, assetID string, terms *Terms) error {
	s.terms[spaceID+":"+assetID] = terms
	return nil
}

type fakeAvailHappeningCreator struct {
	nextID     int
	happenings map[string]string // happeningID -> assetID
}

func newFakeAvailHappeningCreator() *fakeAvailHappeningCreator {
	return &fakeAvailHappeningCreator{happenings: make(map[string]string)}
}

func (c *fakeAvailHappeningCreator) CreateAvailabilityHappening(_ context.Context, _, _, assetID, _ string) (string, error) {
	c.nextID++
	id := fmt.Sprintf("hap-%d", c.nextID)
	c.happenings[id] = assetID
	return id, nil
}

type fakeSlotPriceSetter struct {
	prices map[string]*Terms // key: happeningID+":"+slotID
}

func newFakeSlotPriceSetter() *fakeSlotPriceSetter {
	return &fakeSlotPriceSetter{prices: make(map[string]*Terms)}
}

func (s *fakeSlotPriceSetter) SetSlotPrice(_ context.Context, _, _, happeningID, slotID string, terms *Terms) error {
	s.prices[happeningID+":"+slotID] = terms
	return nil
}

// --- escape-room fixture helpers ---

// eurAmount creates a EUR Amount where value is in cents (100 = €1.00, 2000 = €20.00).
func eurAmount(cents int64) money.Amount {
	return money.Amount{Currency: "EUR", Value: decimal.Decimal64p2(cents)}
}

// escapeRoomAssetDefault returns the asset-level default terms for the fixture.
// PerAsset EUR 20.00, PerPerson EUR 10.00, PrepayOptional.
func escapeRoomAssetDefault() *Terms {
	return &Terms{
		PerAsset:  eurAmount(2000),
		PerPerson: eurAmount(1000),
		Prepay:    PrepayOptional,
	}
}

// escapeRoomFridaySlot returns the Friday-evening slot override.
// PerAsset EUR 20.00, PerPerson EUR 15.00, PrepayRequired.
func escapeRoomFridaySlot() *Terms {
	return &Terms{
		PerAsset:  eurAmount(2000),
		PerPerson: eurAmount(1500),
		Prepay:    PrepayRequired,
	}
}

// --- AC tests ---

// TestAC_RegisterBusinessCreatesSpaceVenueMember verifies
// AC: register-business-creates-space-venue-member
func TestAC_RegisterBusinessCreatesSpaceVenueMember(t *testing.T) {
	reg := newFakeBusinessRegistrar()
	result, err := RegisterBusiness(context.Background(), RegisterBusinessRequest{
		UserID:       "user-1",
		BusinessName: "Escape HQ",
		VenueName:    "Main Venue",
		VenueAddress: "123 Puzzle St",
	}, reg)
	if err != nil {
		t.Fatalf("RegisterBusiness: %v", err)
	}
	if result.SpaceID == "" {
		t.Error("SpaceID is empty")
	}
	if result.VenueContactID == "" {
		t.Error("VenueContactID is empty")
	}
	if _, ok := reg.spaces[result.SpaceID]; !ok {
		t.Errorf("space %q not found in registrar", result.SpaceID)
	}
	if _, ok := reg.contacts[result.VenueContactID]; !ok {
		t.Errorf("contact %q not found in registrar", result.VenueContactID)
	}
}

// TestAC_RegisterBusinessRequiresUserID verifies that register-business
// rejects an empty userID before calling the registrar.
func TestAC_RegisterBusinessRequiresUserID(t *testing.T) {
	reg := newFakeBusinessRegistrar()
	_, err := RegisterBusiness(context.Background(), RegisterBusinessRequest{
		UserID:       "",
		BusinessName: "Escape HQ",
	}, reg)
	if err == nil {
		t.Fatal("expected error for empty userID, got nil")
	}
}

// TestAC_RegisterBusinessRequiresBusinessName verifies that register-business
// rejects an empty businessName.
func TestAC_RegisterBusinessRequiresBusinessName(t *testing.T) {
	reg := newFakeBusinessRegistrar()
	_, err := RegisterBusiness(context.Background(), RegisterBusinessRequest{
		UserID:       "user-1",
		BusinessName: "",
	}, reg)
	if err == nil {
		t.Fatal("expected error for empty businessName, got nil")
	}
}

// TestAC_NonMemberCannotRegisterOrModify verifies
// AC: non-member-cannot-register-or-modify
// AssertMembership returns ErrNotMember for a user not in the space.
func TestAC_NonMemberCannotRegisterOrModify(t *testing.T) {
	m := &fakeMapMembership{members: map[string]bool{"user-1": true}}

	// user-1 is a member — should succeed.
	err := AssertMembership(context.Background(), "user-1", "space-1", m)
	if err != nil {
		t.Errorf("user-1 is a member but got error: %v", err)
	}

	// user-2 is NOT a member — should get ErrNotMember.
	err = AssertMembership(context.Background(), "user-2", "space-1", m)
	if err == nil {
		t.Fatal("expected ErrNotMember for non-member user-2, got nil")
	}
	if !errors.Is(err, ErrNotMember) {
		t.Errorf("expected errors.Is(err, ErrNotMember), got: %v", err)
	}
}

// TestAC_PriceResolutionSlotWins verifies
// AC: price-resolution-slot-wins
func TestAC_PriceResolutionSlotWins(t *testing.T) {
	slot := escapeRoomFridaySlot()
	hap := escapeRoomAssetDefault()
	asset := escapeRoomAssetDefault()

	resolved := ResolveTerms(slot, hap, asset)
	if resolved == nil {
		t.Fatal("ResolveTerms returned nil, want slot terms")
	}
	if resolved.Prepay != PrepayRequired {
		t.Errorf("Prepay = %q, want required (slot override)", resolved.Prepay)
	}
	if resolved.PerPerson.Value != eurAmount(1500).Value {
		t.Errorf("PerPerson = %v, want 1500 (slot override)", resolved.PerPerson.Value)
	}
}

// TestAC_PriceResolutionAssetDefaultWins verifies
// AC: price-resolution-asset-default-wins
func TestAC_PriceResolutionAssetDefaultWins(t *testing.T) {
	asset := escapeRoomAssetDefault()

	resolved := ResolveTerms(nil, nil, asset)
	if resolved == nil {
		t.Fatal("ResolveTerms returned nil, want asset default")
	}
	if resolved.Prepay != PrepayOptional {
		t.Errorf("Prepay = %q, want optional (asset default)", resolved.Prepay)
	}
	if resolved.PerPerson.Value != eurAmount(1000).Value {
		t.Errorf("PerPerson = %v, want 1000 (asset default)", resolved.PerPerson.Value)
	}
}

// TestAC_PriceResolutionUnpriced verifies
// AC: price-resolution-unpriced
func TestAC_PriceResolutionUnpriced(t *testing.T) {
	resolved := ResolveTerms(nil, nil, nil)
	if resolved != nil {
		t.Errorf("ResolveTerms(nil, nil, nil) = %+v, want nil (unpriced)", resolved)
	}
}

// TestAC_PriceResolutionHappeningLevelWinsOverAssetDefault verifies
// AC: price-resolution-happening-level-wins-over-asset-default
func TestAC_PriceResolutionHappeningLevelWinsOverAssetDefault(t *testing.T) {
	hapTerms := &Terms{
		PerAsset:  eurAmount(3000),
		PerPerson: eurAmount(1200),
		Prepay:    PrepayRequired,
	}
	asset := escapeRoomAssetDefault()

	resolved := ResolveTerms(nil, hapTerms, asset)
	if resolved == nil {
		t.Fatal("ResolveTerms returned nil, want happening-level terms")
	}
	if resolved.PerAsset.Value != eurAmount(3000).Value {
		t.Errorf("PerAsset = %v, want 3000 (happening level)", resolved.PerAsset.Value)
	}
	if resolved.PerPerson.Value != eurAmount(1200).Value {
		t.Errorf("PerPerson = %v, want 1200 (happening level)", resolved.PerPerson.Value)
	}
	if resolved.Prepay != PrepayRequired {
		t.Errorf("Prepay = %q, want required (happening level)", resolved.Prepay)
	}
}

// TestAC_FullEscapeRoomLadderFixture verifies
// AC: full-escape-room-ladder-fixture
// Monday → asset default; Friday-evening → slot override; all-nil → unpriced.
func TestAC_FullEscapeRoomLadderFixture(t *testing.T) {
	assetDefault := escapeRoomAssetDefault()
	fridaySlot := escapeRoomFridaySlot()

	// Monday: no slot, no happening price → asset default wins.
	monday := ResolveTerms(nil, nil, assetDefault)
	if monday == nil {
		t.Fatal("Monday: expected asset default, got nil")
	}
	if monday.Prepay != PrepayOptional {
		t.Errorf("Monday Prepay = %q, want optional", monday.Prepay)
	}
	// Total(3): 2000 + 1000*3 = 5000 (in cents)
	mondayTotal := monday.Total(3)
	if mondayTotal.Value != decimal.Decimal64p2(5000) {
		t.Errorf("Monday Total(3) = %v, want 5000 (€50.00)", mondayTotal.Value)
	}
	if mondayTotal.Currency != "EUR" {
		t.Errorf("Monday Total currency = %q, want EUR", mondayTotal.Currency)
	}

	// Friday-evening: slot override wins.
	friday := ResolveTerms(fridaySlot, nil, assetDefault)
	if friday == nil {
		t.Fatal("Friday: expected slot override, got nil")
	}
	if friday.Prepay != PrepayRequired {
		t.Errorf("Friday Prepay = %q, want required", friday.Prepay)
	}
	// Total(3): 2000 + 1500*3 = 6500 (in cents)
	fridayTotal := friday.Total(3)
	if fridayTotal.Value != decimal.Decimal64p2(6500) {
		t.Errorf("Friday Total(3) = %v, want 6500 (€65.00)", fridayTotal.Value)
	}

	// All nil → unpriced.
	unpriced := ResolveTerms(nil, nil, nil)
	if unpriced != nil {
		t.Errorf("unpriced: expected nil, got %+v", unpriced)
	}
}

// TestAC_ResolveTermsReturnsCopy verifies that ResolveTerms returns a copy:
// mutating the result does not affect the input.
func TestAC_ResolveTermsReturnsCopy(t *testing.T) {
	asset := escapeRoomAssetDefault()
	resolved := ResolveTerms(nil, nil, asset)
	if resolved == nil {
		t.Fatal("expected non-nil")
	}
	// Mutate the result.
	resolved.Prepay = PrepayRequired
	// Original must be unchanged.
	if asset.Prepay != PrepayOptional {
		t.Errorf("original asset.Prepay mutated to %q", asset.Prepay)
	}
}

// TestAC_ConsoleFlowEndToEnd verifies
// AC: console-flow-end-to-end
func TestAC_ConsoleFlowEndToEnd(t *testing.T) {
	reg := newFakeBusinessRegistrar()
	assets := newFakeAssetCreator()
	termsSetter := newFakeTermsSetter()
	hapCreator := newFakeAvailHappeningCreator()
	slotSetter := newFakeSlotPriceSetter()

	assetDefault := escapeRoomAssetDefault()
	fridaySlot := escapeRoomFridaySlot()

	ports := ConsoleFlowPorts{
		Membership:   &fakeMapMembership{members: map[string]bool{"owner-1": true}},
		Registrar:    reg,
		AssetCreator: assets,
		TermsSetter:  termsSetter,
		HapCreator:   hapCreator,
		SlotSetter:   slotSetter,
	}

	state, err := RunConsoleFlow(
		context.Background(),
		"owner-1", "Escape HQ", "Main Venue",
		"Escape Room A", "slot-fri-evening",
		assetDefault, fridaySlot,
		ports,
	)
	if err != nil {
		t.Fatalf("RunConsoleFlow: %v", err)
	}

	// All IDs must be populated.
	if state.SpaceID == "" {
		t.Error("SpaceID is empty")
	}
	if state.VenueContactID == "" {
		t.Error("VenueContactID is empty")
	}
	if state.AssetID == "" {
		t.Error("AssetID is empty")
	}
	if state.AvailHappeningID == "" {
		t.Error("AvailHappeningID is empty")
	}

	// Asset default terms must be stored.
	termsKey := state.SpaceID + ":" + state.AssetID
	storedTerms, ok := termsSetter.terms[termsKey]
	if !ok {
		t.Errorf("asset default terms not stored for key %q", termsKey)
	} else if storedTerms.Prepay != PrepayOptional {
		t.Errorf("stored terms Prepay = %q, want optional", storedTerms.Prepay)
	}

	// Slot price override must be stored.
	slotKey := state.AvailHappeningID + ":slot-fri-evening"
	storedSlotTerms, ok := slotSetter.prices[slotKey]
	if !ok {
		t.Errorf("slot price not stored for key %q", slotKey)
	} else if storedSlotTerms.Prepay != PrepayRequired {
		t.Errorf("slot terms Prepay = %q, want required", storedSlotTerms.Prepay)
	}

	// Verify price resolution with the fixture.
	mondayResolved := ResolveTerms(nil, nil, assetDefault)
	if mondayResolved == nil {
		t.Fatal("Monday ResolveTerms returned nil")
	}
	mondayTotal := mondayResolved.Total(3)
	if mondayTotal.Value != decimal.Decimal64p2(5000) {
		t.Errorf("Monday Total(3) = %v, want 5000", mondayTotal.Value)
	}

	fridayResolved := ResolveTerms(fridaySlot, nil, assetDefault)
	if fridayResolved == nil {
		t.Fatal("Friday ResolveTerms returned nil")
	}
	fridayTotal := fridayResolved.Total(3)
	if fridayTotal.Value != decimal.Decimal64p2(6500) {
		t.Errorf("Friday Total(3) = %v, want 6500", fridayTotal.Value)
	}
}

// TestAC_ConsoleFlowRequiresUserID verifies console flow rejects empty userID.
func TestAC_ConsoleFlowRequiresUserID(t *testing.T) {
	ports := ConsoleFlowPorts{
		Membership:   &fakeMapMembership{},
		Registrar:    newFakeBusinessRegistrar(),
		AssetCreator: newFakeAssetCreator(),
		TermsSetter:  newFakeTermsSetter(),
		HapCreator:   newFakeAvailHappeningCreator(),
		SlotSetter:   newFakeSlotPriceSetter(),
	}
	_, err := RunConsoleFlow(context.Background(), "", "Escape HQ", "Venue", "Asset", "", nil, nil, ports)
	if err == nil {
		t.Fatal("expected error for empty userID, got nil")
	}
}

// TestTermsTotal_ZeroParticipants verifies Terms.Total(0) = PerAsset only.
func TestTermsTotal_ZeroParticipants(t *testing.T) {
	terms := &Terms{
		PerAsset:  eurAmount(2000),
		PerPerson: eurAmount(1000),
		Prepay:    PrepayOptional,
	}
	total := terms.Total(0)
	if total.Value != decimal.Decimal64p2(2000) {
		t.Errorf("Total(0) = %v, want 2000 (per-asset only)", total.Value)
	}
}

// TestTermsTotal_NegativeParticipants verifies Terms.Total(-1) clamps to 0.
func TestTermsTotal_NegativeParticipants(t *testing.T) {
	terms := &Terms{
		PerAsset:  eurAmount(2000),
		PerPerson: eurAmount(1000),
	}
	total := terms.Total(-1)
	if total.Value != decimal.Decimal64p2(2000) {
		t.Errorf("Total(-1) = %v, want 2000 (clamp negative to 0)", total.Value)
	}
}

// TestTermsTotal_CurrencyFallbackToPerPerson verifies currency fallback when
// PerAsset.Currency is empty.
func TestTermsTotal_CurrencyFallbackToPerPerson(t *testing.T) {
	terms := &Terms{
		PerAsset:  money.Amount{Value: decimal.Decimal64p2(0)}, // no currency
		PerPerson: eurAmount(1000),
	}
	total := terms.Total(2)
	if total.Currency != "EUR" {
		t.Errorf("Total currency = %q, want EUR (fallback from PerPerson)", total.Currency)
	}
	if total.Value != decimal.Decimal64p2(2000) {
		t.Errorf("Total(2) = %v, want 2000", total.Value)
	}
}
