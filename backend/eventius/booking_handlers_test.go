package eventius

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// --- handler-level fakes ---

// fakeBookingIdentity maps a bearer token directly to a userID; empty token
// means unauthenticated.
type fakeBookingIdentity struct{}

func (fakeBookingIdentity) UserID(_ context.Context, token string) (string, bool) {
	return token, token != ""
}

// failingLockStore wraps a fakeLockStore and injects a Decrement error.
type failingLockStore struct {
	inner        *fakeLockStore
	decrementErr error
	getErr       error
}

func (s *failingLockStore) Increment(ctx context.Context, spaceID, assetID string, occurrenceStart time.Time, bookingID string, capacity int) error {
	return s.inner.Increment(ctx, spaceID, assetID, occurrenceStart, bookingID, capacity)
}

func (s *failingLockStore) Decrement(ctx context.Context, spaceID, assetID string, occurrenceStart time.Time, bookingID string) error {
	if s.decrementErr != nil {
		return s.decrementErr
	}
	return s.inner.Decrement(ctx, spaceID, assetID, occurrenceStart, bookingID)
}

func (s *failingLockStore) Get(ctx context.Context, spaceID, assetID string, occurrenceStart time.Time) (*ReservationLock, error) {
	if s.getErr != nil {
		return nil, s.getErr
	}
	return s.inner.Get(ctx, spaceID, assetID, occurrenceStart)
}

// --- test harness ---

type bookingHandlerFixture struct {
	handler  *BookingHandler
	mux      *http.ServeMux
	bookings *fakeBookingStore
	locks    *fakeLockStore
	contacts *fakeContactCreator
	expander *fakeAvailabilityExpander
}

func newBookingHandlerFixture(membership Membership) *bookingHandlerFixture {
	f := &bookingHandlerFixture{
		bookings: newFakeBookingStore(),
		locks:    newFakeLockStore(),
		contacts: newFakeContactCreator(),
		expander: &fakeAvailabilityExpander{},
	}
	f.handler = NewBookingHandler(f.bookings, f.locks, f.contacts, f.expander,
		membership, fakeBookingIdentity{}, fixedClock, seqIDGen)
	f.mux = http.NewServeMux()
	f.handler.Register(f.mux)
	return f
}

func (f *bookingHandlerFixture) do(t *testing.T, method, path, bearer, body string) *httptest.ResponseRecorder {
	t.Helper()
	var reader *strings.Reader
	if body != "" {
		reader = strings.NewReader(body)
	} else {
		reader = strings.NewReader("")
	}
	req := httptest.NewRequest(method, path, reader)
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	rec := httptest.NewRecorder()
	f.mux.ServeHTTP(rec, req)
	return rec
}

func createBookingBody(assetID string, capacity int) string {
	body, _ := json.Marshal(map[string]any{
		"assetID":             assetID,
		"scheduleHappeningID": "sched1",
		"occurrenceStart":     testOccurrence.Format(time.RFC3339),
		"customerContactID":   "contact1",
		"capacity":            capacity,
	})
	return string(body)
}

// --- NewBookingHandler defaults ---

func TestNewBookingHandler_AppliesProductionDefaults(t *testing.T) {
	h := NewBookingHandler(newFakeBookingStore(), newFakeLockStore(), newFakeContactCreator(),
		&fakeAvailabilityExpander{}, fakeMembership{member: true}, fakeBookingIdentity{}, nil, nil)
	if h.now == nil {
		t.Error("now default not applied")
	}
	if h.newID == nil {
		t.Error("newID default not applied")
	}
	if id := h.newID(); id == "" {
		t.Error("default newID returned empty id")
	}
	if h.now().IsZero() {
		t.Error("default now returned zero time")
	}
}

// --- createBooking ---

func TestCreateBookingHandler_HappyPath(t *testing.T) {
	idCounter.Store(1000)
	f := newBookingHandlerFixture(fakeMembership{member: true})
	rec := f.do(t, http.MethodPost, "/v0/api4eventius/spaces/space1/bookings", "u1", createBookingBody("asset1", 1))
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201; body: %s", rec.Code, rec.Body.String())
	}
	var b Booking
	if err := json.Unmarshal(rec.Body.Bytes(), &b); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	// The HTTP body carries no confirmation modes, so the mode resolves to
	// auto and the booking is confirmed on creation.
	if b.Status != BookingStatusConfirmed {
		t.Errorf("status = %q, want confirmed (auto mode default)", b.Status)
	}
	if b.SpaceID != "space1" || b.AssetID != "asset1" {
		t.Errorf("spaceID/assetID = %q/%q, want space1/asset1", b.SpaceID, b.AssetID)
	}
}

