package eventius_test

// Tests for the event-capacity feature.
// AC: cap-enforced (task-1) and AC: headcount-math (task-2)
// Plan: organiser-wedge-event-capacity tasks 1+2

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/sneat-co/eventius/backend/eventius"
)

// --- ComputeRollupWithCapacity unit tests ---

// TestComputeRollupWithCapacity_UncappedEvent verifies that a zero capacity
// (uncapped) returns capacity=0 and ConfirmedHeadcount correctly computed.
func TestComputeRollupWithCapacity_UncappedEvent(t *testing.T) {
	rsvps := []eventius.Rsvp{
		{ID: "r1", Status: eventius.RsvpYes, Adults: 2, Children: 1},
		{ID: "r2", Status: eventius.RsvpNo, Adults: 0, Children: 0},
		{ID: "r3", Status: eventius.RsvpMaybe, Adults: 1, Children: 0},
	}
	r := eventius.ComputeRollupWithCapacity(rsvps, 0, 0)
	if r.ConfirmedHeadcount != 3 { // 2 adults + 1 child
		t.Errorf("ConfirmedHeadcount = %d, want 3", r.ConfirmedHeadcount)
	}
	if r.Capacity != 0 {
		t.Errorf("Capacity = %d, want 0 (uncapped)", r.Capacity)
	}
	if r.Yes != 1 || r.No != 1 || r.Maybe != 1 {
		t.Errorf("counts wrong: yes=%d no=%d maybe=%d", r.Yes, r.No, r.Maybe)
	}
}

// TestComputeRollupWithCapacity_CappedEvent verifies capacity is surfaced in
// the rollup when set.
func TestComputeRollupWithCapacity_CappedEvent(t *testing.T) {
	rsvps := []eventius.Rsvp{
		{ID: "r1", Status: eventius.RsvpYes, Adults: 3, Children: 0},
		{ID: "r2", Status: eventius.RsvpYes, Adults: 2, Children: 1},
	}
	r := eventius.ComputeRollupWithCapacity(rsvps, 0, 10)
	if r.ConfirmedHeadcount != 6 { // 3+2+1
		t.Errorf("ConfirmedHeadcount = %d, want 6", r.ConfirmedHeadcount)
	}
	if r.Capacity != 10 {
		t.Errorf("Capacity = %d, want 10", r.Capacity)
	}
}

// --- Capacity model: create/update persistence ---

// TestCapacity_CreateEvent_PersistsCapacity verifies that a capacity value
// submitted on createEvent is rejected with 400 when negative.
func TestCapacity_CreateEvent_RejectsNegative(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Now().UTC()}
	srv, _ := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)

	resp := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/spaces/"+space+"/events", host, map[string]any{
		"title":    "Test Event",
		"start":    time.Now().Add(24 * time.Hour).Format(time.RFC3339),
		"location": "Somewhere",
		"capacity": -1,
	})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("createEvent with capacity=-1: expected 400, got %d", resp.StatusCode)
	}
	_ = resp.Body.Close()
}

// TestCapacity_UpdateEvent_SetsAndPersists verifies updateEvent sets capacity
// and persists it.
func TestCapacity_UpdateEvent_SetsAndPersists(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC)}
	srv, store := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)
	eventID := createEventForInvites(t, store, space, host)
	eventURL := srv.URL + "/v0/api4eventius/spaces/" + space + "/events/" + eventID

	resp := doReq(t, http.MethodPut, eventURL, host, map[string]any{
		"capacity": 25,
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("updateEvent: expected 200, got %d", resp.StatusCode)
	}
	body := decodeEvent(t, resp)
	if body["capacity"] != float64(25) {
		t.Fatalf("updateEvent response capacity=%v, want 25", body["capacity"])
	}

	e, err := store.Get(context.Background(), space, eventID)
	if err != nil {
		t.Fatalf("store.Get: %v", err)
	}
	if e.Capacity != 25 {
		t.Fatalf("persisted Capacity=%d, want 25", e.Capacity)
	}
}

// TestCapacity_UpdateEvent_RejectsNegative verifies updateEvent rejects
// a negative capacity value.
func TestCapacity_UpdateEvent_RejectsNegative(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC)}
	srv, store := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)
	eventID := createEventForInvites(t, store, space, host)
	eventURL := srv.URL + "/v0/api4eventius/spaces/" + space + "/events/" + eventID

	resp := doReq(t, http.MethodPut, eventURL, host, map[string]any{
		"capacity": -5,
	})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("updateEvent with capacity=-5: expected 400, got %d", resp.StatusCode)
	}
	_ = resp.Body.Close()

	// Event unchanged.
	e, err := store.Get(context.Background(), space, eventID)
	if err != nil {
		t.Fatalf("store.Get: %v", err)
	}
	if e.Capacity != 0 {
		t.Fatalf("event should not change on bad request, Capacity=%d", e.Capacity)
	}
}

