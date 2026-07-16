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
}

// CreateBooking atomically checks and increments the reservation lock, creates
// the booking record, and (for walk-in customers) creates the contact.
// The booking is returned with status=held.
func CreateBooking(
	ctx context.Context,
	req CreateBookingRequest,
	newID IDGen,
	now Clock,
	locks ReservationLockStore,
	bookings BookingStore,
	contacts ContactCreator,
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

	b := Booking{
		ID:                  bookingID,
		SpaceID:             req.SpaceID,
		Status:              BookingStatusHeld,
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
	return b, nil
}

// ConfirmBooking transitions a booking from held to confirmed.
func ConfirmBooking(ctx context.Context, spaceID, bookingID string, now Clock, bookings BookingStore) (Booking, error) {
	return transitionBooking(ctx, spaceID, bookingID, BookingStatusConfirmed, now, nil, bookings)
}

// CancelBooking transitions a booking from held|confirmed to cancelled and
// atomically decrements the reservation lock.
func CancelBooking(ctx context.Context, spaceID, bookingID string, now Clock, locks ReservationLockStore, bookings BookingStore) (Booking, error) {
	return transitionBooking(ctx, spaceID, bookingID, BookingStatusCancelled, now, locks, bookings)
}

func transitionBooking(
	ctx context.Context,
	spaceID, bookingID string,
	to BookingStatus,
	now Clock,
	locks ReservationLockStore, // nil when not cancelling
	bookings BookingStore,
) (Booking, error) {
	b, err := bookings.Get(ctx, spaceID, bookingID)
	if err != nil {
		return Booking{}, err
	}
	if !IsLegalBookingTransition(b.Status, to) {
		return Booking{}, fmt.Errorf("%w: %s → %s", ErrIllegalTransition, b.Status, to)
	}
	b.Status = to
	b.UpdatedAt = now().UTC()
	if err = bookings.Update(ctx, b); err != nil {
		return Booking{}, fmt.Errorf("update booking: %w", err)
	}
	// Atomically release the reservation lock on cancellation.
	if to == BookingStatusCancelled && locks != nil {
		if err = locks.Decrement(ctx, spaceID, b.AssetID, b.OccurrenceStart, bookingID); err != nil {
			return Booking{}, fmt.Errorf("decrement lock on cancel: %w", err)
		}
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