func TestCreateBookingHandler_WalkInCustomer(t *testing.T) {
	idCounter.Store(1100)
	f := newBookingHandlerFixture(fakeMembership{member: true})
	body, _ := json.Marshal(map[string]any{
		"assetID":             "asset1",
		"scheduleHappeningID": "sched1",
		"occurrenceStart":     testOccurrence.Format(time.RFC3339),
		"walkInName":          "Jane Doe",
		"walkInEmail":         "jane@example.com",
	})
	rec := f.do(t, http.MethodPost, "/v0/api4eventius/spaces/space1/bookings", "u1", string(body))
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201; body: %s", rec.Code, rec.Body.String())
	}
	if len(f.contacts.contacts) != 1 {
		t.Errorf("contacts created = %d, want 1", len(f.contacts.contacts))
	}
}

func TestCreateBookingHandler_Unauthorized(t *testing.T) {
	f := newBookingHandlerFixture(fakeMembership{member: true})
	rec := f.do(t, http.MethodPost, "/v0/api4eventius/spaces/space1/bookings", "", createBookingBody("asset1", 1))
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rec.Code)
	}
}

func TestCreateBookingHandler_Forbidden(t *testing.T) {
	f := newBookingHandlerFixture(fakeMembership{member: false})
	rec := f.do(t, http.MethodPost, "/v0/api4eventius/spaces/space1/bookings", "u1", createBookingBody("asset1", 1))
	if rec.Code != http.StatusForbidden {
		t.Errorf("status = %d, want 403", rec.Code)
	}
}

func TestCreateBookingHandler_MembershipError(t *testing.T) {
	f := newBookingHandlerFixture(fakeMembership{err: errors.New("boom")})
	rec := f.do(t, http.MethodPost, "/v0/api4eventius/spaces/space1/bookings", "u1", createBookingBody("asset1", 1))
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}

func TestCreateBookingHandler_BadJSON(t *testing.T) {
	f := newBookingHandlerFixture(fakeMembership{member: true})
	rec := f.do(t, http.MethodPost, "/v0/api4eventius/spaces/space1/bookings", "u1", "{not json")
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}

func TestCreateBookingHandler_CapacityExceeded(t *testing.T) {
	idCounter.Store(1200)
	f := newBookingHandlerFixture(fakeMembership{member: true})
	rec := f.do(t, http.MethodPost, "/v0/api4eventius/spaces/space1/bookings", "u1", createBookingBody("asset1", 1))
	if rec.Code != http.StatusCreated {
		t.Fatalf("first booking: status = %d, want 201", rec.Code)
	}
	rec = f.do(t, http.MethodPost, "/v0/api4eventius/spaces/space1/bookings", "u1", createBookingBody("asset1", 1))
	if rec.Code != http.StatusConflict {
		t.Errorf("second booking: status = %d, want 409; body: %s", rec.Code, rec.Body.String())
	}
}

func TestCreateBookingHandler_InternalError(t *testing.T) {
	idCounter.Store(1300)
	f := newBookingHandlerFixture(fakeMembership{member: true})
	// Missing customer (no customerContactID, no walkInName) yields an internal error.
	body, _ := json.Marshal(map[string]any{
		"assetID":             "asset1",
		"scheduleHappeningID": "sched1",
		"occurrenceStart":     testOccurrence.Format(time.RFC3339),
	})
	rec := f.do(t, http.MethodPost, "/v0/api4eventius/spaces/space1/bookings", "u1", string(body))
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500; body: %s", rec.Code, rec.Body.String())
	}
}

// --- confirmBooking ---

func TestConfirmBookingHandler_HappyPath(t *testing.T) {
	idCounter.Store(1400)
	f := newBookingHandlerFixture(fakeMembership{member: true})
	b, err := CreateBooking(context.Background(), makeBookingReq("space1", "asset1", "sched1", "contact1"),
		seqIDGen, fixedClock, f.locks, f.bookings, f.contacts, nil, nil)
	if err != nil {
		t.Fatalf("seed booking: %v", err)
	}
	rec := f.do(t, http.MethodPost, "/v0/api4eventius/spaces/space1/bookings/"+b.ID+"/confirm", "u1", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body: %s", rec.Code, rec.Body.String())
	}
	var got Booking
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.Status != BookingStatusConfirmed {
		t.Errorf("status = %q, want confirmed", got.Status)
	}
}

