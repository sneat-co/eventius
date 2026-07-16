package eventius

import (
	"context"
	"fmt"
	"time"
)

// CreateBookingRequest carries the parameters for CreateBooking.
type CreateBookingRequest struct {
	SpaceID             string
	AssetID             string
	ScheduleHappeningID string
	OccurrenceStart     time.Time
	// Exactly one of CustomerContactID or WalkInCustomer must be set.
	CustomerContactID string
	WalkInCustomer    *ContactSpec
	PaymentTermsRef   string // optional
	Capacity          int    // asset capacity; defaults to 1 if 0
	// HappeningConfirmationMode optionally overrides the confirmation mode at
	// the availability-happening level (empty = unset).
	HappeningConfirmationMode ConfirmationMode
	// AssetConfirmationMode is the asset-level default confirmation mode
	// (empty = unset; both empty resolves to auto).
	AssetConfirmationMode ConfirmationMode
}

// CreateBooking atomically checks and increments the reservation lock, creates
// the booking record, and (for walk-in customers) creates the contact.
//
// The booking's initial status depends on the resolved confirmation mode
// (ResolveConfirmationMode over the request's happening override and asset
// default): auto → confirmed immediately; manual → held, and a
// booking-awaiting-confirmation attention item is raised for the vendor.
// attention may be nil, in which case no attention item is raised.
func CreateBooking(
	ctx context.Context,
	req CreateBookingRequest,
	newID IDGen,
	now Clock,
	locks ReservationLockStore,
	bookings BookingStore,
	contacts ContactCreator,
	attention AttentionStore,
	notifier BookingNotifier,
) (Booking, error) {
	capacity := req.Capacity
	if capacity <= 0 {
		capacity = 1
	}

	// Resolve customer contact.
	customerContactID := req.CustomerContactID
	if customerContactID == "" && req.WalkInCustomer != nil {
		var err error
		customerContactID, err = contacts.CreateContact(ctx, req.SpaceID, *req.WalkInCustomer)
		if err != nil {
			return Booking{}, fmt.Errorf("create walk-in contact: %w", err)
		}
	}
	if customerContactID == "" {
		return Booking{}, fmt.Errorf("customerContactID or WalkInCustomer is required")
	}

	bookingID := newID()
	ts := now().UTC()

	// Atomic: check capacity and increment lock. The resolved capacity seeds a
	// newly-created lock; an existing lock keeps its capacity.
	if err := locks.Increment(ctx, req.SpaceID, req.AssetID, req.OccurrenceStart, bookingID, capacity); err != nil {
		return Booking{}, err // ErrCapacityExceeded propagates unchanged
	}

	// Resolve the vendor's confirmation mode; auto-confirmed bookings skip the
	// held state entirely (lock behavior is unchanged — written above, before
	// the booking record is persisted).
	mode := ResolveConfirmationMode(req.HappeningConfirmationMode, req.AssetConfirmationMode)
	status := BookingStatusHeld
	if mode == ConfirmationAuto {
		status = BookingStatusConfirmed
	}

	b := Booking{
		ID:                  bookingID,
		SpaceID:             req.SpaceID,
		Status:              status,
		AssetRef:            fmt.Sprintf("asset:%s", req.AssetID),
		ScheduleRef:         fmt.Sprintf("schedule:%s", req.ScheduleHappeningID),
		CustomerRef:         fmt.Sprintf("customer:%s", customerContactID),
		AssetID:             req.AssetID,
		ScheduleHappeningID: req.ScheduleHappeningID,
		OccurrenceStart:     req.OccurrenceStart,
		PaymentTermsRef:     req.PaymentTermsRef,
		CreatedAt:           ts,
		UpdatedAt:           ts,
	}

	if err := bookings.Create(ctx, b); err != nil {
		// Best-effort rollback of lock increment.
		_ = locks.Decrement(ctx, req.SpaceID, req.AssetID, req.OccurrenceStart, bookingID)
		return Booking{}, fmt.Errorf("persist booking: %w", err)
	}

	// Manual mode: raise a vendor attention item so the booking shows up in the
	// host's attention feed. EventID carries the booking ID for booking-scoped
	// attention items. nil attention = skip (host has not wired a store).
	if status == BookingStatusHeld && attention != nil {
		item := AttentionItem{
			ID:      newID(),
			SpaceID: req.SpaceID,
			EventID: bookingID,
			Kind:    AttentionBookingAwaitingConfirmation,
			Detail:  "booking awaiting confirmation",
			At:      ts,
		}
		if err := attention.CreateAttention(ctx, item); err != nil {
			return Booking{}, fmt.Errorf("create awaiting-confirmation attention item: %w", err)
		}
	}

	// REQ:vendor-booking-notification — notify the vendor in BOTH confirmation
	// modes. In manual mode the attention item above also carries the duty; in
	// auto mode this is the only signal. Emission is best-effort: a failed
	// notification never fails the booking.
	_ = emitBookingNotification(ctx, notifier, BookingNotification{
		SpaceID:         b.SpaceID,
		BookingID:       b.ID,
		AssetID:         b.AssetID,
		OccurrenceStart: b.OccurrenceStart,
		CustomerRef:     b.CustomerRef,
		Status:          b.Status,
		Event:           BookingNotificationCreated,
		At:              ts,
	})

	return b, nil
}

