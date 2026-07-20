package eventius_test

import (
	"context"
	"testing"
	"time"

	"github.com/sneat-co/sneat-go-core/sneatcoretesting"

	"github.com/sneat-co/eventius/backend/eventius"
)

func TestDalgoAttentionStore_CreateAndListByEvent(t *testing.T) {
	ctx := context.Background()
	db := sneatcoretesting.NewMemoryDB()
	store := eventius.NewDalgoAttentionStore(db)

	now := time.Date(2026, 7, 16, 12, 0, 0, 0, time.UTC)
	item := eventius.AttentionItem{
		ID:      "att-1",
		SpaceID: "space-1",
		EventID: "evt-1",
		Kind:    eventius.AttentionBelowMinimum,
		Detail:  "2 confirmed, below 5 minimum",
		At:      now,
	}
	if err := store.CreateAttention(ctx, item); err != nil {
		t.Fatalf("CreateAttention: %v", err)
	}

	// ListByEvent for the right event.
	items, err := store.ListByEvent(ctx, "space-1", "evt-1")
	if err != nil {
		t.Fatalf("ListByEvent: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	if items[0].ID != "att-1" {
		t.Errorf("item ID=%q, want att-1", items[0].ID)
	}

	// ListByEvent for a different event returns empty.
	other, err := store.ListByEvent(ctx, "space-1", "evt-other")
	if err != nil {
		t.Fatalf("ListByEvent other: %v", err)
	}
	if len(other) != 0 {
		t.Fatalf("expected 0 items for other event, got %d", len(other))
	}
}

func TestDalgoAttentionStore_ListOpenBySpace(t *testing.T) {
	ctx := context.Background()
	db := sneatcoretesting.NewMemoryDB()
	store := eventius.NewDalgoAttentionStore(db)

	now := time.Date(2026, 7, 16, 12, 0, 0, 0, time.UTC)
	open := eventius.AttentionItem{
		ID:      "att-open",
		SpaceID: "space-1",
		EventID: "evt-1",
		Kind:    eventius.AttentionBelowMinimum,
		At:      now,
	}
	resolvedAt := now.Add(time.Hour)
	resolved := eventius.AttentionItem{
		ID:         "att-resolved",
		SpaceID:    "space-1",
		EventID:    "evt-1",
		Kind:       eventius.AttentionBelowMinimum,
		At:         now.Add(-time.Hour),
		ResolvedAt: &resolvedAt,
	}
	for _, ai := range []eventius.AttentionItem{open, resolved} {
		if err := store.CreateAttention(ctx, ai); err != nil {
			t.Fatalf("CreateAttention %s: %v", ai.ID, err)
		}
	}

	items, err := store.ListOpenBySpace(ctx, "space-1")
	if err != nil {
		t.Fatalf("ListOpenBySpace: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 open item, got %d: %+v", len(items), items)
	}
	if items[0].ID != "att-open" {
		t.Errorf("expected att-open, got %q", items[0].ID)
	}
}

func TestDalgoAttentionStore_ResolveAttention(t *testing.T) {
	ctx := context.Background()
	db := sneatcoretesting.NewMemoryDB()
	store := eventius.NewDalgoAttentionStore(db)

	now := time.Date(2026, 7, 16, 12, 0, 0, 0, time.UTC)
	item := eventius.AttentionItem{
		ID:      "att-1",
		SpaceID: "space-1",
		EventID: "evt-1",
		Kind:    eventius.AttentionBelowMinimum,
		At:      now,
	}
	if err := store.CreateAttention(ctx, item); err != nil {
		t.Fatalf("CreateAttention: %v", err)
	}

	resolvedAt := now.Add(time.Hour)
	if err := store.ResolveAttention(ctx, "space-1", "evt-1", eventius.AttentionBelowMinimum, resolvedAt); err != nil {
		t.Fatalf("ResolveAttention: %v", err)
	}

	// Now no open items.
	open, err := store.ListOpenBySpace(ctx, "space-1")
	if err != nil {
		t.Fatalf("ListOpenBySpace: %v", err)
	}
	if len(open) != 0 {
		t.Fatalf("expected 0 open items after resolve, got %d", len(open))
	}

	// The item should still exist in ListByEvent but with ResolvedAt set.
	items, err := store.ListByEvent(ctx, "space-1", "evt-1")
	if err != nil {
		t.Fatalf("ListByEvent: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 item (resolved), got %d", len(items))
	}
	if items[0].ResolvedAt == nil {
		t.Errorf("item should have ResolvedAt set after resolve")
	}
}

func TestDalgoAttentionStore_ResolveNoOp(t *testing.T) {
	ctx := context.Background()
	db := sneatcoretesting.NewMemoryDB()
	store := eventius.NewDalgoAttentionStore(db)

	// Resolving a non-existent item should not error.
	if err := store.ResolveAttention(ctx, "space-1", "evt-1", eventius.AttentionBelowMinimum, time.Now()); err != nil {
		t.Fatalf("ResolveAttention on nonexistent: %v", err)
	}
}
