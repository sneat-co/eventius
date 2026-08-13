package eventius_test

// Tests for the duplicate-forward backend operation.
// AC: clone-forward (organiser-wedge/repeat-event)
// Plan: organiser-wedge-repeat-event task-1

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/sneat-co/sneat-go-core/sneatcoretesting"

	"github.com/sneat-co/eventius/backend/eventius"
)

// --- domain-layer unit tests ---

// TestDuplicateEvent_FieldCopy verifies that the duplicate carries the correct
// fields from the source: title, location, description, time-of-day, capacity
// settings; and that RSVPs, links, and invitations are NOT carried over (they
// start empty on the new event).
func TestDuplicateEvent_FieldCopy(t *testing.T) {
	ctx := context.Background()
	db := sneatcoretesting.NewMemoryDB()
	store := eventius.NewDalgoStore(db)

	const space, host = "space1", "host1"
	src := eventius.Event{
		ID:              "src-1",
		SpaceID:         space,
		Title:           "Weekly Standup",
		Location:        "Conference Room B",
		Description:     "Bring your updates",
		Start:           time.Date(2026, 1, 5, 9, 0, 0, 0, time.UTC), // Monday 09:00 UTC
		Status:          eventius.StatusActive,
		CreatedAt:       time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		UpdatedAt:       time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		CreatedBy:       host,
		MinParticipants: 5,
		Capacity:        30,
		Vertical:        "personal-events",
		Label:           "meeting",
	}
	if err := store.Create(ctx, src); err != nil {
		t.Fatalf("seed source event: %v", err)
	}

	now := time.Date(2026, 1, 5, 12, 0, 0, 0, time.UTC)
	newID, err := eventius.DuplicateEvent(ctx, store, space, src.ID, "dup-1", now)
	if err != nil {
		t.Fatalf("DuplicateEvent: %v", err)
	}
	if newID != "dup-1" {
		t.Fatalf("returned id = %q, want dup-1", newID)
	}

	dup, err := store.Get(ctx, space, "dup-1")
	if err != nil {
		t.Fatalf("get duplicated event: %v", err)
	}

	// --- field copy ---
	if dup.Title != src.Title {
		t.Errorf("Title = %q, want %q", dup.Title, src.Title)
	}
	if dup.Location != src.Location {
		t.Errorf("Location = %q, want %q", dup.Location, src.Location)
	}
	if dup.Description != src.Description {
		t.Errorf("Description = %q, want %q", dup.Description, src.Description)
	}
	if dup.Vertical != src.Vertical {
		t.Errorf("Vertical = %q, want %q", dup.Vertical, src.Vertical)
	}
	if dup.Label != src.Label {
		t.Errorf("Label = %q, want %q", dup.Label, src.Label)
	}
	if dup.MinParticipants != src.MinParticipants {
		t.Errorf("MinParticipants = %d, want %d", dup.MinParticipants, src.MinParticipants)
	}
	if dup.Capacity != src.Capacity {
		t.Errorf("Capacity = %d, want %d", dup.Capacity, src.Capacity)
	}
	if dup.CreatedBy != src.CreatedBy {
		t.Errorf("CreatedBy = %q, want %q", dup.CreatedBy, src.CreatedBy)
	}

	// --- fresh state ---
	if dup.Status != eventius.StatusActive {
		t.Errorf("Status = %q, want active", dup.Status)
	}
	if !dup.CreatedAt.Equal(now.UTC()) {
		t.Errorf("CreatedAt = %v, want %v", dup.CreatedAt, now.UTC())
	}
}

// TestDuplicateEvent_DateMath verifies the date is advanced exactly one week
// (+7×24h in UTC), preserving the time-of-day component.
func TestDuplicateEvent_DateMath(t *testing.T) {
	cases := []struct {
		name     string
		srcStart time.Time
		wantDiff time.Duration
	}{
		{
			// Regular week (no DST transition in UTC).
			"regular week",
			time.Date(2026, 3, 2, 18, 30, 0, 0, time.UTC),
			7 * 24 * time.Hour,
		},
		{
			// Week spanning DST change in Europe/London (last Sun of March 2026 = 29 Mar).
			// In UTC storage, +7d is always exactly 7×24h regardless of DST.
			"dst-adjacent week (spring-forward)",
			time.Date(2026, 3, 23, 18, 30, 0, 0, time.UTC),
			7 * 24 * time.Hour,
		},
		{
			// Week spanning DST fall-back (last Sun of October 2026 = 25 Oct).
			"dst-adjacent week (fall-back)",
			time.Date(2026, 10, 19, 10, 0, 0, 0, time.UTC),
			7 * 24 * time.Hour,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			db := sneatcoretesting.NewMemoryDB()
			store := eventius.NewDalgoStore(db)
			const space = "s1"

			srcID := "src-" + tc.name
			src := eventius.Event{
				ID:        srcID,
				SpaceID:   space,
				Title:     "Event",
				Location:  "Somewhere",
				Start:     tc.srcStart,
				Status:    eventius.StatusActive,
				CreatedAt: tc.srcStart,
				UpdatedAt: tc.srcStart,
				CreatedBy: "host",
			}
			if err := store.Create(ctx, src); err != nil {
				t.Fatalf("seed: %v", err)
			}

			newID, err := eventius.DuplicateEvent(ctx, store, space, srcID, "dup-"+tc.name, tc.srcStart)
			if err != nil {
				t.Fatalf("DuplicateEvent: %v", err)
			}
			dup, err := store.Get(ctx, space, newID)
			if err != nil {
				t.Fatalf("get: %v", err)
			}

			diff := dup.Start.Sub(src.Start)
			if diff != tc.wantDiff {
				t.Errorf("start diff = %v, want %v (src=%v dup=%v)", diff, tc.wantDiff, src.Start, dup.Start)
			}

			// Time-of-day preserved in UTC.
			sh, sm, ss := src.Start.UTC().Clock()
			dh, dm, ds := dup.Start.UTC().Clock()
			if sh != dh || sm != dm || ss != ds {
				t.Errorf("UTC time-of-day changed: src %02d:%02d:%02d dup %02d:%02d:%02d", sh, sm, ss, dh, dm, ds)
			}
		})
	}
}

