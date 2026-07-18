package eventius_test

import (
	"net/http"
	"testing"
	"time"
)

// AC: anonymous-and-account-rsvp
//
// For the same event, an account responder (valid bearer) and an anonymous
// responder (no bearer) both have their RSVPs captured with the same fields,
// but only the account submit adds a host↔responder attendance edge via the
// GraphEnricher — proving graph enrichment on the account path, none on the
// anonymous path, capture-parity across both, and (structurally) attend-not-join.
func TestSubmitRsvp_AccountEnrichesGraphAnonymousDoesNot(t *testing.T) {
	const host, space, guest = "hostA", "spaceA", "guestAccount"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	// guest is deliberately NOT a member of the space; an attendance edge is a
	// graph relationship, never membership.
	members := map[string]bool{host + "@" + space: true}
	srv, store, enricher := newTestServerWithEnricher(t, members, clk)
	eventID := createEventForInvites(t, store, space, host)
	token := issueOpenToken(t, srv.URL, space, eventID, host)

	before := snapshotMembers(members)

	// Identical RSVP body submitted by both responders (capture-parity).
	body := map[string]any{
		"status": "yes", "adults": 2, "children": 1,
		"dietary": "nut allergy", "comment": "Can't wait!",
		"selfIdentifiedName": "Jordan Rivera",
	}

	// Account submit (valid bearer => responder userID = guest).
	acct := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/rsvp/"+token, guest, body)
	if acct.StatusCode != http.StatusCreated {
		t.Fatalf("account submit: expected 201, got %d", acct.StatusCode)
	}
	acctRsvp := decodeEvent(t, acct)
	if acctRsvp["viaAccount"] != true {
		t.Fatalf("account submit must have viaAccount=true, got %v", acctRsvp["viaAccount"])
	}

	// Anonymous submit (no bearer) against the same token/event.
	anon := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/rsvp/"+token, "", body)
	if anon.StatusCode != http.StatusCreated {
		t.Fatalf("anonymous submit: expected 201, got %d", anon.StatusCode)
	}
	anonRsvp := decodeEvent(t, anon)
	if anonRsvp["viaAccount"] != false {
		t.Fatalf("anonymous submit must have viaAccount=false, got %v", anonRsvp["viaAccount"])
	}

	// Capture-parity: both RSVPs carry the same submitted fields.
	for _, f := range []string{"status", "adults", "children", "dietary", "comment", "selfIdentifiedName"} {
		if acctRsvp[f] != anonRsvp[f] {
			t.Fatalf("capture mismatch for %q: account=%v anonymous=%v", f, acctRsvp[f], anonRsvp[f])
		}
	}

	// The account path enriches the graph exactly once, with the host space id,
	// event id, and the responder's userID; the anonymous path does NOT enrich.
	if len(enricher.calls) != 1 {
		t.Fatalf("expected exactly 1 attendance edge (account path only), got %d: %#v", len(enricher.calls), enricher.calls)
	}
	got := enricher.calls[0]
	if got.hostSpaceID != space || got.eventID != eventID || got.responderUserID != guest {
		t.Fatalf("attendance edge has wrong args: got %#v, want {hostSpaceID:%q eventID:%q responderUserID:%q}",
			got, space, eventID, guest)
	}
	// The RSVP answer + open-link self-identified display name must reach the
	// enricher so the host can be alerted with them.
	if string(got.answer) != "yes" {
		t.Fatalf("attendance edge carried wrong answer: got %q, want %q", got.answer, "yes")
	}
	if got.guestDisplayName != "Jordan Rivera" {
		t.Fatalf("attendance edge carried wrong guest display name: got %q, want %q", got.guestDisplayName, "Jordan Rivera")
	}

	// attend-not-join: neither path mutated the space membership set.
	if !sameMembers(before, members) {
		t.Fatalf("submit mutated the space membership set: before=%v after=%v", before, members)
	}
}

// AC: anonymous-and-account-rsvp
//
// Isolated proof that an anonymous submit (no bearer) records NO attendance
// edge — the enricher is never called on the anonymous path.
func TestSubmitRsvp_AnonymousDoesNotEnrichGraph(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	srv, store, enricher := newTestServerWithEnricher(t, map[string]bool{host + "@" + space: true}, clk)
	eventID := createEventForInvites(t, store, space, host)
	token := issueOpenToken(t, srv.URL, space, eventID, host)

	resp := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/rsvp/"+token, "", map[string]any{
		"status": "yes", "adults": 1, "children": 0, "selfIdentifiedName": "Jordan Rivera",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("anonymous submit: expected 201, got %d", resp.StatusCode)
	}
	_ = resp.Body.Close()
	if len(enricher.calls) != 0 {
		t.Fatalf("anonymous submit must not record an attendance edge, got %#v", enricher.calls)
	}
}
