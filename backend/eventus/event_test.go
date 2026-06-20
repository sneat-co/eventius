package eventus_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/dal-go/dalgo/adapters/dalgo2memory"

	"github.com/sneat-co/eventus/backend/eventus"
)

// testPublicBaseURL is the deterministic base used to build RSVP link URLs in
// tests, so link-url assertions don't depend on the production default.
const testPublicBaseURL = "https://test.eventus.example"

// --- test fakes for the auth/membership ports ---

// fakeMembership treats every (userID, spaceID) pair in members as a member.
type fakeMembership struct {
	members map[string]bool // key: userID+"@"+spaceID
}

func (m fakeMembership) IsMember(_ context.Context, userID, spaceID string) (bool, error) {
	return m.members[userID+"@"+spaceID], nil
}

// fakeIdentity maps a bearer token directly to a userID; empty token => no user.
type fakeIdentity struct{}

func (fakeIdentity) UserID(_ context.Context, token string) (string, bool) {
	if token == "" {
		return "", false
	}
	return token, true // token == userID, for test convenience
}

// fixedClock returns a deterministic time and supports advancing it.
type fixedClock struct{ t time.Time }

func (c *fixedClock) now() time.Time { return c.t }

func newTestServer(t *testing.T, members map[string]bool, clk *fixedClock) (*httptest.Server, eventus.EventStore) {
	t.Helper()
	srv, store, _ := newTestServerWithEnricher(t, members, clk)
	return srv, store
}

// newTestServerWithEnricher is newTestServer plus the spy GraphEnricher, so a
// test can assert whether (and how) RecordAttendance was called.
func newTestServerWithEnricher(t *testing.T, members map[string]bool, clk *fixedClock) (*httptest.Server, eventus.EventStore, *spyEnricher) {
	t.Helper()
	db := dalgo2memory.NewDB()
	store := eventus.NewDalgoStore(db)
	invitations := eventus.NewDalgoInvitationStore(db)
	slots := eventus.NewDalgoSlotStore(db)
	links := eventus.NewDalgoLinkStore(db)
	rsvps := eventus.NewDalgoRsvpStore(db)
	ids := newSeqIDGen()
	enricher := &spyEnricher{}
	happenings := &fakeHappeningCreator{ids: newSeqIDGen()}
	overlays := eventus.NewDalgoOverlayStore(db)
	h := eventus.NewHandler(store, invitations, slots, links, rsvps, fakeMembership{members: members}, fakeIdentity{}, enricher, happenings, overlays, clk.now, ids, testPublicBaseURL)
	mux := http.NewServeMux()
	h.Register(mux)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, store, enricher
}

// spyEnricher records each RecordAttendance call so tests can assert the
// account path enriches the graph and the anonymous path does not.
type spyEnricher struct {
	calls []attendanceCall
}

type attendanceCall struct {
	hostSpaceID     string
	eventID         string
	responderUserID string
}

func (s *spyEnricher) RecordAttendance(_ context.Context, hostSpaceID, eventID, responderUserID string) error {
	s.calls = append(s.calls, attendanceCall{hostSpaceID, eventID, responderUserID})
	return nil
}

// fakeHappeningCreator stands in for the host's calendarius-backed
// HappeningCreator: it records each spec it receives and returns a sequential
// happening id, without touching any store.
type fakeHappeningCreator struct {
	ids   eventus.IDGen
	calls []eventus.HappeningSpec
}

func (f *fakeHappeningCreator) CreateHappening(_ context.Context, _, _ string, spec eventus.HappeningSpec) (string, error) {
	f.calls = append(f.calls, spec)
	return f.ids(), nil
}

// newSeqIDGen yields ev1, ev2, ... so tests can address created events.
func newSeqIDGen() eventus.IDGen {
	n := 0
	return func() string {
		n++
		return "ev" + itoa(n)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

func doReq(t *testing.T, method, url, bearer string, body any) *http.Response {
	t.Helper()
	var rdr *bytes.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		rdr = bytes.NewReader(raw)
	} else {
		rdr = bytes.NewReader(nil)
	}
	req, err := http.NewRequest(method, url, rdr)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	return resp
}

func decodeEvent(t *testing.T, resp *http.Response) map[string]any {
	t.Helper()
	defer resp.Body.Close()
	var m map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&m); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	return m
}

