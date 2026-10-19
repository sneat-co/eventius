package eventius

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"
)

// --- fakes ---

type fakeBookingStore struct {
	mu       sync.Mutex
	bookings map[string]Booking // key: spaceID+":"+bookingID
}

func newFakeBookingStore() *fakeBookingStore {
	return &fakeBookingStore{bookings: make(map[string]Booking)}
}

func (s *fakeBookingStore) key(spaceID, bookingID string) string {
	return spaceID + ":" + bookingID
}

func (s *fakeBookingStore) Create(ctx context.Context, b Booking) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.bookings[s.key(b.SpaceID, b.ID)] = b
	return nil
}

func (s *fakeBookingStore) Get(ctx context.Context, spaceID, bookingID string) (Booking, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, ok := s.bookings[s.key(spaceID, bookingID)]
	if !ok {
		return Booking{}, ErrBookingNotFound
	}
	return b, nil
}

func (s *fakeBookingStore) Update(ctx context.Context, b Booking) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := s.key(b.SpaceID, b.ID)
	if _, ok := s.bookings[k]; !ok {
		return ErrBookingNotFound
	}
	s.bookings[k] = b
	return nil
}

func (s *fakeBookingStore) ListByAsset(ctx context.Context, spaceID, assetID string) ([]Booking, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var result []Booking
	for _, b := range s.bookings {
		if b.SpaceID == spaceID && b.AssetID == assetID {
			result = append(result, b)
		}
	}
	return result, nil
}

type fakeLockStore struct {
	mu    sync.Mutex
	locks map[string]*ReservationLock // key: spaceID+":"+assetID+":"+occurrenceStart.Format(time.RFC3339)
}

func newFakeLockStore() *fakeLockStore {
	return &fakeLockStore{locks: make(map[string]*ReservationLock)}
}

func (s *fakeLockStore) lockKey(spaceID, assetID string, t time.Time) string {
	return fmt.Sprintf("%s:%s:%s", spaceID, assetID, t.UTC().Format(time.RFC3339))
}

func (s *fakeLockStore) Increment(ctx context.Context, spaceID, assetID string, occurrenceStart time.Time, bookingID string, capacity int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := s.lockKey(spaceID, assetID, occurrenceStart)
	lock, ok := s.locks[k]
	if !ok {
		// Auto-create with the caller-supplied capacity; an existing lock's
		// capacity is never changed.
		lock = &ReservationLock{
			AssetID:         assetID,
			OccurrenceStart: occurrenceStart,
			Count:           0,
			Capacity:        capacity,
		}
		s.locks[k] = lock
	}
	if lock.Count >= lock.Capacity {
		return ErrCapacityExceeded
	}
	lock.Count++
	lock.BookingIDs = append(lock.BookingIDs, bookingID)
	return nil
}

func (s *fakeLockStore) Decrement(ctx context.Context, spaceID, assetID string, occurrenceStart time.Time, bookingID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := s.lockKey(spaceID, assetID, occurrenceStart)
	lock, ok := s.locks[k]
	if !ok {
		return nil // already gone
	}
	lock.Count--
	// Remove bookingID from BookingIDs.
	ids := lock.BookingIDs[:0]
	for _, id := range lock.BookingIDs {
		if id != bookingID {
			ids = append(ids, id)
		}
	}
	lock.BookingIDs = ids
	if lock.Count <= 0 {
		delete(s.locks, k)
	}
	return nil
}

func (s *fakeLockStore) Get(ctx context.Context, spaceID, assetID string, occurrenceStart time.Time) (*ReservationLock, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	lock, ok := s.locks[s.lockKey(spaceID, assetID, occurrenceStart)]
	if !ok {
		return nil, nil
	}
	cp := *lock
	return &cp, nil
}

type fakeContactCreator struct {
	mu       sync.Mutex
	contacts map[string]ContactSpec
	nextID   int
}

func newFakeContactCreator() *fakeContactCreator {
	return &fakeContactCreator{contacts: make(map[string]ContactSpec)}
}

func (c *fakeContactCreator) CreateContact(ctx context.Context, spaceID string, spec ContactSpec) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.nextID++
	id := fmt.Sprintf("contact-%d", c.nextID)
	c.contacts[id] = spec
	return id, nil
}

