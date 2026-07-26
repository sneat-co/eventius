package eventius

import (
	"context"
	"testing"
	"time"
)

// fakeAttentionStore records created/resolved attention items in memory.
type fakeAttentionStore struct {
	items []AttentionItem
}

func (s *fakeAttentionStore) CreateAttention(_ context.Context, item AttentionItem) error {
	s.items = append(s.items, item)
	return nil
}

func (s *fakeAttentionStore) ResolveAttention(_ context.Context, spaceID, eventID string, kind AttentionKind, resolvedAt time.Time) error {
	for i := range s.items {
		it := &s.items[i]
		if it.SpaceID == spaceID && it.EventID == eventID && it.Kind == kind && it.ResolvedAt == nil {
			ts := resolvedAt
			it.ResolvedAt = &ts
		}
	}
	return nil
}

func (s *fakeAttentionStore) ListByEvent(_ context.Context, spaceID, eventID string) ([]AttentionItem, error) {
	var out []AttentionItem
	for _, it := range s.items {
		if it.SpaceID == spaceID && it.EventID == eventID {
			out = append(out, it)
		}
	}
	return out, nil
}

func (s *fakeAttentionStore) ListOpenBySpace(_ context.Context, spaceID string) ([]AttentionItem, error) {
	var out []AttentionItem
	for _, it := range s.items {
		if it.SpaceID == spaceID && it.ResolvedAt == nil {
			out = append(out, it)
		}
	}
	return out, nil
}

// open returns the open (unresolved) items of the given kind.
func (s *fakeAttentionStore) open(kind AttentionKind) []AttentionItem {
	var out []AttentionItem
	for _, it := range s.items {
		if it.Kind == kind && it.ResolvedAt == nil {
			out = append(out, it)
		}
	}
	return out
}

// TestResolveConfirmationMode covers the two-rung whole-value ladder.
func TestResolveConfirmationMode(t *testing.T) {
	cases := []struct {
		name              string
		happeningOverride ConfirmationMode
		assetDefault      ConfirmationMode
		want              ConfirmationMode
	}{
		{"override wins over asset default", ConfirmationManual, ConfirmationAuto, ConfirmationManual},
		{"override wins even when auto", ConfirmationAuto, ConfirmationManual, ConfirmationAuto},
		{"asset default used when no override", "", ConfirmationManual, ConfirmationManual},
		{"asset default auto used when no override", "", ConfirmationAuto, ConfirmationAuto},
		{"both empty defaults to auto", "", "", ConfirmationAuto},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ResolveConfirmationMode(tc.happeningOverride, tc.assetDefault)
			if got != tc.want {
				t.Errorf("ResolveConfirmationMode(%q, %q) = %q, want %q",
					tc.happeningOverride, tc.assetDefault, got, tc.want)
			}
		})
	}
}

// TestAC_AutoConfirmationMode verifies
// eventius/asset-bookings#ac:auto-confirmation-mode:
// asset default auto (and no happening override) → the booking is created
// directly confirmed; the lock is still taken; no attention item is raised.
func TestAC_AutoConfirmationMode(t *testing.T) {
	locks := newFakeLockStore()
	store := newFakeBookingStore()
	contacts := newFakeContactCreator()
	attention := &fakeAttentionStore{}
	idCounter.Store(900)

	req := makeBookingReq("space1", "assetAuto", "sched1", "contact1")
	req.AssetConfirmationMode = ConfirmationAuto
	req.HappeningConfirmationMode = ""

	b, err := CreateBooking(context.Background(), req, seqIDGen, fixedClock, locks, store, contacts, attention, nil)
	if err != nil {
		t.Fatalf("CreateBooking: %v", err)
	}
	if b.Status != BookingStatusConfirmed {
		t.Errorf("status = %q, want confirmed (auto mode)", b.Status)
	}

	// Lock behavior unchanged: count = 1.
	lock, _ := locks.Get(context.Background(), "space1", "assetAuto", testOccurrence)
	if lock == nil || lock.Count != 1 {
		count := -1
		if lock != nil {
			count = lock.Count
		}
		t.Errorf("lock.Count = %v, want 1", count)
	}

	// No attention item raised.
	if n := len(attention.items); n != 0 {
		t.Errorf("attention items = %d, want 0 for auto mode", n)
	}

	// Both modes empty also resolves to auto.
	req2 := makeBookingReq("space1", "assetAuto2", "sched1", "contact2")
	req2.AssetConfirmationMode = ""
	req2.HappeningConfirmationMode = ""
	b2, err := CreateBooking(context.Background(), req2, seqIDGen, fixedClock, locks, store, contacts, attention, nil)
	if err != nil {
		t.Fatalf("CreateBooking (both empty): %v", err)
	}
	if b2.Status != BookingStatusConfirmed {
		t.Errorf("both-empty status = %q, want confirmed (defaults to auto)", b2.Status)
	}
	if n := len(attention.items); n != 0 {
		t.Errorf("attention items = %d, want 0 for both-empty (auto) mode", n)
	}
}

