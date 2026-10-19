package integration

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/sneat-co/eventius/backend/eventius"
	"github.com/sneat-co/sneat-ext-contracts/eventius/botcontract"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
)

type staticMembership struct {
	isMember bool
	err      error
}

func (m staticMembership) IsMember(_ context.Context, _, _ string) (bool, error) {
	return m.isMember, m.err
}

type staticHappeningCreator struct {
	id  string
	err error
}

func (h staticHappeningCreator) CreateHappening(_ context.Context, _ string, _ string, _ eventius.HappeningSpec) (string, error) {
	return h.id, h.err
}

func TestBotService_CreateEvent(t *testing.T) {
	svc := NewBotService(
		nil,
		staticMembership{isMember: true},
		staticHappeningCreator{id: "happening-123"},
	)

	id, err := svc.CreateEvent(context.Background(), "u1", "s1", botcontract.CreateEventSpec{
		Title: "Team Lunch",
	})
	if err != nil {
		t.Fatalf("CreateEvent() error = %v", err)
	}
	if id != "happening-123" {
		t.Fatalf("CreateEvent() = %q, want happening-123", id)
	}
}

func TestBotService_ListUpcoming(t *testing.T) {
	ctx, db := sneatcoretesting.SetupMemoryDB(t)
	eventsStore := eventius.NewDalgoStore(db)
	rsvpStore := eventius.NewDalgoRsvpStore(db)

	now := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	start := now.Add(2 * time.Hour)

	// Create event
	evt := eventius.Event{
		ID:              "evt1",
		SpaceID:         "space1",
		Title:           "Hackathon",
		Start:           start,
		Location:        "HQ",
		MinParticipants: 2,
	}
	if err := eventsStore.Create(ctx, evt); err != nil {
		t.Fatal(err)
	}

	// Create RSVP
	if err := rsvpStore.Create(ctx, "space1", "evt1", eventius.Rsvp{
		ID:     "rsvp1",
		Status: eventius.RsvpYes,
		Adults: 2,
	}); err != nil {
		t.Fatal(err)
	}

	svc := NewBotService(func(context.Context) (dal.DB, error) { return db, nil }, nil, nil)
	svc.now = func() time.Time { return now }

	items, err := svc.ListUpcoming(ctx, "space1", 24*time.Hour)
	if err != nil {
		t.Fatalf("ListUpcoming error: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	if items[0].ID != "evt1" || items[0].Rollup.Adults != 2 {
		t.Fatalf("unexpected item data: %+v", items[0])
	}
}

func TestBotService_ListOpenAttention(t *testing.T) {
	ctx, db := sneatcoretesting.SetupMemoryDB(t)
	eventsStore := eventius.NewDalgoStore(db)
	attentionStore := eventius.NewDalgoAttentionStore(db)

	// 1. Create an event in DB
	evt := eventius.Event{
		ID:      "e1",
		SpaceID: "sp1",
		Title:   "Picnic",
	}
	if err := eventsStore.Create(ctx, evt); err != nil {
		t.Fatal(err)
	}

	now := time.Now()
	// 2. Create attention item for existing event
	if err := attentionStore.CreateAttention(ctx, eventius.AttentionItem{
		ID:      "att1",
		SpaceID: "sp1",
		EventID: "e1",
		Kind:    eventius.AttentionBelowMinimum,
		At:      now,
	}); err != nil {
		t.Fatal(err)
	}

	// 3. Create attention item for missing event
	if err := attentionStore.CreateAttention(ctx, eventius.AttentionItem{
		ID:      "att2",
		SpaceID: "sp1",
		EventID: "e2",
		Kind:    eventius.AttentionMinimumNotMetApproaching,
		At:      now,
	}); err != nil {
		t.Fatal(err)
	}

	svc := NewBotService(func(context.Context) (dal.DB, error) { return db, nil }, nil, nil)

	items, evts, err := svc.ListOpenAttention(ctx, "sp1")
	if err != nil {
		t.Fatalf("ListOpenAttention error: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 attention items, got %d", len(items))
	}
	if len(evts) != 1 || evts["e1"].Title != "Picnic" {
		t.Fatalf("expected events map to contain e1 Picnic, got %+v", evts)
	}
}

type errDBWrapper struct {
	dal.DB
	failQuery bool
}

func (w errDBWrapper) ExecuteQueryToRecordsReader(ctx context.Context, query dal.Query) (dal.RecordsReader, error) {
	if w.failQuery {
		return nil, errors.New("query failed")
	}
	return w.DB.ExecuteQueryToRecordsReader(ctx, query)
}

func (w errDBWrapper) RunReadwriteTransaction(ctx context.Context, f func(ctx context.Context, tx dal.ReadwriteTransaction) error, options ...dal.TransactionOption) error {
	if w.failQuery {
		return errors.New("tx failed")
	}
	return w.DB.RunReadwriteTransaction(ctx, f, options...)
}

func TestBotService_QueryErrors(t *testing.T) {
	ctx, rawDB := sneatcoretesting.SetupMemoryDB(t)
	db := errDBWrapper{DB: rawDB, failQuery: true}
	svc := NewBotService(func(context.Context) (dal.DB, error) { return db, nil }, nil, nil)

	if _, err := svc.ListUpcoming(ctx, "sp", time.Hour); err == nil {
		t.Fatal("expected ListUpcoming error")
	}
	if _, _, err := svc.ListOpenAttention(ctx, "sp"); err == nil {
		t.Fatal("expected ListOpenAttention error")
	}
	if _, err := svc.IssueOpenLink(ctx, "sp", "evt"); err == nil {
		t.Fatal("expected IssueOpenLink error")
	}
}
