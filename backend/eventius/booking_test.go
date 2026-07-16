package eventius

import (
	"context"
	"errors"
	"testing"
	"time"
)

// --- error-injecting fakes for service error paths ---

// failingBookingStore lets tests inject errors per operation.
type failingBookingStore struct {
	createErr error
	getErr    error
	updateErr error
	// getBooking is returned by Get when getErr is nil.
	getBooking Booking
}

func (s *failingBookingStore) Create(_ context.Context, _ Booking) error { return s.createErr }
func (s *failingBookingStore) Get(_ context.Context, _, _ string) (Booking, error) {
	if s.getErr != nil {
		return Booking{}, s.getErr
	}
	return s.getBooking, nil
}
func (s *failingBookingStore) Update(_ context.Context, _ Booking) error { return s.updateErr }
func (s *failingBookingStore) ListByAsset(_ context.Context, _, _ string) ([]Booking, error) {
	return nil, nil
}

// failingContactCreator always fails.
type failingContactCreator struct{ err error }

func (c failingContactCreator) CreateContact(_ context.Context, _ string, _ ContactSpec) (string, error) {
	return "", c.err
}

// failingExpander always fails.
type failingExpander struct{ err error }

func (e failingExpander) ExpandAvailability(_ context.Context, _, _ string, _, _ time.Time) ([]AvailabilityOccurrence, error) {
	return nil, e.err
}

func TestReservationLock_Validate(t *testing.T) {
	valid := ReservationLock{
		AssetID:         "asset1",
		OccurrenceStart: testOccurrence,
		Count:           1,
		Capacity:        2,
	}
	if err := valid.Validate(); err != nil {
		t.Errorf("valid lock rejected: %v", err)
	}

	cases := []struct {
		name   string
		modify func(l *ReservationLock)
	}{
		{"missing assetID", func(l *ReservationLock) { l.AssetID = "" }},
		{"zero occurrenceStart", func(l *ReservationLock) { l.OccurrenceStart = time.Time{} }},
		{"zero capacity", func(l *ReservationLock) { l.Capacity = 0 }},
		{"negative count", func(l *ReservationLock) { l.Count = -1 }},
		{"count above capacity", func(l *ReservationLock) { l.Count = 3 }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			l := valid
			tc.modify(&l)
			if err := l.Validate(); err == nil {
				t.Errorf("%s: expected error, got nil", tc.name)
			}
		})
	}
}

func TestIsLegalBookingTransition_UnknownStatus(t *testing.T) {
	if IsLegalBookingTransition("weird", BookingStatusConfirmed) {
		t.Error("transition from unknown status must be illegal")
	}
	if IsLegalBookingTransition("", BookingStatusHeld) {
		t.Error("transition from empty status must be illegal")
	}
}

func TestCreateBooking_MissingCustomer(t *testing.T) {
	locks := newFakeLockStore()
	store := newFakeBookingStore()
	contacts := newFakeContactCreator()

	req := makeBookingReq("space1", "assetErr1", "sched1", "")
	req.WalkInCustomer = nil
	if _, err := CreateBooking(context.Background(), req, seqIDGen, fixedClock, locks, store, contacts, nil, nil); err == nil {
		t.Fatal("expected error for missing customer, got nil")
	}
	// No lock must have been taken.
	if lock, _ := locks.Get(context.Background(), "space1", "assetErr1", testOccurrence); lock != nil {
		t.Errorf("lock taken despite failed booking: count=%d", lock.Count)
	}
}

func TestCreateBooking_WalkInContactError(t *testing.T) {
	locks := newFakeLockStore()
	store := newFakeBookingStore()
	boom := errors.New("contactus down")

	req := makeBookingReq("space1", "assetErr2", "sched1", "")
	req.WalkInCustomer = &ContactSpec{Name: "Jane"}
	_, err := CreateBooking(context.Background(), req, seqIDGen, fixedClock, locks, store, failingContactCreator{err: boom}, nil, nil)
	if !errors.Is(err, boom) {
		t.Fatalf("expected wrapped contact error, got %v", err)
	}
	// No lock must have been taken.
	if lock, _ := locks.Get(context.Background(), "space1", "assetErr2", testOccurrence); lock != nil {
		t.Errorf("lock taken despite failed contact creation: count=%d", lock.Count)
	}
}

func TestCreateBooking_PersistFailureRollsBackLock(t *testing.T) {
	locks := newFakeLockStore()
	contacts := newFakeContactCreator()
	boom := errors.New("store down")
	store := &failingBookingStore{createErr: boom}

	req := makeBookingReq("space1", "assetErr3", "sched1", "contact1")
	_, err := CreateBooking(context.Background(), req, seqIDGen, fixedClock, locks, store, contacts, nil, nil)
	if !errors.Is(err, boom) {
		t.Fatalf("expected wrapped persist error, got %v", err)
	}
	// The lock increment must have been rolled back (deleted at count 0).
	if lock, _ := locks.Get(context.Background(), "space1", "assetErr3", testOccurrence); lock != nil {
		t.Errorf("lock not rolled back after persist failure: count=%d", lock.Count)
	}
}

func TestTransitionBooking_GetError(t *testing.T) {
	boom := errors.New("read failed")
	store := &failingBookingStore{getErr: boom}
	if _, err := ConfirmBooking(context.Background(), "space1", "b1", fixedClock, store, nil); !errors.Is(err, boom) {
		t.Errorf("expected read error, got %v", err)
	}
}

func TestTransitionBooking_UpdateError(t *testing.T) {
	boom := errors.New("write failed")
	store := &failingBookingStore{
		getBooking: Booking{ID: "b1", SpaceID: "space1", Status: BookingStatusHeld},
		updateErr:  boom,
	}
	if _, err := ConfirmBooking(context.Background(), "space1", "b1", fixedClock, store, nil); !errors.Is(err, boom) {
		t.Errorf("expected update error, got %v", err)
	}
}

func TestQueryAvailability_ExpanderError(t *testing.T) {
	boom := errors.New("expander down")
	locks := newFakeLockStore()
	_, err := QueryAvailability(context.Background(), "space1", "asset1",
		testOccurrence, testOccurrence.Add(time.Hour), failingExpander{err: boom}, locks)
	if !errors.Is(err, boom) {
		t.Errorf("expected expander error, got %v", err)
	}
}
