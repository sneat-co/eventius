package integration

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/sneat-co/eventius/backend/eventius"
)

func TestBotServicePropagatesDatabaseFailure(t *testing.T) {
	t.Parallel()
	errDB := errors.New("database unavailable")
	service := NewBotService(func(context.Context) (dal.DB, error) { return nil, errDB }, nil, nil)

	if _, err := service.ListUpcoming(context.Background(), "space", time.Hour); !errors.Is(err, errDB) {
		t.Fatalf("ListUpcoming() error = %v, want wrapped %v", err, errDB)
	}
	if _, _, err := service.ListOpenAttention(context.Background(), "space"); !errors.Is(err, errDB) {
		t.Fatalf("ListOpenAttention() error = %v, want wrapped %v", err, errDB)
	}
	if _, err := service.IssueOpenLink(context.Background(), "space", "event"); !errors.Is(err, errDB) {
		t.Fatalf("IssueOpenLink() error = %v, want wrapped %v", err, errDB)
	}
}

func TestBotEventAndRandomID(t *testing.T) {
	t.Parallel()
	event := eventius.Event{ID: "event", Title: "Planning", Location: "Dublin", MinParticipants: 3}
	got := botEvent(event)
	if got.ID != event.ID || got.Title != event.Title || got.Location != event.Location || got.MinParticipants != event.MinParticipants {
		t.Fatalf("botEvent() = %#v", got)
	}
	if id := randomID(); len(id) != 24 {
		t.Fatalf("randomID() length = %d, want 24", len(id))
	}
}