// recordingOverlayStore records the last overlay Create so create-behaviour
// tests can assert what was written.
type recordingOverlayStore struct {
	n      int
	lastID string
	last   eventus.EventOverlay
}

func (s *recordingOverlayStore) Create(_ context.Context, happeningID string, o eventus.EventOverlay) error {
	s.n++
	s.lastID = happeningID
	s.last = o
	return nil
}

// AC: host-creates-event
//
// A signed-in host who is a member of a space creates an event with a name,
// date/time, location and (optional) duration. The backend creates the backing
// Calendarius happening via the HappeningCreator port and writes the eventus
// overlay keyed by the new happeningID; the response carries that id (the
// frontend reads the event itself Firestore-direct).
func TestCreateEvent_CreatesHappeningAndOverlay(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	db := dalgo2memory.NewDB()
	happenings := &fakeHappeningCreator{ids: func() string { return "hap-1" }}
	overlays := &recordingOverlayStore{}
	h := eventus.NewHandler(
		eventus.NewDalgoStore(db), eventus.NewDalgoInvitationStore(db), eventus.NewDalgoSlotStore(db),
		eventus.NewDalgoLinkStore(db), eventus.NewDalgoRsvpStore(db),
		fakeMembership{members: map[string]bool{host + "@" + space: true}}, fakeIdentity{}, &spyEnricher{},
		happenings, overlays, clk.now, newSeqIDGen(), testPublicBaseURL,
	)
	mux := http.NewServeMux()
	h.Register(mux)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	start := time.Date(2026, 7, 1, 17, 30, 0, 0, time.UTC)
	resp := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventus/spaces/"+space+"/events", host, map[string]any{
		"title":           "Sophie's 10th Birthday",
		"start":           start.Format(time.RFC3339),
		"location":        "123 Party Lane",
		"durationMinutes": 90,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create: expected 201, got %d", resp.StatusCode)
	}
	created := decodeEvent(t, resp)
	if created["id"] != "hap-1" {
		t.Fatalf("expected response id=hap-1 (the happeningID), got %v", created["id"])
	}

	// The backing happening was created with the entered timing/place + duration.
	if len(happenings.calls) != 1 {
		t.Fatalf("expected 1 happening create, got %d", len(happenings.calls))
	}
	spec := happenings.calls[0]
	if spec.Title != "Sophie's 10th Birthday" || spec.Location != "123 Party Lane" {
		t.Fatalf("happening spec wrong fields: %+v", spec)
	}
	if !spec.Start.Equal(start) {
		t.Fatalf("happening spec start %v != entered %v", spec.Start, start)
	}
	if spec.DurationMinutes != 90 {
		t.Fatalf("happening spec duration %d != 90", spec.DurationMinutes)
	}

	// The eventus overlay was written keyed by the new happeningID.
	if overlays.n != 1 || overlays.lastID != "hap-1" {
		t.Fatalf("overlay not created for hap-1: %+v", overlays)
	}
	if overlays.last.SpaceID != space || overlays.last.CreatedBy != host {
		t.Fatalf("overlay fields wrong: %+v", overlays.last)
	}
	if !overlays.last.CreatedAt.Equal(clk.now().UTC()) {
		t.Fatalf("overlay createdAt %v != %v", overlays.last.CreatedAt, clk.now().UTC())
	}
}

func TestCreateEvent_RejectsEmptyTitleOrLocation(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Now().UTC()}
	srv, _ := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)

	cases := []map[string]any{
		{"title": "", "location": "x", "start": time.Now().Format(time.RFC3339)},
		{"title": "x", "location": "", "start": time.Now().Format(time.RFC3339)},
	}
	for _, body := range cases {
		resp := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventus/spaces/"+space+"/events", host, body)
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("expected 400 for %#v, got %d", body, resp.StatusCode)
		}
		resp.Body.Close()
	}
}

func TestCreateEvent_RejectsNonMember(t *testing.T) {
	const space = "spaceA"
	clk := &fixedClock{t: time.Now().UTC()}
	srv, _ := newTestServer(t, map[string]bool{}, clk) // nobody is a member

	resp := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventus/spaces/"+space+"/events", "stranger", map[string]any{
		"title": "x", "location": "y", "start": time.Now().Format(time.RFC3339),
	})
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for non-member, got %d", resp.StatusCode)
	}
	resp.Body.Close()
}

