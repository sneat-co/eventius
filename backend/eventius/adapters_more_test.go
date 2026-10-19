package eventius

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
)

func TestAdaptersAndHelpersMore(t *testing.T) {
	// NewHappeningCreatorTODO
	hc := NewHappeningCreatorTODO()
	if _, err := hc.CreateHappening(context.Background(), "u1", "s1", HappeningSpec{}); err == nil {
		t.Fatal("expected error from placeholder happening creator")
	}

	// formatInt negative
	if got := formatInt(-42); got != "-42" {
		t.Fatalf("expected -42, got %q", got)
	}
	if got := formatBelowMinimumDetail(-2, 5); got != "-2 confirmed, below 5 minimum" {
		t.Fatalf("unexpected detail: %q", got)
	}

	// noopAttentionStore methods
	nas := newNoopAttentionStore()
	if err := nas.CreateAttention(context.Background(), AttentionItem{}); err != nil {
		t.Fatal(err)
	}
	if err := nas.ResolveAttention(context.Background(), "s", "e", AttentionBelowMinimum, time.Now()); err != nil {
		t.Fatal(err)
	}
	if items, err := nas.ListByEvent(context.Background(), "s", "e"); err != nil || items != nil {
		t.Fatalf("expected nil, got %v, %v", items, err)
	}
	if items, err := nas.ListOpenBySpace(context.Background(), "s"); err != nil || items != nil {
		t.Fatalf("expected nil, got %v, %v", items, err)
	}

	// noopAttentionEmitter
	nae := NewAttentionEmitterTODO()
	if err := nae.Emit(context.Background(), AttentionItem{}); err != nil {
		t.Fatal(err)
	}

	// Handler options
	var h Handler
	WithAttentionStore(nas)(&h)
	if h.attention != nas {
		t.Fatal("expected attention store set")
	}
	WithAttentionEmitter(nae)(&h)
	if h.attentionEmitter != nae {
		t.Fatal("expected attention emitter set")
	}
	WithInvitationSubmissionAuthorizer(nil)(&h)
}

type errRegistrar struct {
	spaceID        string
	spaceErr       error
	venueContactID string
	venueErr       error
}

func (f errRegistrar) CreateCompanySpace(_ context.Context, _, _ string) (string, error) {
	return f.spaceID, f.spaceErr
}

func (f errRegistrar) CreateLocationContact(_ context.Context, _, _, _, _ string) (string, error) {
	return f.venueContactID, f.venueErr
}

func TestBusinessPorts_RegisterBusiness_Errors(t *testing.T) {
	ctx := context.Background()

	// Missing userID
	if _, err := RegisterBusiness(ctx, RegisterBusinessRequest{}, errRegistrar{}); err == nil {
		t.Fatal("expected error for empty userID")
	}

	// Missing businessName
	if _, err := RegisterBusiness(ctx, RegisterBusinessRequest{UserID: "u1"}, errRegistrar{}); err == nil {
		t.Fatal("expected error for empty businessName")
	}

	// CreateCompanySpace error
	errSpace := errors.New("space err")
	if _, err := RegisterBusiness(ctx, RegisterBusinessRequest{UserID: "u1", BusinessName: "biz"}, errRegistrar{spaceErr: errSpace}); !errors.Is(err, errSpace) {
		t.Fatalf("expected space err, got %v", err)
	}

	// CreateLocationContact error
	errVenue := errors.New("venue err")
	if _, err := RegisterBusiness(ctx, RegisterBusinessRequest{UserID: "u1", BusinessName: "biz"}, errRegistrar{venueErr: errVenue}); !errors.Is(err, errVenue) {
		t.Fatalf("expected venue err, got %v", err)
	}
}

type errMembership struct{ err error }

func (m errMembership) IsMember(_ context.Context, _, _ string) (bool, error) {
	return false, m.err
}

func TestAssertMembership_Error(t *testing.T) {
	errBoom := errors.New("boom")
	if err := AssertMembership(context.Background(), "u1", "s1", errMembership{err: errBoom}); !errors.Is(err, errBoom) {
		t.Fatalf("expected boom, got %v", err)
	}
}

type fakeConsolePorts struct {
	spaceID     string
	spaceErr    error
	venueErr    error
	assetID     string
	assetErr    error
	termsErr    error
	happeningID string
	hapErr      error
	slotErr     error
}