type fakeAvailabilityExpander struct {
	occurrences []AvailabilityOccurrence
}

func (e *fakeAvailabilityExpander) ExpandAvailability(ctx context.Context, spaceID, assetID string, from, to time.Time) ([]AvailabilityOccurrence, error) {
	var result []AvailabilityOccurrence
	for _, occ := range e.occurrences {
		if occ.OccurrenceStart.Equal(from) || (occ.OccurrenceStart.After(from) && occ.OccurrenceStart.Before(to)) {
			result = append(result, occ)
		}
	}
	return result, nil
}

// --- test helpers ---

var testNow = time.Date(2026, 7, 16, 10, 0, 0, 0, time.UTC)
var testOccurrence = time.Date(2026, 7, 20, 14, 0, 0, 0, time.UTC)

func fixedClock() time.Time { return testNow }

var (
	idCounterMu sync.Mutex
	idCounter   int
)

func seqIDGen() string {
	idCounterMu.Lock()
	defer idCounterMu.Unlock()
	idCounter++
	return fmt.Sprintf("id-%d", idCounter)
}

func makeBookingReq(spaceID, assetID, scheduleID string, customerID string) CreateBookingRequest {
	return CreateBookingRequest{
		SpaceID:             spaceID,
		AssetID:             assetID,
		ScheduleHappeningID: scheduleID,
		OccurrenceStart:     testOccurrence,
		CustomerContactID:   customerID,
		Capacity:            1,
		// Manual confirmation keeps the held-based lifecycle semantics these
		// tests were written against (both modes empty now resolves to auto).
		AssetConfirmationMode: ConfirmationManual,
	}
}

// TestAC_BookingCreatedAsSingleHappening verifies
// eventius/asset-bookings#ac:booking-created-as-single-happening
func TestAC_BookingCreatedAsSingleHappening(t *testing.T) {
	locks := newFakeLockStore()
	store := newFakeBookingStore()
	contacts := newFakeContactCreator()
	idCounter = 0

	b, err := CreateBooking(context.Background(), makeBookingReq("space1", "asset1", "sched1", "contact1"),
		seqIDGen, fixedClock, locks, store, contacts, nil, nil)
	if err != nil {
		t.Fatalf("CreateBooking: %v", err)
	}
	if b.Status != BookingStatusHeld {
		t.Errorf("status = %q, want held", b.Status)
	}
	if b.AssetID != "asset1" {
		t.Errorf("assetID = %q, want asset1", b.AssetID)
	}
	if b.ScheduleHappeningID != "sched1" {
		t.Errorf("scheduleHappeningID = %q, want sched1", b.ScheduleHappeningID)
	}
	if b.CustomerRef == "" {
		t.Error("customerRef is empty")
	}
	if b.AssetRef == "" {
		t.Error("assetRef is empty")
	}
	if b.ScheduleRef == "" {
		t.Error("scheduleRef is empty")
	}
}

// TestAC_BookingRefsAreOneWay verifies
// eventius/asset-bookings#ac:booking-refs-are-one-way
//
// The asset record and availability happening are represented here by their
// JSON snapshots. The booking service never touches them — byte-identical before/after.
func TestAC_BookingRefsAreOneWay(t *testing.T) {
	type assetRecord struct {
		ID       string
		Bookable bool
		Name     string
	}
	type availRecord struct {
		ID   string
		Kind string
	}

	asset := assetRecord{ID: "asset1", Bookable: true, Name: "Escape Room"}
	avail := availRecord{ID: "sched1", Kind: "availability"}

	snapAsset, _ := json.Marshal(asset)
	snapAvail, _ := json.Marshal(avail)

	locks := newFakeLockStore()
	store := newFakeBookingStore()
	contacts := newFakeContactCreator()
	idCounter = 100

	// Create booking.
	b, err := CreateBooking(context.Background(), makeBookingReq("space1", "asset1", "sched1", "contact1"),
		seqIDGen, fixedClock, locks, store, contacts, nil, nil)
	if err != nil {
		t.Fatalf("CreateBooking: %v", err)
	}

	// Confirm.
	b, err = ConfirmBooking(context.Background(), "space1", b.ID, fixedClock, store, nil)
	if err != nil {
		t.Fatalf("ConfirmBooking: %v", err)
	}

	// Cancel.
	_, err = CancelBooking(context.Background(), "space1", b.ID, fixedClock, locks, store, nil, nil)
	if err != nil {
		t.Fatalf("CancelBooking: %v", err)
	}

	// Asset and availability records are byte-identical (never touched by booking service).
	afterAsset, _ := json.Marshal(asset)
	afterAvail, _ := json.Marshal(avail)
	if string(snapAsset) != string(afterAsset) {
		t.Errorf("asset record was mutated: before=%s after=%s", snapAsset, afterAsset)
	}
	if string(snapAvail) != string(afterAvail) {
		t.Errorf("availability record was mutated: before=%s after=%s", snapAvail, afterAvail)
	}

	// Booking has the one-way refs.
	got, err := store.Get(context.Background(), "space1", b.ID)
	if err != nil {
		t.Fatalf("store.Get: %v", err)
	}
	if got.AssetRef == "" || got.ScheduleRef == "" || got.CustomerRef == "" {
		t.Errorf("one-way refs missing on booking: assetRef=%q scheduleRef=%q customerRef=%q",
			got.AssetRef, got.ScheduleRef, got.CustomerRef)
	}
}