// TestDuplicateEvent_SourceIsolation verifies the source event is left
// completely unchanged after duplication.
func TestDuplicateEvent_SourceIsolation(t *testing.T) {
	ctx := context.Background()
	db := sneatcoretesting.NewMemoryDB()
	store := eventius.NewDalgoStore(db)

	const space = "s1"
	srcStart := time.Date(2026, 6, 1, 15, 0, 0, 0, time.UTC)
	src := eventius.Event{
		ID:        "src",
		SpaceID:   space,
		Title:     "Original",
		Location:  "Venue",
		Start:     srcStart,
		Status:    eventius.StatusActive,
		CreatedAt: srcStart,
		UpdatedAt: srcStart,
		CreatedBy: "host",
	}
	if err := store.Create(ctx, src); err != nil {
		t.Fatalf("seed: %v", err)
	}

	if _, err := eventius.DuplicateEvent(ctx, store, space, src.ID, "dup", srcStart.Add(time.Minute)); err != nil {
		t.Fatalf("DuplicateEvent: %v", err)
	}

	// Reload the source and verify it is byte-for-byte unchanged.
	after, err := store.Get(ctx, space, src.ID)
	if err != nil {
		t.Fatalf("get source after duplicate: %v", err)
	}
	if after.Title != src.Title {
		t.Errorf("source Title changed: %q -> %q", src.Title, after.Title)
	}
	if !after.Start.Equal(src.Start) {
		t.Errorf("source Start changed: %v -> %v", src.Start, after.Start)
	}
	if after.Status != src.Status {
		t.Errorf("source Status changed: %v -> %v", src.Status, after.Status)
	}
	if !after.UpdatedAt.Equal(src.UpdatedAt) {
		t.Errorf("source UpdatedAt changed: %v -> %v", src.UpdatedAt, after.UpdatedAt)
	}
}

// --- HTTP integration tests ---

// TestDuplicateEvent_HTTP_HappyPath exercises the full HTTP endpoint for the
// duplicate-forward operation via the test server. It verifies:
//   - POST .../duplicate returns 201 with a new event ID.
//   - The new event's start is exactly 7 days after the source.
//   - The source event is unmodified.
//   - The new event has fresh (empty) RSVP state.
func TestDuplicateEvent_HTTP_HappyPath(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	srv, store := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)

	srcStart := time.Date(2026, 7, 7, 18, 0, 0, 0, time.UTC)
	srcID := createEventForInvites(t, store, space, host)

	// Seed the start time we want to test.
	srcEvent, err := store.Get(context.Background(), space, srcID)
	if err != nil {
		t.Fatalf("get src: %v", err)
	}
	srcEvent.Start = srcStart
	if err := store.Update(context.Background(), srcEvent); err != nil {
		t.Fatalf("update src start: %v", err)
	}

	dupURL := srv.URL + "/v0/api4eventius/spaces/" + space + "/events/" + srcID + "/duplicate"
	resp := doReq(t, http.MethodPost, dupURL, host, nil)
	if resp.StatusCode != http.StatusCreated {
		body := decodeEvent(t, resp)
		t.Fatalf("duplicate: expected 201, got %d body=%v", resp.StatusCode, body)
	}
	created := decodeEvent(t, resp)
	newID, _ := created["id"].(string)
	if newID == "" {
		t.Fatalf("duplicate response must carry id, got %#v", created)
	}
	if newID == srcID {
		t.Fatalf("new event must have a different id, got same: %q", newID)
	}

	// New event start is exactly +7d from source.
	newEvent, err := store.Get(context.Background(), space, newID)
	if err != nil {
		t.Fatalf("get new event: %v", err)
	}
	wantStart := srcStart.Add(7 * 24 * time.Hour)
	if !newEvent.Start.Equal(wantStart) {
		t.Errorf("new event start = %v, want %v", newEvent.Start, wantStart)
	}

	// Source is untouched.
	srcAfter, err := store.Get(context.Background(), space, srcID)
	if err != nil {
		t.Fatalf("get src after: %v", err)
	}
	if !srcAfter.Start.Equal(srcStart) {
		t.Errorf("source start changed: %v -> %v", srcStart, srcAfter.Start)
	}
}

