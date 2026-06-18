package eventus_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

// issueOpenToken issues the event's open link and returns its token.
func issueOpenToken(t *testing.T, srvURL, space, eventID, host string) string {
	t.Helper()
	resp := doReq(t, http.MethodPost,
		srvURL+"/api4eventus/spaces/"+space+"/events/"+eventID+"/open-link", host, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("issue open link: expected 200, got %d", resp.StatusCode)
	}
	return decodeEvent(t, resp)["token"].(string)
}

// issueInviteeToken issues the per-invitee link for invitationID and returns its token.
func issueInviteeToken(t *testing.T, srvURL, space, eventID, invID, host string) string {
	t.Helper()
	resp := doReq(t, http.MethodPost,
		srvURL+"/api4eventus/spaces/"+space+"/events/"+eventID+"/invitations/"+invID+"/link", host, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("issue invitee link: expected 200, got %d", resp.StatusCode)
	}
	return decodeEvent(t, resp)["token"].(string)
}

// listRsvps GETs the host RSVP list as a bearer-authenticated member.
func listRsvps(t *testing.T, srvURL, space, eventID, bearer string) *http.Response {
	t.Helper()
	return doReq(t, http.MethodGet,
		srvURL+"/api4eventus/spaces/"+space+"/events/"+eventID+"/rsvps", bearer, nil)
}

func decodeRsvpList(t *testing.T, resp *http.Response) []map[string]any {
	t.Helper()
	defer resp.Body.Close()
	var list []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
		t.Fatalf("decode rsvp list: %v", err)
	}
	return list
}

// AC: rsvp-full-fields-captured
//
// An invitee submits status "yes" with 2 adults, 1 child, a dietary note and a
// comment; the RSVP is persisted exactly and is visible to the host via the
// list endpoint.
func TestSubmitRsvp_FullFieldsCapturedAndVisibleToHost(t *testing.T) {
	const host, space, family = "hostA", "spaceA", "smith-family-space"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	srv, _ := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)
	eventID := createEventForInvites(t, srv.URL, space, host)
	invID := createInvitation(t, srv.URL, space, eventID, host, family)
	token := issueInviteeToken(t, srv.URL, space, eventID, invID, host)

	// Anonymous submit (no bearer) against the per-invitee token.
	resp := doReq(t, http.MethodPost, srv.URL+"/api4eventus/rsvp/"+token, "", map[string]any{
		"status": "yes", "adults": 2, "children": 1,
		"dietary": "nut allergy", "comment": "Can't wait!",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("submit rsvp: expected 201, got %d", resp.StatusCode)
	}
	created := decodeEvent(t, resp)
	if created["status"] != "yes" || created["adults"] != float64(2) || created["children"] != float64(1) {
		t.Fatalf("submit returned wrong headcount/status: %#v", created)
	}
	if created["dietary"] != "nut allergy" || created["comment"] != "Can't wait!" {
		t.Fatalf("submit dropped dietary/comment: %#v", created)
	}
	if created["invitationID"] != invID {
		t.Fatalf("invitee RSVP should carry invitationID %q, got %v", invID, created["invitationID"])
	}

	// Host sees the persisted RSVP with the exact fields.
	list := decodeRsvpList(t, listRsvps(t, srv.URL, space, eventID, host))
	if len(list) != 1 {
		t.Fatalf("expected 1 rsvp visible to host, got %d: %#v", len(list), list)
	}
	got := list[0]
	if got["status"] != "yes" || got["adults"] != float64(2) || got["children"] != float64(1) ||
		got["dietary"] != "nut allergy" || got["comment"] != "Can't wait!" {
		t.Fatalf("host list shows wrong fields: %#v", got)
	}
}

// AC: no-rsvp-zeroes-headcount
//
// A "no" submission with a positive adults/children body persists status=no
// with adults=0 and children=0, so the host headcount excludes this responder.
func TestSubmitRsvp_NoForcesHeadcountZero(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	srv, _ := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)
	eventID := createEventForInvites(t, srv.URL, space, host)
	token := issueOpenToken(t, srv.URL, space, eventID, host)

	resp := doReq(t, http.MethodPost, srv.URL+"/api4eventus/rsvp/"+token, "", map[string]any{
		"status": "no", "adults": 3, "children": 2,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("submit rsvp: expected 201, got %d", resp.StatusCode)
	}
	created := decodeEvent(t, resp)
	if created["status"] != "no" {
		t.Fatalf("expected status no, got %v", created["status"])
	}
	if created["adults"] != float64(0) || created["children"] != float64(0) {
		t.Fatalf("no-status must zero headcount, got adults=%v children=%v", created["adults"], created["children"])
	}

	// Host headcount totals exclude this responder (all zero).
	list := decodeRsvpList(t, listRsvps(t, srv.URL, space, eventID, host))
	if len(list) != 1 || list[0]["adults"] != float64(0) || list[0]["children"] != float64(0) {
		t.Fatalf("persisted no-RSVP must record zero headcount: %#v", list)
	}
}