// --- Capacity enforcement on submitRsvp ---

// TestCapacity_SubmitRsvp_ExactlyAtCapAccepted verifies that a yes whose
// headcount fills the event exactly to cap is accepted (not rejected).
// AC: headcount-math boundary: exactly-at-cap accepted.
func TestCapacity_SubmitRsvp_ExactlyAtCapAccepted(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC)}
	srv, store := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)
	eventID := createEventForInvites(t, store, space, host)
	eventURL := srv.URL + "/v0/api4eventius/spaces/" + space + "/events/" + eventID

	// Set capacity to 5.
	setCapacity(t, srv.URL, space, eventID, host, 5)

	// Submit first RSVP: 3 headcount (2+1).
	token1 := issueOpenToken(t, srv.URL, space, eventID, host)
	r1 := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/rsvp/"+token1, "", map[string]any{
		"status": "yes", "adults": 2, "children": 1, "selfIdentifiedName": "Alice",
	})
	if r1.StatusCode != http.StatusCreated {
		t.Fatalf("first rsvp: expected 201, got %d", r1.StatusCode)
	}
	_ = r1.Body.Close()

	// Verify 3 of 5 taken. Submit second: exactly 2 more (fills to 5).
	// Open a second link (reuse same token is allowed but we need a different name).
	r2 := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/rsvp/"+token1, "", map[string]any{
		"status": "yes", "adults": 2, "children": 0, "selfIdentifiedName": "Bob Smith",
	})
	if r2.StatusCode != http.StatusCreated {
		t.Fatalf("second rsvp (exactly at cap): expected 201, got %d", r2.StatusCode)
	}
	_ = r2.Body.Close()

	// Confirm event URL still works (not broken by cap logic).
	ge := doReq(t, http.MethodGet, eventURL, host, nil)
	if ge.StatusCode != http.StatusOK {
		t.Fatalf("getEvent after fill: expected 200, got %d", ge.StatusCode)
	}
	_ = ge.Body.Close()
}

// TestCapacity_SubmitRsvp_CapPlusOneRejected verifies that a yes whose headcount
// would exceed the cap is rejected with 409.
// AC: headcount-math boundary: cap+1 rejected.
func TestCapacity_SubmitRsvp_CapPlusOneRejected(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC)}
	srv, store := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)
	eventID := createEventForInvites(t, store, space, host)

	// Set capacity to 3.
	setCapacity(t, srv.URL, space, eventID, host, 3)

	token := issueOpenToken(t, srv.URL, space, eventID, host)

	// First RSVP: 3 headcount fills the event.
	r1 := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/rsvp/"+token, "", map[string]any{
		"status": "yes", "adults": 2, "children": 1, "selfIdentifiedName": "Alice",
	})
	if r1.StatusCode != http.StatusCreated {
		t.Fatalf("first rsvp: expected 201, got %d", r1.StatusCode)
	}
	_ = r1.Body.Close()

	// Second RSVP: 1 more would push to 4 > cap of 3 — must be rejected.
	r2 := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/rsvp/"+token, "", map[string]any{
		"status": "yes", "adults": 1, "children": 0, "selfIdentifiedName": "Bob",
	})
	if r2.StatusCode != http.StatusConflict {
		body := decodeEvent(t, r2)
		t.Fatalf("cap+1 rsvp: expected 409, got %d body=%v", r2.StatusCode, body)
	}
	_ = r2.Body.Close()
}

