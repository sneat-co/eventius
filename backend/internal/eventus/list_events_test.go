package eventus_test

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"
	"time"
)

// createEventForList POSTs an event and returns its id, failing the test on a
// non-201 response. Used to seed the list-events tests.
func createEventForList(t *testing.T, srvURL, space, host, title string, start time.Time) string {
	t.Helper()
	resp := doReq(t, http.MethodPost, srvURL+"/api4eventus/spaces/"+space+"/events", host, map[string]any{
		"title":    title,
		"location": "somewhere",
		"start":    start.Format(time.RFC3339),
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("seed create %q: expected 201, got %d", title, resp.StatusCode)
	}
	return decodeEvent(t, resp)["id"].(string)
}

func decodeEventList(t *testing.T, resp *http.Response) []map[string]any {
	t.Helper()
	defer resp.Body.Close()
	var list []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
		t.Fatalf("decode list response: %v", err)
	}
	return list
}

// listEvents returns all events of the space ordered most-recent-first by start,
// asserting the count and the ordering by start descending.
func TestListEvents_ReturnsAllOrderedMostRecentFirst(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	srv, _ := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)

	// Seed three events with distinct start times, created out of order so the
	// ordering can't be an artefact of insertion order.
	startMid := time.Date(2026, 7, 10, 17, 0, 0, 0, time.UTC)
	startEarly := time.Date(2026, 7, 1, 9, 0, 0, 0, time.UTC)
	startLate := time.Date(2026, 7, 20, 19, 0, 0, 0, time.UTC)
	createEventForList(t, srv.URL, space, host, "Mid", startMid)
	createEventForList(t, srv.URL, space, host, "Early", startEarly)
	createEventForList(t, srv.URL, space, host, "Late", startLate)

	resp := doReq(t, http.MethodGet, srv.URL+"/api4eventus/spaces/"+space+"/events", host, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list: expected 200, got %d", resp.StatusCode)
	}
	list := decodeEventList(t, resp)
	if len(list) != 3 {
		t.Fatalf("expected 3 events, got %d: %#v", len(list), list)
	}

	wantTitles := []string{"Late", "Mid", "Early"} // most-recent-first by start
	for i, want := range wantTitles {
		if list[i]["title"] != want {
			t.Fatalf("position %d: expected title %q, got %v (full: %#v)", i, want, list[i]["title"], list)
		}
	}
	// Verify a representative field round-trips on the first (latest) item.
	if list[0]["spaceID"] != space {
		t.Fatalf("expected spaceID %q, got %v", space, list[0]["spaceID"])
	}
	gotStart, _ := time.Parse(time.RFC3339, list[0]["start"].(string))
	if !gotStart.Equal(startLate) {
		t.Fatalf("first item start %v, want %v", gotStart, startLate)
	}
}

// listEvents returns an empty JSON array (not null) when the space has no events.
func TestListEvents_EmptyIsArrayNotNull(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Now().UTC()}
	srv, _ := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)

	resp := doReq(t, http.MethodGet, srv.URL+"/api4eventus/spaces/"+space+"/events", host, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list: expected 200, got %d", resp.StatusCode)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	if got := string(raw); got != "[]\n" && got != "[]" {
		t.Fatalf("expected empty array, got %q", got)
	}
}

// listEvents does not return events that belong to a different space.
func TestListEvents_IsolatedBySpace(t *testing.T) {
	const host, spaceA, spaceB = "hostA", "spaceA", "spaceB"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	members := map[string]bool{host + "@" + spaceA: true, host + "@" + spaceB: true}
	srv, _ := newTestServer(t, members, clk)

	start := time.Date(2026, 7, 1, 17, 0, 0, 0, time.UTC)
	createEventForList(t, srv.URL, spaceA, host, "In A", start)
	createEventForList(t, srv.URL, spaceB, host, "In B 1", start)
	createEventForList(t, srv.URL, spaceB, host, "In B 2", start)

	resp := doReq(t, http.MethodGet, srv.URL+"/api4eventus/spaces/"+spaceA+"/events", host, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list: expected 200, got %d", resp.StatusCode)
	}
	list := decodeEventList(t, resp)
	if len(list) != 1 {
		t.Fatalf("expected 1 event in spaceA, got %d: %#v", len(list), list)
	}
	if list[0]["title"] != "In A" {
		t.Fatalf("expected only spaceA event, got %v", list[0]["title"])
	}
}

func TestListEvents_RejectsNonMember(t *testing.T) {
	const space = "spaceA"
	clk := &fixedClock{t: time.Now().UTC()}
	srv, _ := newTestServer(t, map[string]bool{}, clk) // nobody is a member

	resp := doReq(t, http.MethodGet, srv.URL+"/api4eventus/spaces/"+space+"/events", "stranger", nil)
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for non-member, got %d", resp.StatusCode)
	}
	resp.Body.Close()
}

func TestListEvents_RejectsUnauthenticated(t *testing.T) {
	const space = "spaceA"
	clk := &fixedClock{t: time.Now().UTC()}
	srv, _ := newTestServer(t, map[string]bool{}, clk)

	resp := doReq(t, http.MethodGet, srv.URL+"/api4eventus/spaces/"+space+"/events", "", nil)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 unauthenticated, got %d", resp.StatusCode)
	}
	resp.Body.Close()
}
