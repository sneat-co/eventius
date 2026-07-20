// Copyright 2026 Sneat.app

package integration

import (
	"context"
	"fmt"

	"github.com/sneat-co/eventius/backend/eventius"
	"github.com/sneat-co/sneat-translations/trans"
	"github.com/strongo/i18n"
)

// RSVPNotificationChannel is the transport-neutral channel Eventius supports
// for a host RSVP alert. The executable host maps these values to its concrete
// notification infrastructure.
type RSVPNotificationChannel string

const (
	RSVPNotificationTelegram RSVPNotificationChannel = "telegram"
	RSVPNotificationInApp    RSVPNotificationChannel = "in-app"
	RSVPNotificationEmail    RSVPNotificationChannel = "email"
)

// RSVPNotification is the Eventius-owned business event sent to a host after a
// signed-in attendee records an RSVP. It deliberately contains no notificator
// storage or delivery types.
type RSVPNotification struct {
	HostSpaceID     string
	EventID         string
	ResponderUserID string
	GuestName       string
	Answer          eventius.RsvpStatus
}

// EventIDForDedup returns the Eventius business-event key used by the host's
// notification infrastructure for idempotency.
func (n RSVPNotification) EventIDForDedup() string {
	return "rsvp-received:" + n.ResponderUserID
}

// RenderedRSVPNotification is a transport-neutral rendered message. The host
// turns it into its concrete channel response.
type RenderedRSVPNotification struct {
	Subject string
	Text    string
}

// RenderHostRSVPNotification owns the Eventius RSVP message copy and answer
// semantics. A nil translator deliberately falls back to English so delivery
// remains useful for legacy host callers.
func RenderHostRSVPNotification(ctx context.Context, channel RSVPNotificationChannel, guestName string, answer eventius.RsvpStatus, translator i18n.SingleLocaleTranslator) (RenderedRSVPNotification, error) {
	if translator == nil {
		translator = i18n.NewSingleMapTranslator(
			i18n.GetLocaleByCode5(i18n.LocaleCodeEnUK),
			i18n.NewMapTranslator(ctx, i18n.LocaleCodeEnUK, trans.TRANS),
		)
	}

	answerLabel := rsvpAnswerLabel(translator, answer)
	var body string
	if guestName != "" {
		body = translator.Translate(trans.EventiusHostRsvpReceived, guestName, answerLabel)
	} else {
		body = translator.Translate(trans.EventiusHostRsvpReceivedNoName, answerLabel)
	}

	switch channel {
	case RSVPNotificationTelegram, RSVPNotificationInApp:
		return RenderedRSVPNotification{Text: body}, nil
	case RSVPNotificationEmail:
		return RenderedRSVPNotification{
			Subject: translator.Translate(trans.EventiusHostRsvpReceivedSubject),
			Text:    body,
		}, nil
	default:
		return RenderedRSVPNotification{}, fmt.Errorf("eventius host-RSVP notification does not support channel %q", channel)
	}
}

func rsvpAnswerLabel(translator i18n.SingleLocaleTranslator, answer eventius.RsvpStatus) string {
	switch answer {
	case eventius.RsvpYes:
		return translator.Translate(trans.EventiusRsvpAnswerGoing)
	case eventius.RsvpNo:
		return translator.Translate(trans.EventiusRsvpAnswerDeclined)
	default:
		return translator.Translate(trans.EventiusRsvpAnswerMaybe)
	}
}