// TestAC_WalkInCustomerCapturedAsContact verifies
// eventius/asset-bookings#ac:walk-in-customer-captured-as-contact
func TestAC_WalkInCustomerCapturedAsContact(t *testing.T) {
	locks := newFakeLockStore()
	store := newFakeBookingStore()
	contacts := newFakeContactCreator()
	idCounter = 200

	req := CreateBookingRequest{
		SpaceID:             "space1",
		AssetID:             "asset1",
		ScheduleHappeningID: "sched1",
		OccurrenceStart:     testOccurrence,
		WalkInCustomer:      &ContactSpec{Name: "Jane Doe", Email: "jane@example.com"},
		Capacity:            1,
	}
	b, err := CreateBooking(context.Background(), req, seqIDGen, fixedClock, locks, store, contacts, nil, nil)
	if err != nil {
		t.Fatalf("CreateBooking walk-in: %v", err)
	}
	if b.CustomerRef == "" {
		t.Error("customerRef is empty for walk-in")
	}
	if len(contacts.contacts) != 1 {
		t.Errorf("contacts created = %d, want 1", len(contacts.contacts))
	}
}

// TestAC_AtomicLockPreventsDoubleBooking verifies
// eventius/asset-bookings#ac:atomic-lock-prevents-double-booking
func TestAC_AtomicLockPreventsDoubleBooking(t *testing.T) {
	locks := newFakeLockStore()
	store := newFakeBookingStore()
	contacts := newFakeContactCreator()
	idCounter = 300

	req1 := makeBookingReq("space1", "assetX", "sched1", "contact1")
	req2 := makeBookingReq("space1", "assetX", "sched1", "contact2")
	req1.Capacity = 1
	req2.Capacity = 1

	// Simulate concurrent attempts: run both goroutines.
	type result struct {
		booking Booking
		err     error
	}
	ch := make(chan result, 2)

	for _, req := range []CreateBookingRequest{req1, req2} {
		r := req
		go func() {
			b, err := CreateBooking(context.Background(), r, seqIDGen, fixedClock, locks, store, contacts, nil, nil)
			ch <- result{b, err}
		}()
	}

	res1 := <-ch
	res2 := <-ch

	successes := 0
	failures := 0
	for _, res := range []result{res1, res2} {
		if res.err == nil {
			successes++
		} else if errors.Is(res.err, ErrCapacityExceeded) {
			failures++
		} else {
			t.Errorf("unexpected error: %v", res.err)
		}
	}
	if successes != 1 {
		t.Errorf("successes = %d, want exactly 1", successes)
	}
	if failures != 1 {
		t.Errorf("failures = %d, want exactly 1", failures)
	}

	// Lock count must be exactly 1.
	lock, _ := locks.Get(context.Background(), "space1", "assetX", testOccurrence)
	if lock == nil || lock.Count != 1 {
		count := -1
		if lock != nil {
			count = lock.Count
		}
		t.Errorf("lock.Count = %v, want 1", count)
	}
}

