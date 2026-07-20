package eventius_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/sneat-co/sneat-go-core/sneatcoretesting"

	"github.com/sneat-co/eventius/backend/eventius"
)

// TestCreateEvent_NegativeMinParticipantsRejects400 verifies that createEvent
// with minParticipants=-1 is rejected with 400.
func TestCreateEvent_NegativeMinParticipantsRejects400(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Now().UTC()}
	srv, _ := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)

	resp := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/spaces/"+space+"/events", host, map[string]any{
		"title":           "Test Event",
		"start":           time.Now().Add(24 * time.Hour).Format(time.RFC3339),
		"location":        "Somewhere",
		"minParticipants": -1,
	})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("createEvent with minParticipants=-1: expected 400, got %d", resp.StatusCode)
	}
	_ = resp.Body.Close()
}

// TestUpdateEvent_SetsMinParticipantsAndPersists verifies that updateEvent sets
// minParticipants correctly and persists the value.
func TestUpdateEvent_SetsMinParticipantsAndPersists(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC)}
	srv, store := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)

	eventID := createEventForInvites(t, store, space, host)
	eventURL := srv.URL + "/v0/api4eventius/spaces/" + space + "/events/" + eventID

	minP := 10
	resp := doReq(t, http.MethodPut, eventURL, host, map[string]any{
		"minParticipants": minP,
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("updateEvent: expected 200, got %d", resp.StatusCode)
	}
	body := decodeEvent(t, resp)
	if body["minParticipants"] != float64(minP) {
		t.Fatalf("updateEvent response minParticipants=%v, want %d", body["minParticipants"], minP)
	}

	// Verify persisted.
	e, err := store.Get(context.Background(), space, eventID)
	if err != nil {
		t.Fatalf("store.Get: %v", err)
	}
	if e.MinParticipants != minP {
		t.Fatalf("persisted MinParticipants=%d, want %d", e.MinParticipants, minP)
	}
}

// TestUpdateEvent_NegativeMinParticipantsRejects400 verifies updateEvent with
// minParticipants=-1 returns 400.
func TestUpdateEvent_NegativeMinParticipantsRejects400(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC)}
	srv, store := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)

	eventID := createEventForInvites(t, store, space, host)
	eventURL := srv.URL + "/v0/api4eventius/spaces/" + space + "/events/" + eventID

	resp := doReq(t, http.MethodPut, eventURL, host, map[string]any{
		"minParticipants": -1,
	})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("updateEvent with minParticipants=-1: expected 400, got %d", resp.StatusCode)
	}
	_ = resp.Body.Close()
	// Event unchanged.
	e, err := store.Get(context.Background(), space, eventID)
	if err != nil {
		t.Fatalf("store.Get: %v", err)
	}
	if e.MinParticipants != 0 {
		t.Fatalf("event should not be changed on bad request, MinParticipants=%d", e.MinParticipants)
	}
}

// TestListUpcoming_FiltersByHorizon verifies ListUpcoming on the store.
func TestListUpcoming_FiltersByHorizon(t *testing.T) {
	const space = "spaceA"
	now := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)

	ctx := context.Background()
	db := sneatcoretesting.NewMemoryDB()
	store := eventius.NewDalgoStore(db)

	// Event starting tomorrow (within 30d horizon).
	e1 := eventius.Event{
		ID: "ev-tomorrow", SpaceID: space,
		Title: "Tomorrow", Location: "x",
		Start:     now.Add(24 * time.Hour),
		Status:    eventius.StatusActive,
		CreatedAt: now, UpdatedAt: now, CreatedBy: "host",
	}
	// Event starting in 60 days (beyond 30d horizon).
	e2 := eventius.Event{
		ID: "ev-60d", SpaceID: space,
		Title: "Far Future", Location: "x",
		Start:     now.Add(60 * 24 * time.Hour),
		Status:    eventius.StatusActive,
		CreatedAt: now, UpdatedAt: now, CreatedBy: "host",
	}
	// Event in the past.
	e3 := eventius.Event{
		ID: "ev-past", SpaceID: space,
		Title: "Past", Location: "x",
		Start:     now.Add(-24 * time.Hour),
		Status:    eventius.StatusActive,
		CreatedAt: now, UpdatedAt: now, CreatedBy: "host",
	}
	for _, e := range []eventius.Event{e1, e2, e3} {
		if err := store.Create(ctx, e); err != nil {
			t.Fatalf("seed event %s: %v", e.ID, err)
		}
	}

	upcoming, err := store.ListUpcoming(ctx, space, now, 30*24*time.Hour)
	if err != nil {
		t.Fatalf("ListUpcoming: %v", err)
	}
	if len(upcoming) != 1 {
		t.Fatalf("expected 1 upcoming event, got %d: %+v", len(upcoming), upcoming)
	}
	if upcoming[0].ID != "ev-tomorrow" {
		t.Fatalf("expected ev-tomorrow, got %s", upcoming[0].ID)
	}
}
