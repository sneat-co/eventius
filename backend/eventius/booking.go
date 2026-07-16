package eventius

import (
	"context"
	"errors"
	"time"
)

// BookingStatus is the lifecycle status of a booking.
type BookingStatus string

const (
	// BookingStatusHeld — booking created, awaiting confirmation.
	BookingStatusHeld BookingStatus = "held"
	// BookingStatusConfirmed — booking confirmed by the host.
	BookingStatusConfirmed BookingStatus = "confirmed"
	// BookingStatusCancelled — booking cancelled; reservation lock released.
	BookingStatusCancelled BookingStatus = "cancelled"
)

// IsLegalBookingTransition reports whether a (from → to) status transition is
// in the legal transition matrix. Implemented as a pure function so it can be
// unit-tested in isolation.
func IsLegalBookingTransition(from, to BookingStatus) bool {
	switch from {
	case BookingStatusHeld:
		return to == BookingStatusConfirmed || to == BookingStatusCancelled
	case BookingStatusConfirmed:
		return to == BookingStatusCancelled
	case BookingStatusCancelled:
		return false // terminal
	}
	return false
}

// ContactSpec carries the walk-in customer name and optional contact detail
// when the customer has no prior Sneat identity.
type ContactSpec struct {
	Name  string
	Email string // optional
	Phone string // optional
}

// ReservationLock is the atomic lock record keyed (assetID, occurrenceStart).
// Path: /spaces/{spaceID}/ext/eventius/reservationLocks/{assetID}:{occurrenceStart}
// Count must never exceed Capacity; when count reaches 0, the lock is deleted.
type ReservationLock struct {
	AssetID         string    `json:"assetID"`
	OccurrenceStart time.Time `json:"occurrenceStart"`
	Count           int       `json:"count"`
	Capacity        int       `json:"capacity"`
	BookingIDs      []string  `json:"bookingIDs"`
}

// Validate returns an error if the lock is inconsistent.
func (l ReservationLock) Validate() error {
	if l.AssetID == "" {
		return errors.New("assetID is required")
	}
	if l.OccurrenceStart.IsZero() {
		return errors.New("occurrenceStart is required")
	}
	if l.Capacity <= 0 {
		return errors.New("capacity must be > 0")
	}
	if l.Count < 0 || l.Count > l.Capacity {
		return errors.New("count must be in [0, capacity]")
	}
	return nil
}

// Booking is the persisted booking aggregate — a single non-repeating
// Calendarius happening of kind "booking". Refs are one-way: the asset
// record and the availability happening are never modified.
type Booking struct {
	ID      string        `json:"id"`
	SpaceID string        `json:"spaceID"`
	Status  BookingStatus `json:"status"`
	// AssetRef is the linkage-role ref to the booked asset (one-way).
	AssetRef string `json:"assetRef"`
	// ScheduleRef is the linkage-role ref to the availability happening (one-way).
	ScheduleRef string `json:"scheduleRef"`
	// CustomerRef is the linkage-role ref to the customer contact.
	CustomerRef         string    `json:"customerRef"`
	AssetID             string    `json:"assetID"`
	ScheduleHappeningID string    `json:"scheduleHappeningID"`
	OccurrenceStart     time.Time `json:"occurrenceStart"`
	// PaymentTermsRef optionally carries a Paymentus PaymentTerms ref/embed.
	PaymentTermsRef string    `json:"paymentTermsRef,omitempty"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

// ErrBookingNotFound is returned when no booking exists at the key.
var ErrBookingNotFound = errors.New("booking not found")

// ErrCapacityExceeded is returned when the reservation lock is at capacity.
var ErrCapacityExceeded = errors.New("capacity exceeded: slot is fully booked")

// ErrIllegalTransition is returned when a status transition is not in the legal matrix.
var ErrIllegalTransition = errors.New("illegal booking status transition")

// BookingStore persists booking records keyed by (spaceID, bookingID).
type BookingStore interface {
	Create(ctx context.Context, b Booking) error
	Get(ctx context.Context, spaceID, bookingID string) (Booking, error)
	Update(ctx context.Context, b Booking) error
	ListByAsset(ctx context.Context, spaceID, assetID string) ([]Booking, error)
}

// ReservationLockStore persists reservation locks under the business space.
// Lock operations MUST be atomic (dalgo transaction-safe).
type ReservationLockStore interface {
	// GetOrCreate returns the existing lock or creates a new one with count=0.
	// Must be called within a transaction.
	GetOrCreate(ctx context.Context, spaceID, assetID string, occurrenceStart time.Time, capacity int) (ReservationLock, error)
	// Increment atomically increments the count and appends bookingID.
	// Returns ErrCapacityExceeded if count+1 > capacity.
	Increment(ctx context.Context, spaceID, assetID string, occurrenceStart time.Time, bookingID string) error
	// Decrement atomically decrements the count and removes bookingID.
	// Deletes the lock record if count reaches 0.
	Decrement(ctx context.Context, spaceID, assetID string, occurrenceStart time.Time, bookingID string) error
	// Get returns the current lock, or nil if none.
	Get(ctx context.Context, spaceID, assetID string, occurrenceStart time.Time) (*ReservationLock, error)
}