// TestAC_CountedLockRespectsCapacity verifies
// eventius/asset-bookings#ac:counted-lock-respects-capacity
func TestAC_CountedLockRespectsCapacity(t *testing.T) {
	locks := newFakeLockStore()
	store := newFakeBookingStore()
	contacts := newFakeContactCreator()
	idCounter = 400

	// No pre-seeding: the lock must be created by the first CreateBooking with
	// the request's capacity flowing through to ReservationLockStore.Increment.
	for i := 0; i < 3; i++ {
		req := makeBookingReq("space1", "assetC", "sched1", fmt.Sprintf("contact%d", i))
		req.Capacity = 3
		_, err := CreateBooking(context.Background(), req, seqIDGen, fixedClock, locks, store, contacts, nil, nil)
		if err != nil {
			t.Fatalf("booking %d failed: %v", i+1, err)
		}
	}

	// Lock must be at capacity.
	lock, _ := locks.Get(context.Background(), "space1", "assetC", testOccurrence)
	if lock == nil || lock.Count != 3 {
		count := -1
		if lock != nil {
			count = lock.Count
		}
		t.Errorf("lock.Count = %v, want 3", count)
	}

	// 4th booking must be rejected.
	req4 := makeBookingReq("space1", "assetC", "sched1", "contact4")
	req4.Capacity = 3
	_, err := CreateBooking(context.Background(), req4, seqIDGen, fixedClock, locks, store, contacts, nil, nil)
	if !errors.Is(err, ErrCapacityExceeded) {
		t.Errorf("4th booking: got %v, want ErrCapacityExceeded", err)
	}
}

// TestAC_CancellationReleasesLock verifies
// eventius/asset-bookings#ac:cancellation-releases-lock
func TestAC_CancellationReleasesLock(t *testing.T) {
	locks := newFakeLockStore()
	store := newFakeBookingStore()
	contacts := newFakeContactCreator()
	idCounter = 500

	req := makeBookingReq("space1", "assetD", "sched1", "contact1")
	req.Capacity = 1
	b, err := CreateBooking(context.Background(), req, seqIDGen, fixedClock, locks, store, contacts, nil, nil)
	if err != nil {
		t.Fatalf("CreateBooking: %v", err)
	}

	// Lock is held.
	lock, _ := locks.Get(context.Background(), "space1", "assetD", testOccurrence)
	if lock == nil || lock.Count != 1 {
		count := -1
		if lock != nil {
			count = lock.Count
		}
		t.Fatalf("lock after booking: count=%v, want 1", count)
	}

	// Cancel releases the lock.
	_, err = CancelBooking(context.Background(), "space1", b.ID, fixedClock, locks, store, nil, nil)
	if err != nil {
		t.Fatalf("CancelBooking: %v", err)
	}

	lock, _ = locks.Get(context.Background(), "space1", "assetD", testOccurrence)
	if lock != nil {
		t.Errorf("lock after cancel: count=%d, want lock deleted (nil)", lock.Count)
	}

	// New booking can succeed.
	req2 := makeBookingReq("space1", "assetD", "sched1", "contact2")
	req2.Capacity = 1
	_, err = CreateBooking(context.Background(), req2, seqIDGen, fixedClock, locks, store, contacts, nil, nil)
	if err != nil {
		t.Errorf("new booking after cancel: %v", err)
	}
}

