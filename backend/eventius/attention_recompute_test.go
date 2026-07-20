package eventius_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/sneat-co/sneat-go-core/sneatcoretesting"

	"github.com/sneat-co/eventius/backend/eventius"
)

// newServerWithAttentionStore returns a test server backed by a real
// AttentionStore so the recomputeAttention path can be exercised.
func newServerWithAttentionStore(t *testing.T, members map[string]bool, clk *fixedClock) (*httptest.Server, eventius.EventStore, eventius.AttentionStore) {
	t.Helper()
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
	return srv, store, attStore
}

// TestRecomputeAttention_BelowMinimumCreated tests that submitting an RSVP that
// causes a minimum transition (met→unmet) creates an attention item.
func TestRecomputeAttention_BelowMinimumCreated(t *testing.T) {
	const host, space = "hostA", "spaceA"
	now := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	clk := &fixedClock{t: now}
	members := map[string]bool{host + "@" + space: true}

	srv, store, attStore := newServerWithAttentionStore(t, members, clk)

	// Seed an event with minParticipants=5 and one existing yes-RSVP (3 adults).
	// Then issue an open link and cancel the yes-RSVP to trigger met→unmet.
	// Simpler: seed with min=3, then submit a no-RSVP after a yes-RSVP to trigger
	// the transition through the re-submit path.

	// Seed event with min=1.
	e := eventius.Event{
		ID: "evt-att", SpaceID: space,
		Title: "Test", Location: "x",
		Start:     now.Add(7 * 24 * time.Hour),
		Status:    eventius.StatusActive,
		CreatedAt: now, UpdatedAt: now, CreatedBy: host,
		MinParticipants: 1,
	}
	if err := store.Create(context.Background(), e); err != nil {
		t.Fatalf("seed event: %v", err)
	}

	token := issueOpenToken(t, srv.URL, space, "evt-att", host)

	// Submit yes (met=true since 1 adult >= min=1).
	resp1 := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/rsvp/"+token, "", map[string]any{
		"status": "yes", "adults": 1, "children": 0, "selfIdentifiedName": "Jordan",
	})
	if resp1.StatusCode != http.StatusCreated {
		t.Fatalf("first submit: expected 201, got %d", resp1.StatusCode)
	}
	first := decodeEvent(t, resp1)
	rsvpID := first["id"].(string)

	// Now update to no (met→unmet transition).
	resp2 := updateRsvp(t, srv.URL, token, rsvpID, "", map[string]any{
		"status": "no", "adults": 0, "children": 0,
	})
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("update to no: expected 200, got %d", resp2.StatusCode)
	}
	_ = resp2.Body.Close()
	// Attention store should have an open below-minimum item.
	items, err := attStore.ListOpenBySpace(context.Background(), space)
	if err != nil {
		t.Fatalf("ListOpenBySpace: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 open attention item, got %d: %+v", len(items), items)
	}
	if items[0].Kind != eventius.AttentionBelowMinimum {
		t.Errorf("expected below-minimum kind, got %q", items[0].Kind)
	}
}

// TestRecomputeAttention_BelowMinimumResolved tests that going from unmet→met
// resolves the open attention item.
func TestRecomputeAttention_BelowMinimumResolved(t *testing.T) {
	const host, space = "hostA", "spaceA"
	now := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	clk := &fixedClock{t: now}
	members := map[string]bool{host + "@" + space: true}

	srv, store, attStore := newServerWithAttentionStore(t, members, clk)

	e := eventius.Event{
		ID: "evt-resolve", SpaceID: space,
		Title: "Test", Location: "x",
		Start:     now.Add(7 * 24 * time.Hour),
		Status:    eventius.StatusActive,
		CreatedAt: now, UpdatedAt: now, CreatedBy: host,
		MinParticipants: 2,
	}
	if err := store.Create(context.Background(), e); err != nil {
		t.Fatalf("seed event: %v", err)
	}

	token := issueOpenToken(t, srv.URL, space, "evt-resolve", host)

	// Submit yes with 1 adult (below min=2 → unmet, but prev=initial(empty) so
	// initial state is MinimumMet=false (0 < 2), transition to still unmet = no action.
	// Then submit more to exceed.
	resp1 := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/rsvp/"+token, "", map[string]any{
		"status": "yes", "adults": 2, "children": 0, "selfIdentifiedName": "Jordan",
	})
	if resp1.StatusCode != http.StatusCreated {
		t.Fatalf("first submit: expected 201, got %d", resp1.StatusCode)
	}
	first := decodeEvent(t, resp1)
	rsvpID := first["id"].(string)

	// Update to no (met→unmet).
	resp2 := updateRsvp(t, srv.URL, token, rsvpID, "", map[string]any{
		"status": "no", "adults": 0, "children": 0,
	})
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("update to no: expected 200, got %d", resp2.StatusCode)
	}
	_ = resp2.Body.Close()
	// Verify one attention item.
	items, err := attStore.ListOpenBySpace(context.Background(), space)
	if err != nil {
		t.Fatalf("ListOpenBySpace: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 open item after met→unmet, got %d", len(items))
	}

	// Update back to yes (unmet→met → resolve).
	resp3 := updateRsvp(t, srv.URL, token, rsvpID, "", map[string]any{
		"status": "yes", "adults": 2, "children": 0,
	})
	if resp3.StatusCode != http.StatusOK {
		t.Fatalf("update back to yes: expected 200, got %d", resp3.StatusCode)
	}
	_ = resp3.Body.Close()
	// Open items should now be empty.
	open, err := attStore.ListOpenBySpace(context.Background(), space)
	if err != nil {
		t.Fatalf("ListOpenBySpace after resolve: %v", err)
	}
	if len(open) != 0 {
		t.Fatalf("expected 0 open items after unmet→met, got %d: %+v", len(open), open)
	}
}

// TestNewAttentionEmitterTODO_IsNoop tests that the noop emitter is a no-op.
func TestNewAttentionEmitterTODO_IsNoop(t *testing.T) {
	e := eventius.NewAttentionEmitterTODO()
	if err := e.Emit(context.Background(), eventius.AttentionItem{}); err != nil {
		t.Fatalf("noop emitter must not error, got %v", err)
	}
}