// TestAC_ManualConfirmationMode verifies
// eventius/asset-bookings#ac:manual-confirmation-mode:
// happening override manual (even with asset default auto — override wins) →
// booking held, lock held, attention item raised; ConfirmBooking → confirmed
// and the attention item resolved; PendingConfirmationDue flips at the timeout.
func TestAC_ManualConfirmationMode(t *testing.T) {
	locks := newFakeLockStore()
	store := newFakeBookingStore()
	contacts := newFakeContactCreator()
	attention := &fakeAttentionStore{}
	idCounter.Store(950)

	req := makeBookingReq("space1", "assetManual", "sched1", "contact1")
	req.AssetConfirmationMode = ConfirmationAuto       // asset says auto…
	req.HappeningConfirmationMode = ConfirmationManual // …but the happening override wins

	b, err := CreateBooking(context.Background(), req, seqIDGen, fixedClock, locks, store, contacts, attention, nil)
	if err != nil {
		t.Fatalf("CreateBooking: %v", err)
	}
	if b.Status != BookingStatusHeld {
		t.Errorf("status = %q, want held (manual mode)", b.Status)
	}

	// Lock held.
	lock, _ := locks.Get(context.Background(), "space1", "assetManual", testOccurrence)
	if lock == nil || lock.Count != 1 {
		count := -1
		if lock != nil {
			count = lock.Count
		}
		t.Errorf("lock.Count = %v, want 1", count)
	}

	// Attention item raised and open, keyed by the booking ID in EventID.
	open := attention.open(AttentionBookingAwaitingConfirmation)
	if len(open) != 1 {
		t.Fatalf("open awaiting-confirmation items = %d, want 1", len(open))
	}
	if open[0].EventID != b.ID {
		t.Errorf("attention EventID = %q, want booking ID %q", open[0].EventID, b.ID)
	}
	if open[0].Detail != "booking awaiting confirmation" {
		t.Errorf("attention Detail = %q, want %q", open[0].Detail, "booking awaiting confirmation")
	}

	// PendingConfirmationDue: false before the timeout window elapses, true after.
	timeout := 24 * time.Hour
	if PendingConfirmationDue(b, timeout, b.CreatedAt.Add(time.Hour)) {
		t.Error("PendingConfirmationDue = true before timeout elapsed, want false")
	}
	if !PendingConfirmationDue(b, timeout, b.CreatedAt.Add(25*time.Hour)) {
		t.Error("PendingConfirmationDue = false after timeout elapsed, want true")
	}

	// Vendor confirms: booking confirmed, attention item resolved.
	b, err = ConfirmBooking(context.Background(), "space1", b.ID, fixedClock, store, attention)
	if err != nil {
		t.Fatalf("ConfirmBooking: %v", err)
	}
	if b.Status != BookingStatusConfirmed {
		t.Errorf("status after confirm = %q, want confirmed", b.Status)
	}
	if open := attention.open(AttentionBookingAwaitingConfirmation); len(open) != 0 {
		t.Errorf("open awaiting-confirmation items after confirm = %d, want 0 (resolved)", len(open))
	}
	// A confirmed booking is no longer pending regardless of elapsed time.
	if PendingConfirmationDue(b, timeout, b.CreatedAt.Add(48*time.Hour)) {
		t.Error("PendingConfirmationDue = true for confirmed booking, want false")
	}
}

// TestAC_ManualConfirmationCancelResolvesAttention verifies that a vendor
// decline (CancelBooking on a held booking) also resolves the open
// awaiting-confirmation attention item and releases the lock.
func TestAC_ManualConfirmationCancelResolvesAttention(t *testing.T) {
	locks := newFakeLockStore()
	store := newFakeBookingStore()
	contacts := newFakeContactCreator()
	attention := &fakeAttentionStore{}
	idCounter.Store(980)

	req := makeBookingReq("space1", "assetDecline", "sched1", "contact1")
	req.HappeningConfirmationMode = ConfirmationManual

	b, err := CreateBooking(context.Background(), req, seqIDGen, fixedClock, locks, store, contacts, attention, nil)
	if err != nil {
		t.Fatalf("CreateBooking: %v", err)
	}
	if len(attention.open(AttentionBookingAwaitingConfirmation)) != 1 {
		t.Fatal("expected one open awaiting-confirmation item after manual create")
	}

	// Vendor declines (same cancel transition as timeout auto-cancel).
	b, err = CancelBooking(context.Background(), "space1", b.ID, fixedClock, locks, store, attention, nil)
	if err != nil {
		t.Fatalf("CancelBooking: %v", err)
	}
	if b.Status != BookingStatusCancelled {
		t.Errorf("status = %q, want cancelled", b.Status)
	}
	if open := attention.open(AttentionBookingAwaitingConfirmation); len(open) != 0 {
		t.Errorf("open awaiting-confirmation items after decline = %d, want 0 (resolved)", len(open))
	}
	// Lock released.
	if lock, _ := locks.Get(context.Background(), "space1", "assetDecline", testOccurrence); lock != nil {
		t.Errorf("lock not released after decline: count=%d", lock.Count)
	}
}

// TestPendingConfirmationDue_ZeroCreatedAt verifies the guard against
// zero CreatedAt timestamps.
func TestPendingConfirmationDue_ZeroCreatedAt(t *testing.T) {
	b := Booking{Status: BookingStatusHeld} // CreatedAt is zero
	if PendingConfirmationDue(b, time.Hour, time.Now()) {
		t.Error("PendingConfirmationDue = true for zero CreatedAt, want false")
	}
}