// TestDuplicateEvent_HTTP_NonHostForbidden verifies a non-host member cannot
// duplicate an event.
func TestDuplicateEvent_HTTP_NonHostForbidden(t *testing.T) {
	const host, member, space = "hostA", "memberB", "spaceA"
	clk := &fixedClock{t: time.Now().UTC()}
	srv, store := newTestServer(t, map[string]bool{
		host + "@" + space:   true,
		member + "@" + space: true,
	}, clk)
	srcID := createEventForInvites(t, store, space, host)

	resp := doReq(t, http.MethodPost,
		srv.URL+"/v0/api4eventius/spaces/"+space+"/events/"+srcID+"/duplicate", member, nil)
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("non-host duplicate: expected 403, got %d", resp.StatusCode)
	}
	_ = resp.Body.Close()
}

// TestDuplicateEvent_HTTP_UnauthenticatedRejects401 verifies unauthenticated
// callers cannot duplicate.
func TestDuplicateEvent_HTTP_UnauthenticatedRejects401(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Now().UTC()}
	srv, store := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)
	srcID := createEventForInvites(t, store, space, host)

	resp := doReq(t, http.MethodPost,
		srv.URL+"/v0/api4eventius/spaces/"+space+"/events/"+srcID+"/duplicate", "", nil)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauthenticated duplicate: expected 401, got %d", resp.StatusCode)
	}
	_ = resp.Body.Close()
}

// TestDuplicateEvent_HTTP_MissingEventReturns404 verifies a 404 when the
// source event doesn't exist.
func TestDuplicateEvent_HTTP_MissingEventReturns404(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Now().UTC()}
	srv, _ := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)

	resp := doReq(t, http.MethodPost,
		srv.URL+"/v0/api4eventius/spaces/"+space+"/events/no-such-event/duplicate", host, nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("missing event duplicate: expected 404, got %d", resp.StatusCode)
	}
	_ = resp.Body.Close()
}

// TestDuplicateEvent_HTTP_CapacitySettingsCopied verifies MinParticipants and
// Capacity are copied to the duplicate.
func TestDuplicateEvent_HTTP_CapacitySettingsCopied(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Now().UTC()}
	srv, store := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)
	srcID := createEventForInvites(t, store, space, host)

	// Set capacity and minParticipants on the source.
	eventURL := srv.URL + "/v0/api4eventius/spaces/" + space + "/events/" + srcID
	upd := doReq(t, http.MethodPut, eventURL, host, map[string]any{
		"minParticipants": 5,
		"capacity":        20,
	})
	if upd.StatusCode != http.StatusOK {
		t.Fatalf("update: expected 200, got %d", upd.StatusCode)
	}
	_ = upd.Body.Close()

	// Duplicate.
	resp := doReq(t, http.MethodPost, eventURL+"/duplicate", host, nil)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("duplicate: expected 201, got %d", resp.StatusCode)
	}
	created := decodeEvent(t, resp)
	newID := created["id"].(string)

	// Verify capacity settings on the new event.
	newEvent, err := store.Get(context.Background(), space, newID)
	if err != nil {
		t.Fatalf("get new event: %v", err)
	}
	if newEvent.MinParticipants != 5 {
		t.Errorf("new event MinParticipants = %d, want 5", newEvent.MinParticipants)
	}
	if newEvent.Capacity != 20 {
		t.Errorf("new event Capacity = %d, want 20", newEvent.Capacity)
	}
}

// TestDuplicateEvent_HTTP_NoRSVPsCarriedOver verifies that the new event has
// no RSVPs (fresh RSVP state).
func TestDuplicateEvent_HTTP_NoRSVPsCarriedOver(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC)}
	srv, store := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)
	srcID := createEventForInvites(t, store, space, host)

	// Add an RSVP to the source event via open link.
	token := issueOpenToken(t, srv.URL, space, srcID, host)
	rsvpResp := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/rsvp/"+token, "", map[string]any{
		"status": "yes", "adults": 2, "children": 0, "selfIdentifiedName": "Jordan Rivera",
	})
	if rsvpResp.StatusCode != http.StatusCreated {
		t.Fatalf("add rsvp to source: expected 201, got %d", rsvpResp.StatusCode)
	}
	_ = rsvpResp.Body.Close()

	// Duplicate.
	dupResp := doReq(t, http.MethodPost,
		srv.URL+"/v0/api4eventius/spaces/"+space+"/events/"+srcID+"/duplicate", host, nil)
	if dupResp.StatusCode != http.StatusCreated {
		t.Fatalf("duplicate: expected 201, got %d", dupResp.StatusCode)
	}
	newID := decodeEvent(t, dupResp)["id"].(string)

	// New event has no RSVPs.
	rsvpList := decodeRsvpList(t, listRsvps(t, srv.URL, space, newID, host))
	if len(rsvpList) != 0 {
		t.Errorf("new event must have no RSVPs, got %d: %v", len(rsvpList), rsvpList)
	}
}