// ConfirmBooking transitions a booking from held to confirmed. When the
// booking was held awaiting vendor confirmation, the open
// booking-awaiting-confirmation attention item is resolved (attention may be
// nil, in which case resolution is skipped).
func ConfirmBooking(ctx context.Context, spaceID, bookingID string, now Clock, bookings BookingStore, attention AttentionStore) (Booking, error) {
	// Confirmation is not a cancellation, so no vendor cancel-notification fires.
	return transitionBooking(ctx, spaceID, bookingID, BookingStatusConfirmed, now, nil, bookings, attention, nil)
}

// CancelBooking transitions a booking from held|confirmed to cancelled and
// atomically decrements the reservation lock. When cancelling a held booking
// (vendor decline / timeout auto-cancel use this same transition), the open
// booking-awaiting-confirmation attention item is resolved (attention may be
// nil, in which case resolution is skipped).
func CancelBooking(ctx context.Context, spaceID, bookingID string, now Clock, locks ReservationLockStore, bookings BookingStore, attention AttentionStore, notifier BookingNotifier) (Booking, error) {
	return transitionBooking(ctx, spaceID, bookingID, BookingStatusCancelled, now, locks, bookings, attention, notifier)
}

func transitionBooking(
	ctx context.Context,
	spaceID, bookingID string,
	to BookingStatus,
	now Clock,
	locks ReservationLockStore, // nil when not cancelling
	bookings BookingStore,
	attention AttentionStore, // nil = skip attention resolution
	notifier BookingNotifier, // nil = skip vendor notification
) (Booking, error) {
	b, err := bookings.Get(ctx, spaceID, bookingID)
	if err != nil {
		return Booking{}, err
	}
	if !IsLegalBookingTransition(b.Status, to) {
		return Booking{}, fmt.Errorf("%w: %s → %s", ErrIllegalTransition, b.Status, to)
	}
	wasHeld := b.Status == BookingStatusHeld
	b.Status = to
	ts := now().UTC()
	b.UpdatedAt = ts
	if err = bookings.Update(ctx, b); err != nil {
		return Booking{}, fmt.Errorf("update booking: %w", err)
	}
	// Atomically release the reservation lock on cancellation.
	if to == BookingStatusCancelled && locks != nil {
		if err = locks.Decrement(ctx, spaceID, b.AssetID, b.OccurrenceStart, bookingID); err != nil {
			return Booking{}, fmt.Errorf("decrement lock on cancel: %w", err)
		}
	}
	// Transitioning a held booking closes its awaiting-confirmation attention
	// item (EventID carries the booking ID for booking-scoped items).
	if wasHeld && attention != nil {
		if err = attention.ResolveAttention(ctx, spaceID, bookingID, AttentionBookingAwaitingConfirmation, ts); err != nil {
			return Booking{}, fmt.Errorf("resolve awaiting-confirmation attention item: %w", err)
		}
	}

	// REQ:vendor-booking-notification — booking cancellations SHOULD notify the
	// vendor likewise. Best-effort: a failed notification never fails the cancel.
	if to == BookingStatusCancelled {
		_ = emitBookingNotification(ctx, notifier, BookingNotification{
			SpaceID:         b.SpaceID,
			BookingID:       b.ID,
			AssetID:         b.AssetID,
			OccurrenceStart: b.OccurrenceStart,
			CustomerRef:     b.CustomerRef,
			Status:          b.Status,
			Event:           BookingNotificationCancelled,
			At:              ts,
		})
	}

	return b, nil
}

// QueryAvailability returns available occurrences for assetID in [from, to),
// subtracting fully-locked occurrences.
func QueryAvailability(
	ctx context.Context,
	spaceID, assetID string,
	from, to time.Time,
	expander AvailabilityExpander,
	locks ReservationLockStore,
) ([]AvailabilityOccurrence, error) {
	occurrences, err := expander.ExpandAvailability(ctx, spaceID, assetID, from, to)
	if err != nil {
		return nil, fmt.Errorf("expand availability: %w", err)
	}
	var available []AvailabilityOccurrence
	for _, occ := range occurrences {
		lock, err := locks.Get(ctx, spaceID, assetID, occ.OccurrenceStart)
		if err != nil {
			return nil, fmt.Errorf("get lock for occurrence %v: %w", occ.OccurrenceStart, err)
		}
		avail := occ
		if lock != nil {
			avail.AvailableCapacity = lock.Capacity - lock.Count
		}
		// Include even if AvailableCapacity == 0 so callers can show "0 remaining".
		available = append(available, avail)
	}
	return available, nil
}
