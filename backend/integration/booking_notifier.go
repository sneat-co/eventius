// Copyright 2026 Sneat.app

package integration

import (
	"context"
	"fmt"

	"github.com/sneat-co/eventius/backend/eventius"
)

// BookingRecipients resolves the host users responsible for a vendor space.
// The host owns how membership is stored; Eventius owns the fan-out policy.
type BookingRecipients func(ctx context.Context, spaceID string) ([]string, error)

// BookingNotificationSink persists or queues one platform notification. Its
// payload is the Eventius booking event, so the host cannot accidentally own
// booking notification semantics.
type BookingNotificationSink func(ctx context.Context, recipientUserID string, notification eventius.BookingNotification) error

// PlatformBookingNotifier adapts Eventius booking events to generic host
// recipient resolution and notification delivery. It has no Sneat-Go or other
// extension implementation dependency.
type PlatformBookingNotifier struct {
	recipients BookingRecipients
	sink       BookingNotificationSink
}

var _ eventius.BookingNotifier = (*PlatformBookingNotifier)(nil)

func NewPlatformBookingNotifier(recipients BookingRecipients, sink BookingNotificationSink) *PlatformBookingNotifier {
	return &PlatformBookingNotifier{recipients: recipients, sink: sink}
}

func (n *PlatformBookingNotifier) NotifyBooking(ctx context.Context, booking eventius.BookingNotification) error {
	if booking.SpaceID == "" {
		return fmt.Errorf("eventius booking notification: empty spaceID")
	}
	if n.recipients == nil || n.sink == nil {
		return fmt.Errorf("eventius booking notification is not wired")
	}

	recipients, err := n.recipients(ctx, booking.SpaceID)
	if err != nil {
		return fmt.Errorf("resolve booking notification recipients: %w", err)
	}
	for _, recipientUserID := range recipients {
		if recipientUserID == "" {
			continue
		}
		if err := n.sink(ctx, recipientUserID, booking); err != nil {
			return fmt.Errorf("deliver booking notification to %s: %w", recipientUserID, err)
		}
	}
	return nil
}