// TestCapacity_SubmitRsvp_MaybeAndNoAlwaysAccepted verifies that maybe/no
// responses are accepted even when the event is full.
// AC: cap-enforced — maybe/no remain possible when event is full.
func TestCapacity_SubmitRsvp_MaybeAndNoAlwaysAccepted(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC)}
	srv, store := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)
	eventID := createEventForInvites(t, store, space, host)

	// Set capacity to 1.
	setCapacity(t, srv.URL, space, eventID, host, 1)

	token := issueOpenToken(t, srv.URL, space, eventID, host)

	// Fill the event (1 adult).
	r1 := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/rsvp/"+token, "", map[string]any{
		"status": "yes", "adults": 1, "children": 0, "selfIdentifiedName": "Alice",
	})
	if r1.StatusCode != http.StatusCreated {
		t.Fatalf("fill event: expected 201, got %d", r1.StatusCode)
	}
	_ = r1.Body.Close()

	// maybe is accepted even at cap.
	rMaybe := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/rsvp/"+token, "", map[string]any{
		"status": "maybe", "adults": 2, "children": 0, "selfIdentifiedName": "Bob",
	})
	if rMaybe.StatusCode != http.StatusCreated {
		t.Fatalf("maybe at cap: expected 201, got %d", rMaybe.StatusCode)
	}
	_ = rMaybe.Body.Close()

	// no is accepted even at cap.
	rNo := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/rsvp/"+token, "", map[string]any{
		"status": "no", "adults": 2, "children": 0, "selfIdentifiedName": "Carol",
	})
	if rNo.StatusCode != http.StatusCreated {
		t.Fatalf("no at cap: expected 201, got %d", rNo.StatusCode)
	}
	_ = rNo.Body.Close()
}

// TestCapacity_UpdateRsvp_LoweringYesAlwaysAccepted verifies that lowering a
// yes headcount is always accepted even at cap.
// AC: cap-enforced — lowering an existing yes remains accepted.
func TestCapacity_UpdateRsvp_LoweringYesAlwaysAccepted(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC)}
	srv, store := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)
	eventID := createEventForInvites(t, store, space, host)

	// Set capacity to 3.
	setCapacity(t, srv.URL, space, eventID, host, 3)

	token := issueOpenToken(t, srv.URL, space, eventID, host)

	// Submit yes with 3 adults (fills to cap).
	created := decodeEvent(t, doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/rsvp/"+token, "", map[string]any{
		"status": "yes", "adults": 3, "children": 0, "selfIdentifiedName": "Alice",
	}))
	rsvpID := created["id"].(string)

	// Lower the headcount to 2 (still yes) — must be accepted.
	upd := updateRsvp(t, srv.URL, token, rsvpID, "", map[string]any{
		"status": "yes", "adults": 2, "children": 0,
	})
	if upd.StatusCode != http.StatusOK {
		body := decodeEvent(t, upd)
		t.Fatalf("lower yes headcount: expected 200, got %d body=%v", upd.StatusCode, body)
	}
	_ = upd.Body.Close()
}

// TestCapacity_UpdateRsvp_SwitchingAwayFromYesReleasesHeadcount verifies
// that changing from yes to no releases the headcount so another yes can use it.
// AC: headcount-math — changing away from yes releases headcount.
func TestCapacity_UpdateRsvp_SwitchingAwayFromYesReleasesHeadcount(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC)}
	srv, store := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)
	eventID := createEventForInvites(t, store, space, host)

	// Set capacity to 2.
	setCapacity(t, srv.URL, space, eventID, host, 2)

	token := issueOpenToken(t, srv.URL, space, eventID, host)

	// Alice: yes, 2 adults (fills to cap).
	aliceCreated := decodeEvent(t, doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/rsvp/"+token, "", map[string]any{
		"status": "yes", "adults": 2, "children": 0, "selfIdentifiedName": "Alice",
	}))
	aliceRsvpID := aliceCreated["id"].(string)

	// Bob tries yes: cap+1 → rejected.
	r := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/rsvp/"+token, "", map[string]any{
		"status": "yes", "adults": 1, "children": 0, "selfIdentifiedName": "Bob",
	})
	if r.StatusCode != http.StatusConflict {
		t.Fatalf("Bob at cap: expected 409, got %d", r.StatusCode)
	}
	_ = r.Body.Close()

	// Alice switches to no → releases 2 headcount.
	upd := updateRsvp(t, srv.URL, token, aliceRsvpID, "", map[string]any{
		"status": "no",
	})
	if upd.StatusCode != http.StatusOK {
		t.Fatalf("Alice switch to no: expected 200, got %d", upd.StatusCode)
	}
	_ = upd.Body.Close()

	// Bob tries yes again: 1 ≤ 2 (released cap) → accepted.
	r2 := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/rsvp/"+token, "", map[string]any{
		"status": "yes", "adults": 1, "children": 0, "selfIdentifiedName": "Bob",
	})
	if r2.StatusCode != http.StatusCreated {
		body := decodeEvent(t, r2)
		t.Fatalf("Bob after release: expected 201, got %d body=%v", r2.StatusCode, body)
	}
	_ = r2.Body.Close()
}