func TestConfirmBookingHandler_NotFound(t *testing.T) {
	f := newBookingHandlerFixture(fakeMembership{member: true})
	rec := f.do(t, http.MethodPost, "/v0/api4eventius/spaces/space1/bookings/nope/confirm", "u1", "")
	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestConfirmBookingHandler_IllegalTransition(t *testing.T) {
	idCounter.Store(1500)
	f := newBookingHandlerFixture(fakeMembership{member: true})
	b, err := CreateBooking(context.Background(), makeBookingReq("space1", "asset1", "sched1", "contact1"),
		seqIDGen, fixedClock, f.locks, f.bookings, f.contacts, nil, nil)
	if err != nil {
		t.Fatalf("seed booking: %v", err)
	}
	if _, err = CancelBooking(context.Background(), "space1", b.ID, fixedClock, f.locks, f.bookings, nil, nil); err != nil {
		t.Fatalf("cancel booking: %v", err)
	}
	rec := f.do(t, http.MethodPost, "/v0/api4eventius/spaces/space1/bookings/"+b.ID+"/confirm", "u1", "")
	if rec.Code != http.StatusConflict {
		t.Errorf("confirm cancelled: status = %d, want 409", rec.Code)
	}
}

func TestConfirmBookingHandler_Unauthorized(t *testing.T) {
	f := newBookingHandlerFixture(fakeMembership{member: true})
	rec := f.do(t, http.MethodPost, "/v0/api4eventius/spaces/space1/bookings/b1/confirm", "", "")
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rec.Code)
	}
}

func TestConfirmBookingHandler_InternalError(t *testing.T) {
	failing := &failingBookingStore{
		getBooking: Booking{ID: "b1", SpaceID: "space1", Status: BookingStatusHeld},
		updateErr:  errors.New("db down"),
	}
	h := NewBookingHandler(failing, newFakeLockStore(), newFakeContactCreator(), &fakeAvailabilityExpander{},
		fakeMembership{member: true}, fakeBookingIdentity{}, fixedClock, seqIDGen)
	mux := http.NewServeMux()
	h.Register(mux)
	req := httptest.NewRequest(http.MethodPost, "/v0/api4eventius/spaces/space1/bookings/b1/confirm", nil)
	req.Header.Set("Authorization", "Bearer u1")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}

// --- cancelBooking ---

func TestCancelBookingHandler_HappyPath(t *testing.T) {
	idCounter.Store(1700)
	f := newBookingHandlerFixture(fakeMembership{member: true})
	b, err := CreateBooking(context.Background(), makeBookingReq("space1", "asset1", "sched1", "contact1"),
		seqIDGen, fixedClock, f.locks, f.bookings, f.contacts, nil, nil)
	if err != nil {
		t.Fatalf("seed booking: %v", err)
	}
	rec := f.do(t, http.MethodPost, "/v0/api4eventius/spaces/space1/bookings/"+b.ID+"/cancel", "u1", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body: %s", rec.Code, rec.Body.String())
	}
	var got Booking
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.Status != BookingStatusCancelled {
		t.Errorf("status = %q, want cancelled", got.Status)
	}
	// Lock released.
	lock, _ := f.locks.Get(context.Background(), "space1", "asset1", testOccurrence)
	if lock != nil {
		t.Errorf("lock not released after cancel via handler")
	}
}

