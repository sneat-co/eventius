package eventius

import (
	"context"
	"time"
)

// BookingNotification carries the payload of a vendor booking-created (or
// booking-cancelled) notification. It references the asset, occurrence and
// customer by ref only — no PII is copied into the notification payload.
//
// Spec: eventius/asset-bookings REQ:vendor-booking-notification — when a booking
// is created against an asset, the vendor (the business space) MUST be notified
// in BOTH confirmation modes. In manual mode the awaiting-confirmation attention
// item also carries the notification duty; in auto mode there is no attention
// item, so this notification is the only signal the vendor receives.
type BookingNotification struct {
	// SpaceID is the business (vendor) space that owns the asset.
	SpaceID string `json:"spaceID"`
	// BookingID is the created (or cancelled) booking's ID.
	BookingID string `json:"bookingID"`
	// AssetID is the booked asset.
	AssetID string `json:"assetID"`
	// OccurrenceStart is the booked occurrence's start time.
	OccurrenceStart time.Time `json:"occurrenceStart"`
	// CustomerRef is the one-way ref to the customer contact ("customer:{id}").
	CustomerRef string `json:"customerRef"`
	// Status is the booking status at the time of the notification.
	Status BookingStatus `json:"status"`
	// Event distinguishes a created notification from a cancelled one.
	Event BookingNotificationEvent `json:"event"`
	// At is the notification timestamp.
	At time.Time `json:"at"`
}

// BookingNotificationEvent distinguishes the booking lifecycle event that
// triggered the notification.
type BookingNotificationEvent string

const (
	// BookingNotificationCreated signals a newly created booking.
	BookingNotificationCreated BookingNotificationEvent = "booking-created"
	// BookingNotificationCancelled signals a cancelled booking.
	BookingNotificationCancelled BookingNotificationEvent = "booking-cancelled"
)

// BookingNotifier delivers a vendor booking notification. The host wires the
// platform notification infrastructure; eventius/backend only defines the port.
//
// Emission is best-effort: NotifyBooking returning an error MUST NOT fail the
// booking creation or cancellation (per REQ:vendor-booking-notification). A nil
// BookingNotifier means the host has not wired notification delivery — callers
// skip emission entirely.
type BookingNotifier interface {
	NotifyBooking(ctx context.Context, n BookingNotification) error
}

// emitBookingNotification calls the notifier best-effort. A nil notifier or a
// delivery error is swallowed — the booking operation never fails because of a
// notification. Returns the (ignored) error only for testability.
func emitBookingNotification(ctx context.Context, notifier BookingNotifier, n BookingNotification) error {
	if notifier == nil {
		return nil
	}
	return notifier.NotifyBooking(ctx, n)
}
