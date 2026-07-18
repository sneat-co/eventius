package eventius_test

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
		srvURL+"/v0/api4eventius/spaces/"+space+"/events/"+eventID+"/open-link", host, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("issue open link: expected 200, got %d", resp.StatusCode)
	}
	return decodeEvent(t, resp)["token"].(string)
}

// issueInviteeToken issues the per-invitee link for invitationID and returns its token.
func issueInviteeToken(t *testing.T, srvURL, space, eventID, invID, host string) string {
	t.Helper()
	resp := doReq(t, http.MethodPost,
		srvURL+"/v0/api4eventius/spaces/"+space+"/events/"+eventID+"/invitations/"+invID+"/link", host, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("issue invitee link: expected 200, got %d", resp.StatusCode)
	}
	return decodeEvent(t, resp)["token"].(string)
}

// listRsvps GETs the host RSVP list as a bearer-authenticated member.
func listRsvps(t *testing.T, srvURL, space, eventID, bearer string) *http.Response {
	t.Helper()
	return doReq(t, http.MethodGet,
		srvURL+"/v0/api4eventius/spaces/"+space+"/events/"+eventID+"/rsvps", bearer, nil)
}

func decodeRsvpList(t *testing.T, resp *http.Response) []map[string]any {
	t.Helper()
	defer func() { _ = resp.Body.Close() }()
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
	srv, store := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)
	eventID := createEventForInvites(t, store, space, host)
	invID := createInvitation(t, srv.URL, space, eventID, host, family)
	token := issueInviteeToken(t, srv.URL, space, eventID, invID, host)

	// Anonymous submit (no bearer) against the per-invitee token.
	resp := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/rsvp/"+token, "", map[string]any{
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
	srv, store := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)
	eventID := createEventForInvites(t, store, space, host)
	token := issueOpenToken(t, srv.URL, space, eventID, host)

	resp := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/rsvp/"+token, "", map[string]any{
		"status": "no", "adults": 3, "children": 2, "selfIdentifiedName": "Jordan Rivera",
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
	srv, store := newTestServer(t, members, clk)
	eventID := createEventForInvites(t, store, space, host)
	token := issueOpenToken(t, srv.URL, space, eventID, host)

	before := snapshotMembers(members)

	resp := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/rsvp/"+token, "", map[string]any{
		"status": "yes", "adults": 1, "children": 0, "selfIdentifiedName": "Jordan Rivera",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("anonymous submit: expected 201, got %d", resp.StatusCode)
	}
	created := decodeEvent(t, resp)
	if created["viaAccount"] != false {
		t.Fatalf("anonymous submit must have viaAccount=false, got %v", created["viaAccount"])
	}

	// The membership set is byte-for-byte unchanged: no responder was added and
	// no role granted. (eventius has no join-space path; attend-not-join holds.)
	if !sameMembers(before, members) {
		t.Fatalf("submit mutated the space membership set: before=%v after=%v", before, members)
	}
}

// A bearer-authenticated submit records the RSVP as an account submission.
func TestSubmitRsvp_BearerSetsViaAccountTrue(t *testing.T) {
	const host, space, guest = "hostA", "spaceA", "guestAccount"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	// guest is deliberately NOT a member of the space.
	srv, store := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)
	eventID := createEventForInvites(t, store, space, host)
	token := issueOpenToken(t, srv.URL, space, eventID, host)

	resp := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/rsvp/"+token, guest, map[string]any{
		"status": "yes", "adults": 1, "children": 0, "selfIdentifiedName": "Jordan Rivera",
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

	resp := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/rsvp/does-not-exist", "", map[string]any{
		"status": "yes", "adults": 1, "children": 0,
	})
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown token: expected 404, got %d", resp.StatusCode)
	}
	_ = resp.Body.Close()
}

func TestSubmitRsvp_CancelledEventClosed(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	srv, store := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)
	eventID := createEventForInvites(t, store, space, host)
	token := issueOpenToken(t, srv.URL, space, eventID, host)

	cancel := doReq(t, http.MethodPost,
		srv.URL+"/v0/api4eventius/spaces/"+space+"/events/"+eventID+"/cancel", host, nil)
	if cancel.StatusCode != http.StatusOK {
		t.Fatalf("cancel event: expected 200, got %d", cancel.StatusCode)
	}
	_ = cancel.Body.Close()
	resp := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/rsvp/"+token, "", map[string]any{
		"status": "yes", "adults": 1, "children": 0,
	})
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("submit to cancelled event: expected 409, got %d", resp.StatusCode)
	}
	_ = resp.Body.Close()
}

