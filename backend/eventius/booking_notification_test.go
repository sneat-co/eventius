package eventius

import (
	"context"
	"errors"
	"testing"
)

// recordingBookingNotifier captures every NotifyBooking call for assertions.
type recordingBookingNotifier struct {
	calls []BookingNotification
	err   error // if non-nil, NotifyBooking returns it (to test best-effort)
}

func (n *recordingBookingNotifier) NotifyBooking(_ context.Context, b BookingNotification) error {
	n.calls = append(n.calls, b)
	return n.err
}

// TestAC_VendorNotifiedOnBooking verifies
// eventius/asset-bookings#ac:vendor-notified-on-booking (REQ:vendor-booking-notification):
// exactly one booking-created notification for the business space is emitted in
// BOTH confirmation modes, carrying asset/occurrence/customer refs.
func TestAC_VendorNotifiedOnBooking(t *testing.T) {
	for _, tc := range []struct {
		name string
		mode ConfirmationMode
	}{
		{"manual mode", ConfirmationManual},
		{"auto mode", ConfirmationAuto},
	} {
		t.Run(tc.name, func(t *testing.T) {
			locks := newFakeLockStore()
			store := newFakeBookingStore()
			contacts := newFakeContactCreator()
			attention := &fakeAttentionStore{}
			notifier := &recordingBookingNotifier{}

			req := makeBookingReq("spaceV", "assetV", "schedV", "contactV")
			req.AssetConfirmationMode = tc.mode

			b, err := CreateBooking(context.Background(), req,
				seqIDGen, fixedClock, locks, store, contacts, attention, notifier)
			if err != nil {
				t.Fatalf("CreateBooking: %v", err)
			}

			if len(notifier.calls) != 1 {
				t.Fatalf("expected exactly 1 notification, got %d", len(notifier.calls))
			}
			got := notifier.calls[0]
			if got.Event != BookingNotificationCreated {
				t.Errorf("Event = %q, want %q", got.Event, BookingNotificationCreated)
			}
			if got.SpaceID != "spaceV" {
				t.Errorf("SpaceID = %q, want spaceV", got.SpaceID)
			}
			if got.BookingID != b.ID {
				t.Errorf("BookingID = %q, want %q", got.BookingID, b.ID)
			}
			if got.AssetID != "assetV" {
				t.Errorf("AssetID = %q, want assetV", got.AssetID)
			}
			if got.CustomerRef != b.CustomerRef {
				t.Errorf("CustomerRef = %q, want %q", got.CustomerRef, b.CustomerRef)
			}
			if got.Status != b.Status {
				t.Errorf("Status = %q, want %q", got.Status, b.Status)
			}
		})
	}
}

// TestVendorNotification_FailureDoesNotFailBooking verifies that a failing
// notification port does not fail the booking creation (best-effort).
func TestVendorNotification_FailureDoesNotFailBooking(t *testing.T) {
	locks := newFakeLockStore()
	store := newFakeBookingStore()
	contacts := newFakeContactCreator()
	notifier := &recordingBookingNotifier{err: errors.New("delivery boom")}

	req := makeBookingReq("spaceV", "assetV", "schedV", "contactV")
	req.AssetConfirmationMode = ConfirmationAuto

	b, err := CreateBooking(context.Background(), req,
		seqIDGen, fixedClock, locks, store, contacts, nil, notifier)
	if err != nil {
		t.Fatalf("CreateBooking must not fail on notifier error, got: %v", err)
	}
	if b.ID == "" {
		t.Fatal("expected a persisted booking despite notifier failure")
	}
	if len(notifier.calls) != 1 {
		t.Fatalf("expected the notifier to be called once, got %d", len(notifier.calls))
	}
}

// TestVendorNotification_NilNotifierSkips verifies a nil notifier is a no-op.
func TestVendorNotification_NilNotifierSkips(t *testing.T) {
	locks := newFakeLockStore()
	store := newFakeBookingStore()
	contacts := newFakeContactCreator()

	req := makeBookingReq("spaceV", "assetV", "schedV", "contactV")
	req.AssetConfirmationMode = ConfirmationAuto

	if _, err := CreateBooking(context.Background(), req,
		seqIDGen, fixedClock, locks, store, contacts, nil, nil); err != nil {
		t.Fatalf("CreateBooking with nil notifier: %v", err)
	}
}

// TestVendorNotification_CancelNotifies verifies booking cancellation emits a
// booking-cancelled vendor notification (best-effort).
func TestVendorNotification_CancelNotifies(t *testing.T) {
	locks := newFakeLockStore()
	store := newFakeBookingStore()
	contacts := newFakeContactCreator()
	notifier := &recordingBookingNotifier{}

	req := makeBookingReq("spaceV", "assetV", "schedV", "contactV")
	req.AssetConfirmationMode = ConfirmationAuto
	b, err := CreateBooking(context.Background(), req,
		seqIDGen, fixedClock, locks, store, contacts, nil, nil)
	if err != nil {
		t.Fatalf("CreateBooking: %v", err)
	}

	if _, err = CancelBooking(context.Background(), "spaceV", b.ID,
		fixedClock, locks, store, nil, notifier); err != nil {
		t.Fatalf("CancelBooking: %v", err)
	}

	if len(notifier.calls) != 1 {
		t.Fatalf("expected exactly 1 cancel notification, got %d", len(notifier.calls))
	}
	if got := notifier.calls[0]; got.Event != BookingNotificationCancelled {
		t.Errorf("Event = %q, want %q", got.Event, BookingNotificationCancelled)
	}
}