func (p fakeConsolePorts) CreateCompanySpace(_ context.Context, _, _ string) (string, error) {
	return p.spaceID, p.spaceErr
}
func (p fakeConsolePorts) CreateLocationContact(_ context.Context, _, _, _, _ string) (string, error) {
	return "contact-1", p.venueErr
}
func (p fakeConsolePorts) CreateBookableAsset(_ context.Context, _, _, _ string) (string, error) {
	return p.assetID, p.assetErr
}
func (p fakeConsolePorts) SetAssetDefaultTerms(_ context.Context, _, _ string, _ *Terms) error {
	return p.termsErr
}
func (p fakeConsolePorts) CreateAvailabilityHappening(_ context.Context, _, _, _, _ string) (string, error) {
	return p.happeningID, p.hapErr
}
func (p fakeConsolePorts) SetSlotPrice(_ context.Context, _, _, _, _ string, _ *Terms) error {
	return p.slotErr
}

func TestRunConsoleFlow_AllBranches(t *testing.T) {
	ctx := context.Background()

	// Empty userID
	if _, err := RunConsoleFlow(ctx, "", "biz", "venue", "asset", "slot1", nil, nil, ConsoleFlowPorts{}); err == nil {
		t.Fatal("expected error for empty userID")
	}

	// RegisterBusiness fails
	p := fakeConsolePorts{spaceErr: errors.New("biz fail")}
	if _, err := RunConsoleFlow(ctx, "u1", "biz", "venue", "asset", "slot1", nil, nil, ConsoleFlowPorts{Registrar: p}); err == nil {
		t.Fatal("expected register error")
	}

	// CreateBookableAsset fails
	p = fakeConsolePorts{spaceID: "sp1", assetErr: errors.New("asset fail")}
	if _, err := RunConsoleFlow(ctx, "u1", "biz", "venue", "asset", "slot1", nil, nil, ConsoleFlowPorts{Registrar: p, AssetCreator: p}); err == nil {
		t.Fatal("expected asset error")
	}

	// SetAssetDefaultTerms fails
	p = fakeConsolePorts{spaceID: "sp1", assetID: "a1", termsErr: errors.New("terms fail")}
	if _, err := RunConsoleFlow(ctx, "u1", "biz", "venue", "asset", "slot1", &Terms{}, nil, ConsoleFlowPorts{Registrar: p, AssetCreator: p, TermsSetter: p}); err == nil {
		t.Fatal("expected terms error")
	}

	// CreateAvailabilityHappening fails
	p = fakeConsolePorts{spaceID: "sp1", assetID: "a1", hapErr: errors.New("hap fail")}
	if _, err := RunConsoleFlow(ctx, "u1", "biz", "venue", "asset", "slot1", nil, nil, ConsoleFlowPorts{Registrar: p, AssetCreator: p, HapCreator: p}); err == nil {
		t.Fatal("expected happening error")
	}

	// SetSlotPrice fails
	p = fakeConsolePorts{spaceID: "sp1", assetID: "a1", happeningID: "h1", slotErr: errors.New("slot fail")}
	if _, err := RunConsoleFlow(ctx, "u1", "biz", "venue", "asset", "slot1", nil, &Terms{}, ConsoleFlowPorts{Registrar: p, AssetCreator: p, HapCreator: p, SlotSetter: p}); err == nil {
		t.Fatal("expected slot price error")
	}

	// Full happy path
	p = fakeConsolePorts{spaceID: "sp1", assetID: "a1", happeningID: "h1"}
	state, err := RunConsoleFlow(ctx, "u1", "biz", "venue", "asset", "slot1", &Terms{}, &Terms{}, ConsoleFlowPorts{
		Registrar: p, AssetCreator: p, TermsSetter: p, HapCreator: p, SlotSetter: p,
	})
	if err != nil {
		t.Fatalf("unexpected flow error: %v", err)
	}
	if state.SpaceID != "sp1" || state.AssetID != "a1" || state.AvailHappeningID != "h1" {
		t.Fatalf("unexpected state: %+v", state)
	}
}

func TestDuplicateEvent_ErrorBranches(t *testing.T) {
	ctx, db := sneatcoretesting.SetupMemoryDB(t)
	store := NewDalgoStore(db)

	// Missing source event
	if _, err := DuplicateEvent(ctx, store, "sp", "nonexistent", "newID", time.Now()); err == nil {
		t.Fatal("expected error when duplicating missing event")
	}

	// Create duplicate event error
	failingStore := errEventStore{err: errors.New("create failed")}
	// Seed source in memory store
	evt := Event{ID: "src", SpaceID: "sp", Title: "Original", Start: time.Now()}
	if err := store.Create(ctx, evt); err != nil {
		t.Fatal(err)
	}
	failingStore.EventStore = store
	if _, err := DuplicateEvent(ctx, failingStore, "sp", "src", "newID", time.Now()); err == nil {
		t.Fatal("expected error on store.Create")
	}
}