// AC: rsvp-does-not-join-space
//
// An anonymous submit succeeds with viaAccount=false AND does not add the
// responder to the space: the membership set passed to the handler is unchanged
// after submit. This is the attend-not-join guarantee, proven structurally.
func TestSubmitRsvp_AnonymousDoesNotJoinSpace(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	members := map[string]bool{host + "@" + space: true}
	srv, _ := newTestServer(t, members, clk)
	eventID := createEventForInvites(t, srv.URL, space, host)
	token := issueOpenToken(t, srv.URL, space, eventID, host)

	before := snapshotMembers(members)

	resp := doReq(t, http.MethodPost, srv.URL+"/api4eventus/rsvp/"+token, "", map[string]any{
		"status": "yes", "adults": 1, "children": 0,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("anonymous submit: expected 201, got %d", resp.StatusCode)
	}
	created := decodeEvent(t, resp)
	if created["viaAccount"] != false {
		t.Fatalf("anonymous submit must have viaAccount=false, got %v", created["viaAccount"])
	}

	// The membership set is byte-for-byte unchanged: no responder was added and
	// no role granted. (eventus has no join-space path; attend-not-join holds.)
	if !sameMembers(before, members) {
		t.Fatalf("submit mutated the space membership set: before=%v after=%v", before, members)
	}
}

// A bearer-authenticated submit records the RSVP as an account submission.
func TestSubmitRsvp_BearerSetsViaAccountTrue(t *testing.T) {
	const host, space, guest = "hostA", "spaceA", "guestAccount"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	// guest is deliberately NOT a member of the space.
	srv, _ := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)
	eventID := createEventForInvites(t, srv.URL, space, host)
	token := issueOpenToken(t, srv.URL, space, eventID, host)

	resp := doReq(t, http.MethodPost, srv.URL+"/api4eventus/rsvp/"+token, guest, map[string]any{
		"status": "yes", "adults": 1, "children": 0,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("bearer submit: expected 201, got %d", resp.StatusCode)
	}
	if created := decodeEvent(t, resp); created["viaAccount"] != true {
		t.Fatalf("bearer submit must have viaAccount=true, got %v", created["viaAccount"])
	}
}

func TestSubmitRsvp_UnknownToken404(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	srv, _ := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)

	resp := doReq(t, http.MethodPost, srv.URL+"/api4eventus/rsvp/does-not-exist", "", map[string]any{
		"status": "yes", "adults": 1, "children": 0,
	})
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown token: expected 404, got %d", resp.StatusCode)
	}
	resp.Body.Close()
}

func TestSubmitRsvp_CancelledEventClosed(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	srv, _ := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)
	eventID := createEventForInvites(t, srv.URL, space, host)
	token := issueOpenToken(t, srv.URL, space, eventID, host)

	cancel := doReq(t, http.MethodPost,
		srv.URL+"/api4eventus/spaces/"+space+"/events/"+eventID+"/cancel", host, nil)
	if cancel.StatusCode != http.StatusOK {
		t.Fatalf("cancel event: expected 200, got %d", cancel.StatusCode)
	}
	cancel.Body.Close()

	resp := doReq(t, http.MethodPost, srv.URL+"/api4eventus/rsvp/"+token, "", map[string]any{
		"status": "yes", "adults": 1, "children": 0,
	})
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("submit to cancelled event: expected 409, got %d", resp.StatusCode)
	}
	resp.Body.Close()
}

func TestListRsvps_RequiresMembership(t *testing.T) {
	const host, stranger, space = "hostA", "stranger", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	srv, _ := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)
	eventID := createEventForInvites(t, srv.URL, space, host)

	// Non-member -> 403.
	resp := listRsvps(t, srv.URL, space, eventID, stranger)
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("non-member list rsvps: expected 403, got %d", resp.StatusCode)
	}
	resp.Body.Close()

	// Unauthenticated -> 401.
	respUnauth := listRsvps(t, srv.URL, space, eventID, "")
	if respUnauth.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauthenticated list rsvps: expected 401, got %d", respUnauth.StatusCode)
	}
	respUnauth.Body.Close()
}

func snapshotMembers(m map[string]bool) map[string]bool {
	cp := make(map[string]bool, len(m))
	for k, v := range m {
		cp[k] = v
	}
	return cp
}

func sameMembers(a, b map[string]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}
