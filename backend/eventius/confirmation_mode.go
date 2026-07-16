package eventius

import "time"

// ConfirmationMode is the vendor-configurable booking confirmation mode
// (spec: eventius/asset-bookings REQ:confirmation-mode).
type ConfirmationMode string

const (
	// ConfirmationAuto — bookings are confirmed immediately on creation.
	ConfirmationAuto ConfirmationMode = "auto"
	// ConfirmationManual — bookings are created held and await an explicit
	// vendor confirm (or cancel/decline) action.
	ConfirmationManual ConfirmationMode = "manual"
)

// ResolveConfirmationMode resolves the effective confirmation mode using the
// two-rung whole-value ladder (same shape as ResolveTerms):
//  1. Happening-level override (non-empty) wins as a whole value.
//  2. Asset default (non-empty) wins as a whole value.
//  3. Both empty → ConfirmationAuto.
func ResolveConfirmationMode(happeningOverride, assetDefault ConfirmationMode) ConfirmationMode {
	if happeningOverride != "" {
		return happeningOverride
	}
	if assetDefault != "" {
		return assetDefault
	}
	return ConfirmationAuto
}

// PendingConfirmationDue reports whether a held booking's confirmation window
// has elapsed: true iff the booking is still held, has a CreatedAt, and
// now - CreatedAt >= timeout.
//
// This is only the decision function — timing/scheduling is host-owned
// (standard platform pattern): the host runs the sweep and, when this returns
// true, applies the auto-cancel via the existing CancelBooking (a vendor
// decline is the same cancel transition).
func PendingConfirmationDue(b Booking, timeout time.Duration, now time.Time) bool {
	return b.Status == BookingStatusHeld && !b.CreatedAt.IsZero() && now.Sub(b.CreatedAt) >= timeout
}
