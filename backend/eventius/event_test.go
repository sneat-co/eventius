package eventius_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/sneat-co/sneat-go-core/sneatcoretesting"

	"github.com/sneat-co/eventius/backend/eventius"
)

// testPublicBaseURL is the deterministic base used to build RSVP link URLs in
// tests, so link-url assertions don't depend on the production default.
const testPublicBaseURL = "https://test.eventius.example"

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

func newTestServer(t *testing.T, members map[string]bool, clk *fixedClock) (*httptest.Server, eventius.EventStore) {
	t.Helper()
	srv, store, _, _ := newTestServerWithHappenings(t, members, clk)
	return srv, store
}

// newTestServerWithEnricher is newTestServer plus the spy GraphEnricher, so a
// test can assert whether (and how) RecordAttendance was called.
func newTestServerWithEnricher(t *testing.T, members map[string]bool, clk *fixedClock) (*httptest.Server, eventius.EventStore, *spyEnricher) {
	t.Helper()
	srv, store, enricher, _ := newTestServerWithHappenings(t, members, clk)
	return srv, store, enricher
}

// newTestServerWithHappenings is newTestServer plus both the spy GraphEnricher
// and the spy HappeningCreator, so a test can assert the create path carries the
// vertical/label onto the happening spec.
func newTestServerWithHappenings(t *testing.T, members map[string]bool, clk *fixedClock) (*httptest.Server, eventius.EventStore, *spyEnricher, *fakeHappeningCreator) {
	t.Helper()
	db := sneatcoretesting.NewMemoryDB()
	store := eventius.NewDalgoStore(db)
	invitations := eventius.NewDalgoInvitationStore(db)
	slots := eventius.NewDalgoSlotStore(db)
	links := eventius.NewDalgoLinkStore(db)
	rsvps := eventius.NewDalgoRsvpStore(db)
	ids := newSeqIDGen()
	enricher := &spyEnricher{}
	happenings := &fakeHappeningCreator{ids: newSeqIDGen()}
	h := eventius.NewHandler(store, invitations, slots, links, rsvps, fakeMembership{members: members}, fakeIdentity{}, enricher, happenings, clk.now, ids, testPublicBaseURL)
	mux := http.NewServeMux()
	h.Register(mux)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, store, enricher, happenings
}

// spyEnricher records each RecordAttendance call so tests can assert the
// account path enriches the graph and the anonymous path does not.
type spyEnricher struct {
	calls []attendanceCall
}

type attendanceCall struct {
	hostSpaceID      string
	eventID          string
	responderUserID  string
	answer           eventius.RsvpStatus
	guestDisplayName string
}

func (s *spyEnricher) RecordAttendance(_ context.Context, req eventius.RecordAttendanceRequest) error {
	s.calls = append(s.calls, attendanceCall{req.HostSpaceID, req.EventID, req.ResponderUserID, req.Answer, req.GuestDisplayName})
	return nil
}

// fakeHappeningCreator stands in for the host's calendarius-backed
// HappeningCreator: it records each spec it receives and returns a sequential
// happening id, without touching any store.
type fakeHappeningCreator struct {
	ids   eventius.IDGen
	calls []eventius.HappeningSpec
}

func (f *fakeHappeningCreator) CreateHappening(_ context.Context, _, _ string, spec eventius.HappeningSpec) (string, error) {
	f.calls = append(f.calls, spec)
	return f.ids(), nil
}

// newSeqIDGen yields ev1, ev2, ... so tests can address created events.
func newSeqIDGen() eventius.IDGen {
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
	defer func() { _ = resp.Body.Close() }()
	var m map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&m); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	return m
}

// AC: host-creates-event
//
// A signed-in host who is a member of a space creates an event with a name,
// date/time, location and (optional) duration. The backend creates the backing
// Calendarius happening via the HappeningCreator port (which marks it
// HappeningKind "event"); the response carries the new happeningID (the
// frontend reads the event itself Firestore-direct). There is no separate
// overlay document — an eventius event IS a happening of kind "event".
func TestCreateEvent_CreatesHappening(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	db := sneatcoretesting.NewMemoryDB()
	happenings := &fakeHappeningCreator{ids: func() string { return "hap-1" }}
	h := eventius.NewHandler(
		eventius.NewDalgoStore(db), eventius.NewDalgoInvitationStore(db), eventius.NewDalgoSlotStore(db),
		eventius.NewDalgoLinkStore(db), eventius.NewDalgoRsvpStore(db),
		fakeMembership{members: map[string]bool{host + "@" + space: true}}, fakeIdentity{}, &spyEnricher{},
		happenings, clk.now, newSeqIDGen(), testPublicBaseURL,
	)
	mux := http.NewServeMux()
	h.Register(mux)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	start := time.Date(2026, 7, 1, 17, 30, 0, 0, time.UTC)
	resp := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/spaces/"+space+"/events", host, map[string]any{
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
		resp := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/spaces/"+space+"/events", host, body)
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("expected 400 for %#v, got %d", body, resp.StatusCode)
		}
		_ = resp.Body.Close()
	}
}

func TestCreateEvent_RejectsNonMember(t *testing.T) {
	const space = "spaceA"
	clk := &fixedClock{t: time.Now().UTC()}
	srv, _ := newTestServer(t, map[string]bool{}, clk) // nobody is a member

	resp := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/spaces/"+space+"/events", "stranger", map[string]any{
		"title": "x", "location": "y", "start": time.Now().Format(time.RFC3339),
	})
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for non-member, got %d", resp.StatusCode)
	}
	_ = resp.Body.Close()
}

func TestCreateEvent_RejectsUnauthenticated(t *testing.T) {
	const space = "spaceA"
	clk := &fixedClock{t: time.Now().UTC()}
	srv, _ := newTestServer(t, map[string]bool{}, clk)

	resp := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/spaces/"+space+"/events", "", map[string]any{
		"title": "x", "location": "y", "start": time.Now().Format(time.RFC3339),
	})
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 unauthenticated, got %d", resp.StatusCode)
	}
	_ = resp.Body.Close()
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

	eventURL := srv.URL + "/v0/api4eventius/spaces/" + space + "/events/" + eventID

	// Account B attempts to EDIT -> 403, event unchanged.
	newStart := time.Date(2026, 8, 1, 19, 0, 0, 0, time.UTC)
	bEdit := doReq(t, http.MethodPut, eventURL, accountB, map[string]any{"start": newStart.Format(time.RFC3339)})
	if bEdit.StatusCode != http.StatusForbidden {
		t.Fatalf("B edit: expected 403, got %d", bEdit.StatusCode)
	}
	_ = bEdit.Body.Close()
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
	_ = bCancel.Body.Close()
	if after, err := store.Get(context.Background(), space, eventID); err != nil {
		t.Fatalf("store.Get: %v", err)
	} else if after.Status != eventius.StatusActive {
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

	resp := doReq(t, http.MethodGet, srv.URL+"/v0/api4eventius/spaces/"+space+"/events/missing", host, nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", resp.StatusCode)
	}
	_ = resp.Body.Close()
}