type errEventStore struct {
	EventStore
	err error
}

func (s errEventStore) Create(ctx context.Context, e Event) error {
	return s.err
}

type errAttentionStore struct {
	AttentionStore
	createErr  error
	resolveErr error
}

func (s errAttentionStore) CreateAttention(ctx context.Context, item AttentionItem) error {
	if s.createErr != nil {
		return s.createErr
	}
	return s.AttentionStore.CreateAttention(ctx, item)
}

func (s errAttentionStore) ResolveAttention(ctx context.Context, spaceID, eventID string, kind AttentionKind, resolvedAt time.Time) error {
	if s.resolveErr != nil {
		return s.resolveErr
	}
	return s.AttentionStore.ResolveAttention(ctx, spaceID, eventID, kind, resolvedAt)
}

func TestBookingService_AttentionErrorBranches(t *testing.T) {
	ctx, db := sneatcoretesting.SetupMemoryDB(t)
	locks := newFakeLockStore()
	bookings := newFakeBookingStore()
	contacts := newFakeContactCreator()
	attention := errAttentionStore{
		AttentionStore: NewDalgoAttentionStore(db),
		createErr:      errors.New("attention create failed"),
	}

	req := makeBookingReq("space1", "assetX", "sched1", "contact1")
	req.AssetConfirmationMode = ConfirmationManual

	// CreateBooking attention create error
	if _, err := CreateBooking(ctx, req, seqIDGen, fixedClock, locks, bookings, contacts, attention, nil); err == nil {
		t.Fatal("expected attention create error in CreateBooking")
	}

	// Transition held booking: attention resolve error
	attention.createErr = nil
	attention.resolveErr = errors.New("attention resolve failed")
	locks = newFakeLockStore()
	b, err := CreateBooking(ctx, req, seqIDGen, fixedClock, locks, bookings, contacts, attention, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ConfirmBooking(ctx, "space1", b.ID, fixedClock, bookings, attention); err == nil {
		t.Fatal("expected attention resolve error in ConfirmBooking")
	}
}

func TestBookingHandler_CancelBooking_500Error(t *testing.T) {
	f := newBookingHandlerFixture(fakeMembership{member: true})
	errStore := &errBookingStore{BookingStore: f.bookings, getErr: errors.New("store crash")}
	f.handler.bookings = errStore

	rec := f.do(t, "POST", "/v0/api4eventius/spaces/space1/bookings/b1/cancel", "valid-token", "")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

func TestBookingHandler_CancelBooking_NonMember(t *testing.T) {
	f := newBookingHandlerFixture(fakeMembership{member: false})
	rec := f.do(t, "POST", "/v0/api4eventius/spaces/space1/bookings/b1/cancel", "valid-token", "")
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", rec.Code)
	}
}

func TestCreateEvent_MembershipError(t *testing.T) {
	errBoom := errors.New("boom")
	if _, err := CreateEvent(context.Background(), errMembership{err: errBoom}, nil, "u1", "s1", HappeningSpec{}); !errors.Is(err, errBoom) {
		t.Fatalf("expected boom, got: %v", err)
	}
}

func TestDuplicateEvent_HandlerStoreCreateError(t *testing.T) {
	ctx, db := sneatcoretesting.SetupMemoryDB(t)
	memStore := NewDalgoStore(db)
	evt := Event{ID: "src", SpaceID: "space1", Title: "Party", Start: time.Now(), CreatedBy: "u1"}
	if err := memStore.Create(ctx, evt); err != nil {
		t.Fatal(err)
	}

	failStore := errEventStore{EventStore: memStore, err: errors.New("cannot create")}
	h := NewHandler(failStore, nil, nil, nil, nil, fakeMembership{member: true}, fakeBookingIdentity{}, nil, nil, nil, nil, "")

	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/v0/api4eventius/spaces/space1/events/src/duplicate", nil)
	req.SetPathValue("spaceID", "space1")
	req.SetPathValue("eventID", "src")
	req.Header.Set("Authorization", "Bearer u1")

	h.duplicateEvent(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

type errBookingStore struct {
	BookingStore
	getErr error
}

func (s *errBookingStore) Get(ctx context.Context, spaceID, bookingID string) (Booking, error) {
	if s.getErr != nil {
		return Booking{}, s.getErr
	}
	return s.BookingStore.Get(ctx, spaceID, bookingID)
}