func TestListRsvps_RequiresMembership(t *testing.T) {
	const host, stranger, space = "hostA", "stranger", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	srv, store := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)
	eventID := createEventForInvites(t, store, space, host)

	// Non-member -> 403.
	resp := listRsvps(t, srv.URL, space, eventID, stranger)
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("non-member list rsvps: expected 403, got %d", resp.StatusCode)
	}
	_ = resp.Body.Close()
	// Unauthenticated -> 401.
	respUnauth := listRsvps(t, srv.URL, space, eventID, "")
	if respUnauth.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauthenticated list rsvps: expected 401, got %d", respUnauth.StatusCode)
	}
	_ = respUnauth.Body.Close()
}

// updateRsvp PUTs a new body against an existing RSVP via the token.
func updateRsvp(t *testing.T, srvURL, token, rsvpID, bearer string, body map[string]any) *http.Response {
	t.Helper()
	return doReq(t, http.MethodPut, srvURL+"/v0/api4eventius/rsvp/"+token+"/"+rsvpID, bearer, body)
}

// AC: attribution-by-link-type
//
// A per-invitee submit auto-attributes the RSVP to the token's invitationID and
// any self-identified name is ignored.
func TestSubmitRsvp_PerInviteeAttributesToInvitation(t *testing.T) {
	const host, space, family = "hostA", "spaceA", "smith-family-space"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	srv, store := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)
	eventID := createEventForInvites(t, store, space, host)
	invID := createInvitation(t, srv.URL, space, eventID, host, family)
	token := issueInviteeToken(t, srv.URL, space, eventID, invID, host)

	resp := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/rsvp/"+token, "", map[string]any{
		"status": "yes", "adults": 1, "children": 0,
		// A self-identified name on a per-invitee token MUST be ignored.
		"selfIdentifiedName": "Should Be Ignored",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("per-invitee submit: expected 201, got %d", resp.StatusCode)
	}
	created := decodeEvent(t, resp)
	if created["invitationID"] != invID {
		t.Fatalf("per-invitee RSVP should carry invitationID %q, got %v", invID, created["invitationID"])
	}
	if _, ok := created["selfIdentifiedName"]; ok {
		t.Fatalf("per-invitee RSVP must not record a self-identified name: %#v", created)
	}
}

// AC: attribution-by-link-type
//
// An open-link submit WITHOUT selfIdentifiedName is rejected (400); WITH a name
// it records the name and leaves invitationID empty.
func TestSubmitRsvp_OpenLinkRequiresSelfIdentifiedName(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	srv, store := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)
	eventID := createEventForInvites(t, store, space, host)
	token := issueOpenToken(t, srv.URL, space, eventID, host)

	// Missing name -> 400.
	missing := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/rsvp/"+token, "", map[string]any{
		"status": "yes", "adults": 1, "children": 0,
	})
	if missing.StatusCode != http.StatusBadRequest {
		t.Fatalf("open submit without name: expected 400, got %d", missing.StatusCode)
	}
	_ = missing.Body.Close()
	// Blank name -> 400.
	blank := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/rsvp/"+token, "", map[string]any{
		"status": "yes", "adults": 1, "children": 0, "selfIdentifiedName": "  ",
	})
	if blank.StatusCode != http.StatusBadRequest {
		t.Fatalf("open submit with blank name: expected 400, got %d", blank.StatusCode)
	}
	_ = blank.Body.Close()
	// With a name -> 201, recorded, invitationID empty.
	resp := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/rsvp/"+token, "", map[string]any{
		"status": "yes", "adults": 2, "children": 0,
		"selfIdentifiedName": "Jordan Rivera", "selfIdentifiedFamilyName": "Rivera",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("open submit with name: expected 201, got %d", resp.StatusCode)
	}
	created := decodeEvent(t, resp)
	if created["selfIdentifiedName"] != "Jordan Rivera" {
		t.Fatalf("open RSVP must record self-identified name, got %v", created["selfIdentifiedName"])
	}
	if _, ok := created["invitationID"]; ok {
		t.Fatalf("open RSVP must have empty invitationID: %#v", created)
	}

	// Host sees the open-link response attributed by name.
	list := decodeRsvpList(t, listRsvps(t, srv.URL, space, eventID, host))
	if len(list) != 1 || list[0]["selfIdentifiedName"] != "Jordan Rivera" {
		t.Fatalf("host list must surface the self-identified responder: %#v", list)
	}
}

