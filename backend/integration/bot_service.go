// Copyright 2026 Sneat.app

// Package integration contains Eventius application adapters. Host-specific
// authentication, Calendarius, and bot-provider bindings are supplied as ports.
package integration

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/sneat-co/eventius/backend/eventius"
)

type DBGetter func(context.Context) (dal.DB, error)

// BotService is a bot-framework-free application service. Its public methods
// structurally satisfy the Eventius bot adapter port without importing it.
type BotService struct {
	getDB      DBGetter
	membership eventius.Membership
	happenings eventius.HappeningCreator
	now        func() time.Time
}

func NewBotService(getDB DBGetter, membership eventius.Membership, happenings eventius.HappeningCreator) *BotService {
	return &BotService{getDB: getDB, membership: membership, happenings: happenings, now: time.Now}
}

type CreateEventSpec struct {
	Title, Location, Vertical, Label string
	Start                            time.Time
}

func (s *BotService) CreateEvent(ctx context.Context, userID, spaceID string, spec CreateEventSpec) (string, error) {
	return eventius.CreateEvent(ctx, s.membership, s.happenings, userID, spaceID, eventius.HappeningSpec{
		Title: spec.Title, Start: spec.Start, Location: spec.Location, Vertical: spec.Vertical, Label: spec.Label,
	})
}

func (s *BotService) ListUpcoming(ctx context.Context, spaceID string, horizon time.Duration) ([]eventius.EventWithRollup, error) {
	db, err := s.getDB(ctx)
	if err != nil {
		return nil, fmt.Errorf("eventius bot service get DB: %w", err)
	}
	eventsStore, rsvpStore := eventius.NewDalgoStore(db), eventius.NewDalgoRsvpStore(db)
	events, err := eventsStore.ListUpcoming(ctx, spaceID, s.now(), horizon)
	if err != nil {
		return nil, err
	}
	result := make([]eventius.EventWithRollup, 0, len(events))
	for _, e := range events {
		rsvps, _ := rsvpStore.ListByEvent(ctx, spaceID, e.ID)
		result = append(result, eventius.EventWithRollup{Event: e, Rollup: eventius.ComputeRollup(rsvps, e.MinParticipants)})
	}
	return result, nil
}

func (s *BotService) ListOpenAttention(ctx context.Context, spaceID string) ([]eventius.AttentionItem, map[string]eventius.Event, error) {
	db, err := s.getDB(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("eventius bot service get DB: %w", err)
	}
	eventsStore, attentionStore := eventius.NewDalgoStore(db), eventius.NewDalgoAttentionStore(db)
	items, err := attentionStore.ListOpenBySpace(ctx, spaceID)
	if err != nil {
		return nil, nil, err
	}
	events := make(map[string]eventius.Event, len(items))
	for _, item := range items {
		if _, ok := events[item.EventID]; !ok {
			if e, getErr := eventsStore.Get(ctx, spaceID, item.EventID); getErr == nil {
				events[item.EventID] = e
			}
		}
	}
	return items, events, nil
}

func (s *BotService) IssueOpenLink(ctx context.Context, spaceID, eventID string) (string, error) {
	db, err := s.getDB(ctx)
	if err != nil {
		return "", fmt.Errorf("eventius bot service get DB: %w", err)
	}
	link, err := eventius.NewDalgoLinkStore(db).GetOrCreateOpen(ctx, spaceID, eventID, randomID())
	if err != nil {
		return "", err
	}
	return "https://eventius.sneat.app/r/" + link.Token, nil
}

func randomID() string { var b [12]byte; _, _ = rand.Read(b[:]); return hex.EncodeToString(b[:]) }
