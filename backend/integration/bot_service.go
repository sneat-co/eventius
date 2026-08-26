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
	"github.com/sneat-co/sneat-ext-contracts/eventius/botcontract"
)

type DBGetter func(context.Context) (dal.DB, error)

// BotService is a bot-framework-free application service. It implements the
// extension-owned bot contract while retaining all persistence in Eventius.
type BotService struct {
	getDB         DBGetter
	membership    eventius.Membership
	happenings    eventius.HappeningCreator
	now           func() time.Time
	publicBaseURL string
}

var _ botcontract.Service = (*BotService)(nil)

func NewBotService(getDB DBGetter, membership eventius.Membership, happenings eventius.HappeningCreator) *BotService {
	return &BotService{getDB: getDB, membership: membership, happenings: happenings, now: time.Now}
}

// WithPublicBaseURL sets the public origin used for minted share links. Hosts
// must call this with the deployed public origin; without it the
// eventius.DefaultPublicBaseURL fallback is used.
func (s *BotService) WithPublicBaseURL(baseURL string) *BotService {
	s.publicBaseURL = baseURL
	return s
}

func (s *BotService) CreateEvent(ctx context.Context, userID, spaceID string, spec botcontract.CreateEventSpec) (string, error) {
	return eventius.CreateEvent(ctx, s.membership, s.happenings, userID, spaceID, eventius.HappeningSpec{
		Title: spec.Title, Start: spec.Start, Location: spec.Location, Vertical: spec.Vertical, Label: spec.Label,
	})
}

func (s *BotService) ListUpcoming(ctx context.Context, spaceID string, horizon time.Duration) ([]botcontract.EventWithRollup, error) {
	db, err := s.getDB(ctx)
	if err != nil {
		return nil, fmt.Errorf("eventius bot service get DB: %w", err)
	}
	eventsStore, rsvpStore := eventius.NewDalgoStore(db), eventius.NewDalgoRsvpStore(db)
	events, err := eventsStore.ListUpcoming(ctx, spaceID, s.now(), horizon)
	if err != nil {
		return nil, err
	}
	result := make([]botcontract.EventWithRollup, 0, len(events))
	for _, e := range events {
		rsvps, _ := rsvpStore.ListByEvent(ctx, spaceID, e.ID)
		rollup := eventius.ComputeRollup(rsvps, e.MinParticipants)
		result = append(result, botcontract.EventWithRollup{
			Event:  botEvent(e),
			Rollup: botcontract.Rollup{Adults: rollup.Adults, Children: rollup.Children, OpenAttention: rollup.OpenAttention},
		})
	}
	return result, nil
}

func (s *BotService) ListOpenAttention(ctx context.Context, spaceID string) ([]botcontract.AttentionItem, map[string]botcontract.Event, error) {
	db, err := s.getDB(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("eventius bot service get DB: %w", err)
	}
	eventsStore, attentionStore := eventius.NewDalgoStore(db), eventius.NewDalgoAttentionStore(db)
	items, err := attentionStore.ListOpenBySpace(ctx, spaceID)
	if err != nil {
		return nil, nil, err
	}
	events := make(map[string]botcontract.Event, len(items))
	for _, item := range items {
		if _, ok := events[item.EventID]; !ok {
			if e, getErr := eventsStore.Get(ctx, spaceID, item.EventID); getErr == nil {
				events[item.EventID] = botEvent(e)
			}
		}
	}
	result := make([]botcontract.AttentionItem, 0, len(items))
	for _, item := range items {
		result = append(result, botcontract.AttentionItem{
			EventID: item.EventID, Kind: string(item.Kind), Detail: item.Detail, At: item.At, ResolvedAt: item.ResolvedAt,
		})
	}
	return result, events, nil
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
	base := s.publicBaseURL
	if base == "" {
		base = eventius.DefaultPublicBaseURL
	}
	return base + "/r/" + link.Token, nil
}

func randomID() string { var b [12]byte; _, _ = rand.Read(b[:]); return hex.EncodeToString(b[:]) }

func botEvent(event eventius.Event) botcontract.Event {
	return botcontract.Event{
		ID: event.ID, Title: event.Title, Start: event.Start, Location: event.Location, MinParticipants: event.MinParticipants,
	}
}