// AC: rsvp-can-be-changed
//
// An invitee who RSVP'd "yes" re-submits "no" through the SAME per-invitee
// token; the host list shows ONE RSVP (keyed by invitation) now status "no" —
// the prior "yes" no longer counts.
func TestSubmitRsvp_PerInviteeResubmitReplacesYesWithNo(t *testing.T) {
	const host, space, family = "hostA", "spaceA", "smith-family-space"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	srv, store := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)
	eventID := createEventForInvites(t, store, space, host)
	invID := createInvitation(t, srv.URL, space, eventID, host, family)
	token := issueInviteeToken(t, srv.URL, space, eventID, invID, host)

	// First: yes with a headcount.
	first := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/rsvp/"+token, "", map[string]any{
		"status": "yes", "adults": 3, "children": 1,
	})
	if first.StatusCode != http.StatusCreated {
		t.Fatalf("first submit: expected 201, got %d", first.StatusCode)
	}
	_ = first.Body.Close()
	// Re-submit: no.
	second := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/rsvp/"+token, "", map[string]any{
		"status": "no", "adults": 3, "children": 1,
	})
	if second.StatusCode != http.StatusCreated {
		t.Fatalf("re-submit: expected 201, got %d", second.StatusCode)
	}
	_ = second.Body.Close()
	// Host sees exactly ONE RSVP for the invitation, now "no" with zero headcount.
	list := decodeRsvpList(t, listRsvps(t, srv.URL, space, eventID, host))
	if len(list) != 1 {
		t.Fatalf("re-submit must replace, not duplicate; got %d rsvps: %#v", len(list), list)
	}
	got := list[0]
	if got["invitationID"] != invID {
		t.Fatalf("surviving RSVP should be keyed to the invitation, got %#v", got)
	}
	if got["status"] != "no" || got["adults"] != float64(0) || got["children"] != float64(0) {
		t.Fatalf("the prior yes must no longer count; current RSVP: %#v", got)
	}
}

// AC: rsvp-can-be-changed
//
// updateRsvp replaces an open-link response while the event is open, applying
// the no→zero-headcount rule and preserving the self-identified attribution.
func TestUpdateRsvp_ReplacesOpenLinkResponseWhileOpen(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	srv, store := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)
	eventID := createEventForInvites(t, store, space, host)
	token := issueOpenToken(t, srv.URL, space, eventID, host)

	created := decodeEvent(t, doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/rsvp/"+token, "", map[string]any{
		"status": "yes", "adults": 2, "children": 1, "selfIdentifiedName": "Jordan Rivera",
	}))
	rsvpID := created["id"].(string)

	resp := updateRsvp(t, srv.URL, token, rsvpID, "", map[string]any{
		"status": "no", "adults": 2, "children": 1,
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("updateRsvp: expected 200, got %d", resp.StatusCode)
	}
	updated := decodeEvent(t, resp)
	if updated["status"] != "no" || updated["adults"] != float64(0) || updated["children"] != float64(0) {
		t.Fatalf("update must apply no→zero headcount: %#v", updated)
	}
	if updated["selfIdentifiedName"] != "Jordan Rivera" {
		t.Fatalf("update must preserve self-identified attribution, got %v", updated["selfIdentifiedName"])
	}

	// Host sees the single, updated RSVP.
	list := decodeRsvpList(t, listRsvps(t, srv.URL, space, eventID, host))
	if len(list) != 1 || list[0]["status"] != "no" {
		t.Fatalf("host list must show the updated response: %#v", list)
	}
}