func TestCreateEvent_RejectsUnauthenticated(t *testing.T) {
	const space = "spaceA"
	clk := &fixedClock{t: time.Now().UTC()}
	srv, _ := newTestServer(t, map[string]bool{}, clk)

	resp := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventus/spaces/"+space+"/events", "", map[string]any{
		"title": "x", "location": "y", "start": time.Now().Format(time.RFC3339),
	})
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 unauthenticated, got %d", resp.StatusCode)
	}
	resp.Body.Close()
}

// AC: only-host-edits
//
// Host A owns an event. A different signed-in account B cannot edit or cancel
// it: the operation is rejected (403) and the event is unchanged. Host A can
// edit the date/time and the updated value is persisted and returned.
func TestOnlyHostEdits(t *testing.T) {
	const hostA, accountB, space = "hostA", "accountB", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	members := map[string]bool{hostA + "@" + space: true, accountB + "@" + space: true}
	srv, store := newTestServer(t, members, clk)

	// Host A owns the event (seeded directly: the update/cancel/get handlers are
	// EventStore-backed; the create route now produces a happening+overlay).
	origStart := time.Date(2026, 7, 1, 17, 0, 0, 0, time.UTC)
	eventID := createEventForInvites(t, store, space, hostA)

	eventURL := srv.URL + "/v0/api4eventus/spaces/" + space + "/events/" + eventID

	// Account B attempts to EDIT -> 403, event unchanged.
	newStart := time.Date(2026, 8, 1, 19, 0, 0, 0, time.UTC)
	bEdit := doReq(t, http.MethodPut, eventURL, accountB, map[string]any{"start": newStart.Format(time.RFC3339)})
	if bEdit.StatusCode != http.StatusForbidden {
		t.Fatalf("B edit: expected 403, got %d", bEdit.StatusCode)
	}
	bEdit.Body.Close()

	if after, err := store.Get(context.Background(), space, eventID); err != nil {
		t.Fatalf("store.Get: %v", err)
	} else if !after.Start.Equal(origStart) {
		t.Fatalf("event changed after rejected edit: start=%v want %v", after.Start, origStart)
	}

	// Account B attempts to CANCEL -> 403, event unchanged (still active).
	bCancel := doReq(t, http.MethodPost, eventURL+"/cancel", accountB, nil)
	if bCancel.StatusCode != http.StatusForbidden {
		t.Fatalf("B cancel: expected 403, got %d", bCancel.StatusCode)
	}
	bCancel.Body.Close()

	if after, err := store.Get(context.Background(), space, eventID); err != nil {
		t.Fatalf("store.Get: %v", err)
	} else if after.Status != eventus.StatusActive {
		t.Fatalf("event cancelled by non-host: status=%v", after.Status)
	}

	// Host A edits the date/time -> persisted and returned.
	clk.t = clk.t.Add(time.Hour) // advance so updatedAt changes
	aEdit := doReq(t, http.MethodPut, eventURL, hostA, map[string]any{"start": newStart.Format(time.RFC3339)})
	if aEdit.StatusCode != http.StatusOK {
		t.Fatalf("A edit: expected 200, got %d", aEdit.StatusCode)
	}
	updated := decodeEvent(t, aEdit)
	gotStart, _ := time.Parse(time.RFC3339, updated["start"].(string))
	if !gotStart.Equal(newStart) {
		t.Fatalf("A edit returned start %v, want %v", gotStart, newStart)
	}

	if after, err := store.Get(context.Background(), space, eventID); err != nil {
		t.Fatalf("store.Get: %v", err)
	} else if !after.Start.Equal(newStart) {
		t.Fatalf("host edit not persisted: start=%v want %v", after.Start, newStart)
	}

	// Host A can cancel.
	aCancel := doReq(t, http.MethodPost, eventURL+"/cancel", hostA, nil)
	if aCancel.StatusCode != http.StatusOK {
		t.Fatalf("A cancel: expected 200, got %d", aCancel.StatusCode)
	}
	cancelled := decodeEvent(t, aCancel)
	if cancelled["status"] != "cancelled" {
		t.Fatalf("expected status cancelled, got %v", cancelled["status"])
	}
}

func TestGetEvent_NotFound(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Now().UTC()}
	srv, _ := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)

	resp := doReq(t, http.MethodGet, srv.URL+"/v0/api4eventus/spaces/"+space+"/events/missing", host, nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", resp.StatusCode)
	}
	resp.Body.Close()
}
