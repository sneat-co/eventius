// Copyright 2026 Sneat.app

package integration

import (
	"context"
	"strings"
	"testing"

	"github.com/sneat-co/eventius/backend/eventius"
)

func TestRenderHostRSVPNotification(t *testing.T) {
	for _, tc := range []struct {
		channel     RSVPNotificationChannel
		wantErr     bool
		wantSubject bool
	}{
		{RSVPNotificationTelegram, false, false},
		{RSVPNotificationInApp, false, false},
		{RSVPNotificationEmail, false, true},
		{"sms", true, false},
	} {
		t.Run(string(tc.channel), func(t *testing.T) {
			got, err := RenderHostRSVPNotification(context.Background(), tc.channel, "Jordan Rivera", eventius.RsvpYes, nil)
			if (err != nil) != tc.wantErr {
				t.Fatalf("RenderHostRSVPNotification() error = %v, wantErr %v", err, tc.wantErr)
			}
			if tc.wantErr {
				return
			}
			if !strings.Contains(got.Text, "Jordan Rivera") || !strings.Contains(got.Text, "going") {
				t.Fatalf("rendered text = %q, want guest and RSVP answer", got.Text)
			}
			if tc.wantSubject && got.Subject == "" {
				t.Fatal("email subject is empty")
			}
		})
	}
	t.Run("maybe answer", func(t *testing.T) {
		got, err := RenderHostRSVPNotification(context.Background(), RSVPNotificationInApp, "Sam", eventius.RsvpMaybe, nil)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(got.Text, "maybe") {
			t.Fatalf("rendered text = %q, want maybe", got.Text)
		}
	})
}

func TestRenderHostRSVPNotificationWithoutGuestName(t *testing.T) {
	got, err := RenderHostRSVPNotification(context.Background(), RSVPNotificationTelegram, "", eventius.RsvpNo, nil)
	if err != nil {
		t.Fatalf("RenderHostRSVPNotification() error = %v", err)
	}
	if !strings.Contains(got.Text, "declined") {
		t.Fatalf("rendered text = %q, want answer-only message", got.Text)
	}
}

func TestRSVPNotificationEventIDForDedup(t *testing.T) {
	if got, want := (RSVPNotification{ResponderUserID: "guest1"}).EventIDForDedup(), "rsvp-received:guest1"; got != want {
		t.Errorf("EventIDForDedup() = %q, want %q", got, want)
	}
}