// AC: rsvp-can-be-changed
//
// updateRsvp on a cancelled event is rejected with 409.
func TestUpdateRsvp_CancelledEvent409(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	srv, store := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)
	eventID := createEventForInvites(t, store, space, host)
	token := issueOpenToken(t, srv.URL, space, eventID, host)

	created := decodeEvent(t, doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/rsvp/"+token, "", map[string]any{
		"status": "yes", "adults": 1, "children": 0, "selfIdentifiedName": "Jordan Rivera",
	}))
	rsvpID := created["id"].(string)

	cancel := doReq(t, http.MethodPost,
		srv.URL+"/v0/api4eventius/spaces/"+space+"/events/"+eventID+"/cancel", host, nil)
	if cancel.StatusCode != http.StatusOK {
		t.Fatalf("cancel event: expected 200, got %d", cancel.StatusCode)
	}
	_ = cancel.Body.Close()
	resp := updateRsvp(t, srv.URL, token, rsvpID, "", map[string]any{
		"status": "no", "adults": 0, "children": 0,
	})
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("update on cancelled event: expected 409, got %d", resp.StatusCode)
	}
	_ = resp.Body.Close()
}

// AC: rsvp-can-be-changed
//
// updateRsvp targeting an unknown rsvpID for the token's event returns 404.
func TestUpdateRsvp_UnknownRsvpID404(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	srv, store := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)
	eventID := createEventForInvites(t, store, space, host)
	token := issueOpenToken(t, srv.URL, space, eventID, host)

	resp := updateRsvp(t, srv.URL, token, "no-such-rsvp", "", map[string]any{
		"status": "no", "adults": 0, "children": 0,
	})
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("update unknown rsvpID: expected 404, got %d", resp.StatusCode)
	}
	_ = resp.Body.Close()
}

// Plan-time decision (c): an open-link responder re-POSTing with the SAME
// self-identified name (case/whitespace-insensitive) via the SAME token updates
// their single record rather than duplicating; a DIFFERENT name is a distinct
// responder.
func TestSubmitRsvp_OpenLinkResubmitSameNameUpdatesNotDuplicates(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	srv, store := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)
	eventID := createEventForInvites(t, store, space, host)
	token := issueOpenToken(t, srv.URL, space, eventID, host)

	// Jordan RSVPs yes (2 adults).
	first := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/rsvp/"+token, "", map[string]any{
		"status": "yes", "adults": 2, "children": 0, "selfIdentifiedName": "Jordan Rivera",
	})
	if first.StatusCode != http.StatusCreated {
		t.Fatalf("first open submit: expected 201, got %d", first.StatusCode)
	}
	firstID := decodeEvent(t, first)["id"].(string)

	// Same Jordan, re-POST with different casing/whitespace, now no.
	second := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/rsvp/"+token, "", map[string]any{
		"status": "no", "adults": 5, "children": 5, "selfIdentifiedName": "  jordan   RIVERA ",
	})
	if second.StatusCode != http.StatusCreated {
		t.Fatalf("re-submit open: expected 201, got %d", second.StatusCode)
	}
	if secondID := decodeEvent(t, second)["id"].(string); secondID != firstID {
		t.Fatalf("same-name re-submit must reuse the id: first=%q second=%q", firstID, secondID)
	}

	// A different person on the same link is a separate record.
	other := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/rsvp/"+token, "", map[string]any{
		"status": "yes", "adults": 1, "children": 0, "selfIdentifiedName": "Sam Lee",
	})
	if other.StatusCode != http.StatusCreated {
		t.Fatalf("other open submit: expected 201, got %d", other.StatusCode)
	}
	_ = other.Body.Close()
	// Host sees exactly TWO responders: Jordan (updated to no, zero headcount) and Sam.
	list := decodeRsvpList(t, listRsvps(t, srv.URL, space, eventID, host))
	if len(list) != 2 {
		t.Fatalf("expected 2 rsvps (Jordan updated + Sam), got %d: %#v", len(list), list)
	}
	var jordan map[string]any
	for _, rec := range list {
		if rec["selfIdentifiedName"] == "  jordan   RIVERA " || rec["id"] == firstID {
			jordan = rec
		}
	}
	if jordan == nil {
		t.Fatalf("Jordan's record not found: %#v", list)
	}
	if jordan["status"] != "no" || jordan["adults"] != float64(0) || jordan["children"] != float64(0) {
		t.Fatalf("Jordan's re-submit must overwrite to no/zero headcount: %#v", jordan)
	}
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
