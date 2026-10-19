// Copyright 2026 Sneat.app

package integration

import (
	"context"
	"errors"
	"testing"

	"github.com/sneat-co/eventius/backend/eventius"
)

func TestPlatformBookingNotifierFansOutAndSkipsEmptyRecipients(t *testing.T) {
	var got []string
	notifier := NewPlatformBookingNotifier(
		func(_ context.Context, spaceID string) ([]string, error) {
			if spaceID != "vendor" {
				t.Fatalf("spaceID = %q", spaceID)
			}
			return []string{"owner", "", "staff"}, nil
		},
		func(_ context.Context, recipient string, _ eventius.BookingNotification) error {
			got = append(got, recipient)
			return nil
		},
	)
	if err := notifier.NotifyBooking(context.Background(), eventius.BookingNotification{SpaceID: "vendor"}); err != nil {
		t.Fatalf("NotifyBooking() error = %v", err)
	}
	if len(got) != 2 || got[0] != "owner" || got[1] != "staff" {
		t.Fatalf("recipients = %v, want [owner staff]", got)
	}
}

func TestPlatformBookingNotifierErrors(t *testing.T) {
	t.Run("empty space", func(t *testing.T) {
		n := NewPlatformBookingNotifier(func(context.Context, string) ([]string, error) { return nil, nil }, func(context.Context, string, eventius.BookingNotification) error { return nil })
		if err := n.NotifyBooking(context.Background(), eventius.BookingNotification{}); err == nil {
			t.Fatal("expected error")
		}
	})
	t.Run("not wired", func(t *testing.T) {
		n := NewPlatformBookingNotifier(nil, nil)
		if err := n.NotifyBooking(context.Background(), eventius.BookingNotification{SpaceID: "space1"}); err == nil {
			t.Fatal("expected error")
		}
	})
	t.Run("recipient resolution", func(t *testing.T) {
		n := NewPlatformBookingNotifier(func(context.Context, string) ([]string, error) { return nil, errors.New("boom") }, func(context.Context, string, eventius.BookingNotification) error { return nil })
		if err := n.NotifyBooking(context.Background(), eventius.BookingNotification{SpaceID: "vendor"}); err == nil {
			t.Fatal("expected error")
		}
	})
	t.Run("delivery", func(t *testing.T) {
		n := NewPlatformBookingNotifier(func(context.Context, string) ([]string, error) { return []string{"owner"}, nil }, func(context.Context, string, eventius.BookingNotification) error { return errors.New("boom") })
		if err := n.NotifyBooking(context.Background(), eventius.BookingNotification{SpaceID: "vendor"}); err == nil {
			t.Fatal("expected error")
		}
	})
}
