package eventius_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/sneat-co/sneat-go-core/sneatcoretesting"

	"github.com/sneat-co/eventius/backend/eventius"
)

func TestListUpcomingEvents_ReturnsRollup(t *testing.T) {
	const host, space = "hostA", "spaceA"
	now := time.Date(2026, 7, 16, 0, 0, 0, 0, time.UTC)
	clk := &fixedClock{t: now}
	members := map[string]bool{host + "@" + space: true}

	srv, store := newTestServer(t, members, clk)

	// Seed an event starting tomorrow.
	e := eventius.Event{
		ID: "evt-upcoming", SpaceID: space,
		Title: "Dinner", Location: "Home",
		Start:     now.Add(24 * time.Hour),
		Status:    eventius.StatusActive,
		CreatedAt: now, UpdatedAt: now, CreatedBy: host,
		MinParticipants: 5,
	}
	if err := store.Create(context.Background(), e); err != nil {
		t.Fatalf("seed event: %v", err)
	}

	resp := doReq(t, http.MethodGet, srv.URL+"/v0/api4eventius/spaces/"+space+"/overview", host, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("overview: expected 200, got %d", resp.StatusCode)
	}
	defer func() { _ = resp.Body.Close() }()
	var results []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&results); err != nil {
		t.Fatalf("decode overview: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 upcoming event, got %d", len(results))
	}
	item := results[0]
	if item["id"] != "evt-upcoming" {
		t.Fatalf("unexpected event id: %v", item["id"])
	}
	rollup, ok := item["rollup"].(map[string]any)
	if !ok {
		t.Fatalf("expected rollup field, got %T: %v", item["rollup"], item["rollup"])
	}
	if rollup["minimumMet"] != false {
		t.Fatalf("minimumMet should be false with 0 RSVPs and min=5, got %v", rollup["minimumMet"])
	}
}

func TestListUpcomingEvents_RequiresMembership(t *testing.T) {
	const host, stranger, space = "hostA", "stranger", "spaceA"
	clk := &fixedClock{t: time.Now().UTC()}
	srv, _ := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)

	resp := doReq(t, http.MethodGet, srv.URL+"/v0/api4eventius/spaces/"+space+"/overview", stranger, nil)
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for non-member, got %d", resp.StatusCode)
	}
	_ = resp.Body.Close()
}

func TestListOpenAttention_RequiresMembership(t *testing.T) {
	const host, stranger, space = "hostA", "stranger", "spaceA"
	clk := &fixedClock{t: time.Now().UTC()}
	srv, _ := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)

	resp := doReq(t, http.MethodGet, srv.URL+"/v0/api4eventius/spaces/"+space+"/attention", stranger, nil)
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for non-member, got %d", resp.StatusCode)
	}
	_ = resp.Body.Close()
}

func TestListOpenAttention_ReturnsItems(t *testing.T) {
	const host, space = "hostA", "spaceA"
	now := time.Date(2026, 7, 16, 0, 0, 0, 0, time.UTC)
	clk := &fixedClock{t: now}
	members := map[string]bool{host + "@" + space: true}

	db := sneatcoretesting.NewMemoryDB()
	store := eventius.NewDalgoStore(db)
	attStore := eventius.NewDalgoAttentionStore(db)

	h := eventius.NewHandler(
		store,
		eventius.NewDalgoInvitationStore(db),
		eventius.NewDalgoSlotStore(db),
		eventius.NewDalgoLinkStore(db),
		eventius.NewDalgoRsvpStore(db),
		fakeMembership{members: members}, fakeIdentity{}, &spyEnricher{},
		&fakeHappeningCreator{ids: newSeqIDGen()},
		clk.now, newSeqIDGen(), testPublicBaseURL,
		eventius.WithAttentionStore(attStore),
	)
	mux := http.NewServeMux()
	h.Register(mux)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	// Seed an open attention item.
	item := eventius.AttentionItem{
		ID:      "att-1",
		SpaceID: space,
		EventID: "evt-1",
		Kind:    eventius.AttentionBelowMinimum,
		Detail:  "2 confirmed, below 5 minimum",
		At:      now,
	}
	if err := attStore.CreateAttention(context.Background(), item); err != nil {
		t.Fatalf("seed attention: %v", err)
	}

	resp := doReq(t, http.MethodGet, srv.URL+"/v0/api4eventius/spaces/"+space+"/attention", host, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("attention: expected 200, got %d", resp.StatusCode)
	}
	defer func() { _ = resp.Body.Close() }()
	var items []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&items); err != nil {
		t.Fatalf("decode attention: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 attention item, got %d", len(items))
	}
	if items[0]["id"] != "att-1" {
		t.Fatalf("unexpected item id: %v", items[0]["id"])
	}
}