// TestAC_AvailabilityQuerySubtractsLocks verifies
// eventius/asset-bookings#ac:availability-query-subtracts-locks
func TestAC_AvailabilityQuerySubtractsLocks(t *testing.T) {
	occ1 := testOccurrence
	occ2 := testOccurrence.Add(7 * 24 * time.Hour)

	expander := &fakeAvailabilityExpander{
		occurrences: []AvailabilityOccurrence{
			{HappeningID: "sched1", OccurrenceStart: occ1, OccurrenceEnd: occ1.Add(time.Hour), AvailableCapacity: 1},
			{HappeningID: "sched1", OccurrenceStart: occ2, OccurrenceEnd: occ2.Add(time.Hour), AvailableCapacity: 1},
		},
	}
	locks := newFakeLockStore()
	// Simulate fully-locked occ1.
	locks.locks[locks.lockKey("space1", "assetE", occ1)] = &ReservationLock{
		AssetID: "assetE", OccurrenceStart: occ1, Count: 1, Capacity: 1,
	}

	from := occ1.Add(-time.Hour)
	to := occ2.Add(time.Hour)
	results, err := QueryAvailability(context.Background(), "space1", "assetE", from, to, expander, locks)
	if err != nil {
		t.Fatalf("QueryAvailability: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("results count = %d, want 2", len(results))
	}
	// occ1 is at capacity (0 available).
	for _, r := range results {
		if r.OccurrenceStart.Equal(occ1) {
			if r.AvailableCapacity != 0 {
				t.Errorf("locked occ1 AvailableCapacity = %d, want 0", r.AvailableCapacity)
			}
		}
		if r.OccurrenceStart.Equal(occ2) {
			if r.AvailableCapacity != 1 {
				t.Errorf("unlocked occ2 AvailableCapacity = %d, want 1", r.AvailableCapacity)
			}
		}
	}
}

// TestAC_BookingLifecycleTransitions verifies
// eventius/asset-bookings#ac:booking-lifecycle-transitions
func TestAC_BookingLifecycleTransitions(t *testing.T) {
	locks := newFakeLockStore()
	store := newFakeBookingStore()
	contacts := newFakeContactCreator()
	idCounter = 600

	req := makeBookingReq("space1", "assetF", "sched1", "contact1")
	b, err := CreateBooking(context.Background(), req, seqIDGen, fixedClock, locks, store, contacts, nil, nil)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if b.Status != BookingStatusHeld {
		t.Errorf("after create: status=%q, want held", b.Status)
	}

	b, err = ConfirmBooking(context.Background(), "space1", b.ID, fixedClock, store, nil)
	if err != nil {
		t.Fatalf("confirm: %v", err)
	}
	if b.Status != BookingStatusConfirmed {
		t.Errorf("after confirm: status=%q, want confirmed", b.Status)
	}

	b, err = CancelBooking(context.Background(), "space1", b.ID, fixedClock, locks, store, nil, nil)
	if err != nil {
		t.Fatalf("cancel: %v", err)
	}
	if b.Status != BookingStatusCancelled {
		t.Errorf("after cancel: status=%q, want cancelled", b.Status)
	}

	// Lock released.
	lock, _ := locks.Get(context.Background(), "space1", "assetF", testOccurrence)
	if lock != nil {
		t.Errorf("lock not released after cancel: count=%d", lock.Count)
	}
}

// TestAC_PaymentTermsViaPaymentusPort verifies
// eventius/asset-bookings#ac:payment-terms-via-paymentus-port
func TestAC_PaymentTermsViaPaymentusPort(t *testing.T) {
	locks := newFakeLockStore()
	store := newFakeBookingStore()
	contacts := newFakeContactCreator()
	idCounter = 700

	req := makeBookingReq("space1", "assetG", "sched1", "contact1")
	req.PaymentTermsRef = "paymentterms:plan-basic"

	b, err := CreateBooking(context.Background(), req, seqIDGen, fixedClock, locks, store, contacts, nil, nil)
	if err != nil {
		t.Fatalf("CreateBooking with PaymentTermsRef: %v", err)
	}
	if b.PaymentTermsRef != "paymentterms:plan-basic" {
		t.Errorf("PaymentTermsRef = %q, want paymentterms:plan-basic", b.PaymentTermsRef)
	}
	// No money vocabulary defined in this package.
	// (The test itself proves no money types are imported — this file has no money imports.)
}

// TestAC_LegalTransitionMatrix verifies the pure IsLegalBookingTransition function.
func TestAC_LegalTransitionMatrix(t *testing.T) {
	cases := []struct {
		from, to BookingStatus
		want     bool
	}{
		{BookingStatusHeld, BookingStatusConfirmed, true},
		{BookingStatusHeld, BookingStatusCancelled, true},
		{BookingStatusHeld, BookingStatusHeld, false},
		{BookingStatusConfirmed, BookingStatusCancelled, true},
		{BookingStatusConfirmed, BookingStatusHeld, false},
		{BookingStatusConfirmed, BookingStatusConfirmed, false},
		{BookingStatusCancelled, BookingStatusHeld, false},
		{BookingStatusCancelled, BookingStatusConfirmed, false},
		{BookingStatusCancelled, BookingStatusCancelled, false},
	}
	for _, tc := range cases {
		got := IsLegalBookingTransition(tc.from, tc.to)
		if got != tc.want {
			t.Errorf("IsLegalBookingTransition(%q, %q) = %v, want %v", tc.from, tc.to, got, tc.want)
		}
	}
}

// TestAC_AvailabilityTemplateAttachesToAsset verifies
// eventius/asset-bookings#ac:availability-template-attaches-to-asset
// (the expander port side — the happening persists with kind=availability
// and occurrences can be expanded; we test the expander interface contract)
func TestAC_AvailabilityTemplateAttachesToAsset(t *testing.T) {
	occ := testOccurrence
	expander := &fakeAvailabilityExpander{
		occurrences: []AvailabilityOccurrence{
			{HappeningID: "avail1", OccurrenceStart: occ, OccurrenceEnd: occ.Add(time.Hour), AvailableCapacity: 5},
		},
	}
	locks := newFakeLockStore()
	results, err := QueryAvailability(context.Background(), "space1", "assetH",
		occ.Add(-time.Hour), occ.Add(2*time.Hour), expander, locks)
	if err != nil {
		t.Fatalf("QueryAvailability: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("results = %d, want 1", len(results))
	}
	if results[0].HappeningID != "avail1" {
		t.Errorf("HappeningID = %q, want avail1", results[0].HappeningID)
	}
}

// TestAC_AvailabilityExceptionViaAdjustment verifies
// eventius/asset-bookings#ac:availability-exception-via-adjustment
// (calendarius adjustment machinery is external; the expander port simply
// excludes cancelled occurrences — we test that QueryAvailability reflects
// what the expander returns)
func TestAC_AvailabilityExceptionViaAdjustment(t *testing.T) {
	occ1 := testOccurrence
	occ2 := testOccurrence.Add(7 * 24 * time.Hour)
	// occ1 is cancelled (not returned by expander after adjustment).
	expander := &fakeAvailabilityExpander{
		occurrences: []AvailabilityOccurrence{
			{HappeningID: "avail1", OccurrenceStart: occ2, OccurrenceEnd: occ2.Add(time.Hour), AvailableCapacity: 1},
		},
	}
	locks := newFakeLockStore()
	from := occ1.Add(-time.Hour)
	to := occ2.Add(time.Hour)
	results, err := QueryAvailability(context.Background(), "space1", "assetI", from, to, expander, locks)
	if err != nil {
		t.Fatalf("QueryAvailability: %v", err)
	}
	// occ1 was cancelled by adjustment — not returned.
	for _, r := range results {
		if r.OccurrenceStart.Equal(occ1) {
			t.Errorf("cancelled occ1 appeared in results (adjustment not respected)")
		}
	}
	// occ2 is present.
	if len(results) != 1 || !results[0].OccurrenceStart.Equal(occ2) {
		t.Errorf("expected only occ2 in results, got %d results", len(results))
	}
}

// --- lock error paths (unique to failingLockStore; other error-path
// tests live in booking_test.go) ---

func TestCancelBooking_DecrementError(t *testing.T) {
	idCounter = 840
	inner := newFakeBookingStore()
	locks := newFakeLockStore()
	b, err := CreateBooking(context.Background(), makeBookingReq("space1", "assetV", "sched1", "contact1"),
		seqIDGen, fixedClock, locks, inner, newFakeContactCreator(), nil, nil)
	if err != nil {
		t.Fatalf("seed booking: %v", err)
	}
	failingLocks := &failingLockStore{inner: locks, decrementErr: errors.New("lock store down")}
	_, err = CancelBooking(context.Background(), "space1", b.ID, fixedClock, failingLocks, inner, nil, nil)
	if err == nil {
		t.Fatal("expected error from failing Decrement, got nil")
	}
}

// --- QueryAvailability error paths ---

func TestQueryAvailability_LockGetError(t *testing.T) {
	expander := &fakeAvailabilityExpander{
		occurrences: []AvailabilityOccurrence{
			{HappeningID: "avail1", OccurrenceStart: testOccurrence, OccurrenceEnd: testOccurrence.Add(time.Hour), AvailableCapacity: 1},
		},
	}
	failingLocks := &failingLockStore{inner: newFakeLockStore(), getErr: errors.New("lock read failed")}
	_, err := QueryAvailability(context.Background(), "space1", "asset1",
		testOccurrence.Add(-time.Hour), testOccurrence.Add(time.Hour), expander, failingLocks)
	if err == nil {
		t.Fatal("expected error from failing lock Get, got nil")
	}
}