// TestCapacity_UpdateRsvp_CapPlusOneRejected verifies that updateRsvp also
// enforces the cap when raising a headcount.
func TestCapacity_UpdateRsvp_CapPlusOneRejected(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC)}
	srv, store := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)
	eventID := createEventForInvites(t, store, space, host)

	// Set capacity to 2.
	setCapacity(t, srv.URL, space, eventID, host, 2)

	token := issueOpenToken(t, srv.URL, space, eventID, host)

	// Alice: yes, 2 adults (fills to cap).
	_ = doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/rsvp/"+token, "", map[string]any{
		"status": "yes", "adults": 2, "children": 0, "selfIdentifiedName": "Alice",
	})

	// Bob: yes, 1 adult — fills event, then tries to raise to 3 via updateRsvp.
	bobCreated := decodeEvent(t, doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/rsvp/"+token, "", map[string]any{
		"status": "no", "adults": 0, "children": 0, "selfIdentifiedName": "Bob",
	}))
	bobRsvpID := bobCreated["id"].(string)

	// Bob tries to switch to yes with 2 adults: 2 (Alice) + 2 (Bob) = 4 > cap 2.
	upd := updateRsvp(t, srv.URL, token, bobRsvpID, "", map[string]any{
		"status": "yes", "adults": 2, "children": 0,
	})
	if upd.StatusCode != http.StatusConflict {
		t.Fatalf("updateRsvp cap+1: expected 409, got %d", upd.StatusCode)
	}
	_ = upd.Body.Close()
}

// TestCapacity_UncappedEvent_YesAlwaysAccepted verifies that events without a
// capacity cap never reject a yes response.
func TestCapacity_UncappedEvent_YesAlwaysAccepted(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC)}
	srv, store := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)
	eventID := createEventForInvites(t, store, space, host)
	token := issueOpenToken(t, srv.URL, space, eventID, host)

	// Submit many yes responses; none should be rejected.
	names := []string{"Alice", "Bob", "Carol", "Dave", "Eve", "Frank", "Grace", "Hank"}
	for _, name := range names {
		r := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/rsvp/"+token, "", map[string]any{
			"status": "yes", "adults": 100, "children": 100, "selfIdentifiedName": name,
		})
		if r.StatusCode != http.StatusCreated {
			t.Fatalf("uncapped event, yes for %q: expected 201, got %d", name, r.StatusCode)
		}
		_ = r.Body.Close()
	}
}

// TestCapacity_ResolveToken_ExposesCapacityAndHeadcount verifies that the public
// resolveToken endpoint includes capacity and confirmedHeadcount for capped events.
// AC: cap-visible — responder page can render "N of C confirmed".
func TestCapacity_ResolveToken_ExposesCapacityAndHeadcount(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC)}
	srv, store := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)
	eventID := createEventForInvites(t, store, space, host)

	// Set capacity to 10.
	setCapacity(t, srv.URL, space, eventID, host, 10)

	token := issueOpenToken(t, srv.URL, space, eventID, host)

	// Submit yes with 3 headcount.
	r1 := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/rsvp/"+token, "", map[string]any{
		"status": "yes", "adults": 2, "children": 1, "selfIdentifiedName": "Alice",
	})
	if r1.StatusCode != http.StatusCreated {
		t.Fatalf("rsvp: expected 201, got %d", r1.StatusCode)
	}
	_ = r1.Body.Close()

	// Resolve the token and check capacity fields.
	rc := resolve(t, srv.URL, token)
	if rc["capacity"] != float64(10) {
		t.Errorf("resolveToken capacity = %v, want 10", rc["capacity"])
	}
	if rc["confirmedHeadcount"] != float64(3) {
		t.Errorf("resolveToken confirmedHeadcount = %v, want 3 (2 adults + 1 child)", rc["confirmedHeadcount"])
	}
}

// TestCapacity_ResolveToken_UncappedEventOmitsCapacityFields verifies that
// uncapped events do not expose capacity/confirmedHeadcount in the resolve response.
func TestCapacity_ResolveToken_UncappedEventOmitsCapacityFields(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC)}
	srv, store := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)
	eventID := createEventForInvites(t, store, space, host)
	// No capacity set.

	token := issueOpenToken(t, srv.URL, space, eventID, host)

	rc := resolve(t, srv.URL, token)
	// capacity should be absent or 0 (omitempty JSON).
	if cap, ok := rc["capacity"]; ok && cap != float64(0) {
		t.Errorf("uncapped event: capacity should be absent/0, got %v", cap)
	}
	// confirmedHeadcount should be absent or 0 (omitempty JSON).
	if hc, ok := rc["confirmedHeadcount"]; ok && hc != float64(0) {
		t.Errorf("uncapped event: confirmedHeadcount should be absent/0, got %v", hc)
	}
}