func TestCancelBookingHandler_NotFound(t *testing.T) {
	f := newBookingHandlerFixture(fakeMembership{member: true})
	rec := f.do(t, http.MethodPost, "/v0/api4eventius/spaces/space1/bookings/nope/cancel", "u1", "")
	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestCancelBookingHandler_IllegalTransition(t *testing.T) {
	idCounter.Store(1800)
	f := newBookingHandlerFixture(fakeMembership{member: true})
	b, err := CreateBooking(context.Background(), makeBookingReq("space1", "asset1", "sched1", "contact1"),
		seqIDGen, fixedClock, f.locks, f.bookings, f.contacts, nil, nil)
	if err != nil {
		t.Fatalf("seed booking: %v", err)
	}
	if _, err = CancelBooking(context.Background(), "space1", b.ID, fixedClock, f.locks, f.bookings, nil, nil); err != nil {
		t.Fatalf("first cancel: %v", err)
	}
	rec := f.do(t, http.MethodPost, "/v0/api4eventius/spaces/space1/bookings/"+b.ID+"/cancel", "u1", "")
	if rec.Code != http.StatusConflict {
		t.Errorf("cancel cancelled: status = %d, want 409", rec.Code)
	}
}

func TestCancelBookingHandler_InternalError(t *testing.T) {
	failing := &failingBookingStore{
		getBooking: Booking{ID: "b1", SpaceID: "space1", Status: BookingStatusHeld},
		updateErr:  errors.New("db down"),
	}
	h := NewBookingHandler(failing, newFakeLockStore(), newFakeContactCreator(), &fakeAvailabilityExpander{},
		fakeMembership{member: true}, fakeBookingIdentity{}, fixedClock, seqIDGen)
	mux := http.NewServeMux()
	h.Register(mux)
	req := httptest.NewRequest(http.MethodPost, "/v0/api4eventius/spaces/space1/bookings/b1/cancel", nil)
	req.Header.Set("Authorization", "Bearer u1")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}

// --- queryAvailability ---

func TestQueryAvailabilityHandler_WithRange(t *testing.T) {
	f := newBookingHandlerFixture(fakeMembership{member: true})
	f.expander.occurrences = []AvailabilityOccurrence{
		{HappeningID: "avail1", OccurrenceStart: testOccurrence, OccurrenceEnd: testOccurrence.Add(time.Hour), AvailableCapacity: 2},
	}
	from := testOccurrence.Add(-time.Hour).Format(time.RFC3339)
	to := testOccurrence.Add(2 * time.Hour).Format(time.RFC3339)
	rec := f.do(t, http.MethodGet,
		"/v0/api4eventius/spaces/space1/assets/asset1/availability?from="+from+"&to="+to, "u1", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body: %s", rec.Code, rec.Body.String())
	}
	var results []AvailabilityOccurrence
	if err := json.Unmarshal(rec.Body.Bytes(), &results); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(results) != 1 || results[0].HappeningID != "avail1" {
		t.Errorf("results = %+v, want 1 occurrence avail1", results)
	}
}

func TestQueryAvailabilityHandler_DefaultRange(t *testing.T) {
	f := newBookingHandlerFixture(fakeMembership{member: true})
	// testOccurrence (2026-07-20) is within [testNow, testNow+30d).
	f.expander.occurrences = []AvailabilityOccurrence{
		{HappeningID: "avail1", OccurrenceStart: testOccurrence, OccurrenceEnd: testOccurrence.Add(time.Hour), AvailableCapacity: 1},
	}
	rec := f.do(t, http.MethodGet, "/v0/api4eventius/spaces/space1/assets/asset1/availability", "u1", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body: %s", rec.Code, rec.Body.String())
	}
	var results []AvailabilityOccurrence
	if err := json.Unmarshal(rec.Body.Bytes(), &results); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(results) != 1 {
		t.Errorf("results = %d, want 1 (default 30-day range from now)", len(results))
	}
}

func TestQueryAvailabilityHandler_BadFromDate(t *testing.T) {
	f := newBookingHandlerFixture(fakeMembership{member: true})
	rec := f.do(t, http.MethodGet, "/v0/api4eventius/spaces/space1/assets/asset1/availability?from=notadate", "u1", "")
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}

func TestQueryAvailabilityHandler_BadToDate(t *testing.T) {
	f := newBookingHandlerFixture(fakeMembership{member: true})
	from := testOccurrence.Format(time.RFC3339)
	rec := f.do(t, http.MethodGet, "/v0/api4eventius/spaces/space1/assets/asset1/availability?from="+from+"&to=notadate", "u1", "")
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}

func TestQueryAvailabilityHandler_InternalError(t *testing.T) {
	h := NewBookingHandler(newFakeBookingStore(), newFakeLockStore(), newFakeContactCreator(),
		failingExpander{err: errors.New("calendarius down")},
		fakeMembership{member: true}, fakeBookingIdentity{}, fixedClock, seqIDGen)
	mux := http.NewServeMux()
	h.Register(mux)
	req := httptest.NewRequest(http.MethodGet, "/v0/api4eventius/spaces/space1/assets/asset1/availability", nil)
	req.Header.Set("Authorization", "Bearer u1")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}

func TestQueryAvailabilityHandler_Forbidden(t *testing.T) {
	f := newBookingHandlerFixture(fakeMembership{member: false})
	rec := f.do(t, http.MethodGet, "/v0/api4eventius/spaces/space1/assets/asset1/availability", "u1", "")
	if rec.Code != http.StatusForbidden {
		t.Errorf("status = %d, want 403", rec.Code)
	}
}