// --- unit: checkCapacity ---

// TestCheckCapacity_UncappedNeverRejects verifies capacity=0 always passes.
func TestCheckCapacity_UncappedNeverRejects(t *testing.T) {
	rsvps := []eventius.Rsvp{
		{ID: "r1", Status: eventius.RsvpYes, Adults: 999, Children: 999},
	}
	if err := eventius.CheckCapacityForTest(0, rsvps, "", eventius.RsvpYes, 1000, 1000); err != nil {
		t.Errorf("uncapped: expected no error, got %v", err)
	}
}

// TestCheckCapacity_ExactlyAtCapAccepted verifies exactly-at-cap is accepted.
func TestCheckCapacity_ExactlyAtCapAccepted(t *testing.T) {
	rsvps := []eventius.Rsvp{
		{ID: "r1", Status: eventius.RsvpYes, Adults: 3, Children: 0},
	}
	// capacity=5, current confirmed=3, new yes=2 → total=5 = cap → accepted.
	if err := eventius.CheckCapacityForTest(5, rsvps, "", eventius.RsvpYes, 2, 0); err != nil {
		t.Errorf("exactly at cap: expected no error, got %v", err)
	}
}

// TestCheckCapacity_CapPlusOneRejected verifies cap+1 is rejected.
func TestCheckCapacity_CapPlusOneRejected(t *testing.T) {
	rsvps := []eventius.Rsvp{
		{ID: "r1", Status: eventius.RsvpYes, Adults: 3, Children: 0},
	}
	// capacity=5, current confirmed=3, new yes=3 → total=6 > cap → rejected.
	err := eventius.CheckCapacityForTest(5, rsvps, "", eventius.RsvpYes, 3, 0)
	if err == nil {
		t.Fatalf("cap+1: expected ErrEventFull, got nil")
	}
}

// TestCheckCapacity_MaybeSkipsCapCheck verifies maybe/no bypass the cap.
func TestCheckCapacity_MaybeSkipsCapCheck(t *testing.T) {
	rsvps := []eventius.Rsvp{
		{ID: "r1", Status: eventius.RsvpYes, Adults: 5, Children: 0},
	}
	// capacity=5 (full), but maybe/no should never be rejected.
	if err := eventius.CheckCapacityForTest(5, rsvps, "", eventius.RsvpMaybe, 100, 0); err != nil {
		t.Errorf("maybe: expected no error, got %v", err)
	}
	if err := eventius.CheckCapacityForTest(5, rsvps, "", eventius.RsvpNo, 100, 0); err != nil {
		t.Errorf("no: expected no error, got %v", err)
	}
}

// TestCheckCapacity_PrevRsvpExcluded verifies the previous version of the
// responder's RSVP is excluded from the baseline so they can switch up/down.
func TestCheckCapacity_PrevRsvpExcluded(t *testing.T) {
	rsvps := []eventius.Rsvp{
		{ID: "r1", Status: eventius.RsvpYes, Adults: 3, Children: 0}, // Alice: fills to 3
		{ID: "r2", Status: eventius.RsvpYes, Adults: 2, Children: 0}, // Bob: current 2 of 5
	}
	// capacity=5, current total=5. Bob (r2) is updating to yes with 2 adults.
	// Without exclusion: 5 + 2 = 7 > 5. With exclusion of r2: 3 + 2 = 5 = cap → accepted.
	if err := eventius.CheckCapacityForTest(5, rsvps, "r2", eventius.RsvpYes, 2, 0); err != nil {
		t.Errorf("lower headcount same respondent: expected no error, got %v", err)
	}
}

// --- helpers ---

// setCapacity sets the event capacity via the update endpoint.
func setCapacity(t *testing.T, srvURL, space, eventID, host string, cap int) {
	t.Helper()
	resp := doReq(t, http.MethodPut,
		srvURL+"/v0/api4eventius/spaces/"+space+"/events/"+eventID, host, map[string]any{
			"capacity": cap,
		})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("setCapacity: expected 200, got %d", resp.StatusCode)
	}
	_ = resp.Body.Close()
}
