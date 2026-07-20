package eventius_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/sneat-co/sneat-go-core/sneatcoretesting"

	"github.com/sneat-co/eventius/backend/eventius"
)

// createInvitation adds a family invitation to the event and returns its id.
func createInvitation(t *testing.T, srvURL, space, eventID, host, familySpaceID string) string {
	t.Helper()
	resp := doReq(t, http.MethodPost,
		srvURL+"/v0/api4eventius/spaces/"+space+"/events/"+eventID+"/invitations", host, map[string]any{
			"inviteeType":   "family",
			"familySpaceID": familySpaceID,
		})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create invitation: expected 201, got %d", resp.StatusCode)
	}
	return decodeEvent(t, resp)["id"].(string)
}

// AC: per-invitee-link-and-qr-issued
//
// A host opens an invitation to the Smith Family; a unique RSVP link + matching
// (client-rendered) QR url are available, re-issuing returns the same token, and
// resolving the link identifies the responder as that invitation without listing
// any other invitee.
func TestIssueInviteeLink_UniqueAndIdempotent(t *testing.T) {
	const host, space, family = "hostA", "spaceA", "smith-family-space"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	srv, store := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)
	eventID := createEventForInvites(t, store, space, host)
	invID := createInvitation(t, srv.URL, space, eventID, host, family)

	linkURL := srv.URL + "/v0/api4eventius/spaces/" + space + "/events/" + eventID + "/invitations/" + invID + "/link"

	resp := doReq(t, http.MethodPost, linkURL, host, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("issue invitee link: expected 200, got %d", resp.StatusCode)
	}
	link := decodeEvent(t, resp)
	if link["kind"] != "invitee" {
		t.Fatalf("expected kind invitee, got %v", link["kind"])
	}
	token, _ := link["token"].(string)
	if token == "" {
		t.Fatalf("expected non-empty token, got %#v", link)
	}
	wantURL := testPublicBaseURL + "/r/" + token
	if link["url"] != wantURL {
		t.Fatalf("expected url %q, got %v", wantURL, link["url"])
	}

	// Re-issuing returns the SAME token (get-or-create).
	resp2 := doReq(t, http.MethodPost, linkURL, host, nil)
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("re-issue invitee link: expected 200, got %d", resp2.StatusCode)
	}
	if again := decodeEvent(t, resp2); again["token"] != token {
		t.Fatalf("re-issue returned different token: %v != %v", again["token"], token)
	}

	// Resolving identifies the responder as this invitation and lists no other invitee.
	rc := resolve(t, srv.URL, token)
	if rc["kind"] != "invitee" {
		t.Fatalf("resolve kind: expected invitee, got %v", rc["kind"])
	}
	if rc["invitationID"] != invID {
		t.Fatalf("resolve invitationID: expected %q, got %v", invID, rc["invitationID"])
	}
	if rc["open"] != true {
		t.Fatalf("active event should resolve open=true, got %v", rc["open"])
	}
	assertNoGuestList(t, rc)
}

func TestIssueInviteeLink_RejectsNonHost(t *testing.T) {
	const host, other, space, family = "hostA", "accountB", "spaceA", "smith-family-space"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	members := map[string]bool{host + "@" + space: true, other + "@" + space: true}
	srv, store := newTestServer(t, members, clk)
	eventID := createEventForInvites(t, store, space, host)
	invID := createInvitation(t, srv.URL, space, eventID, host, family)

	resp := doReq(t, http.MethodPost,
		srv.URL+"/v0/api4eventius/spaces/"+space+"/events/"+eventID+"/invitations/"+invID+"/link", other, nil)
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("non-host issue invitee link: expected 403, got %d", resp.StatusCode)
	}
	_ = resp.Body.Close()
}

func TestIssueInviteeLink_MissingInvitation(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	srv, store := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)
	eventID := createEventForInvites(t, store, space, host)

	resp := doReq(t, http.MethodPost,
		srv.URL+"/v0/api4eventius/spaces/"+space+"/events/"+eventID+"/invitations/nope/link", host, nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("missing invitation: expected 404, got %d", resp.StatusCode)
	}
	_ = resp.Body.Close()
}

// AC: open-link-issued-and-anonymous
//
// A host generates the open event link; an unknown recipient resolves it,
// reaches the RSVP form (gets context), the guest list is not shown, and the
// response is not pre-attributed to any known invitee (no invitationID).
func TestIssueOpenLink_AnonymousAndIdempotent(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	srv, store := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)
	eventID := createEventForInvites(t, store, space, host)

	openURL := srv.URL + "/v0/api4eventius/spaces/" + space + "/events/" + eventID + "/open-link"
	resp := doReq(t, http.MethodPost, openURL, host, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("issue open link: expected 200, got %d", resp.StatusCode)
	}
	link := decodeEvent(t, resp)
	if link["kind"] != "open" {
		t.Fatalf("expected kind open, got %v", link["kind"])
	}
	token, _ := link["token"].(string)
	if token == "" {
		t.Fatalf("expected non-empty token, got %#v", link)
	}

	// Single per event: re-issuing returns the SAME token.
	resp2 := doReq(t, http.MethodPost, openURL, host, nil)
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("re-issue open link: expected 200, got %d", resp2.StatusCode)
	}
	if again := decodeEvent(t, resp2); again["token"] != token {
		t.Fatalf("re-issue returned different open token: %v != %v", again["token"], token)
	}

	// An unknown recipient (no bearer) can resolve and reaches the form.
	rc := resolve(t, srv.URL, token)
	if rc["kind"] != "open" {
		t.Fatalf("resolve kind: expected open, got %v", rc["kind"])
	}
	// Not pre-attributed to any known invitee.
	if v, ok := rc["invitationID"]; ok && v != "" {
		t.Fatalf("open link must not carry an invitationID, got %v", v)
	}
	if rc["open"] != true {
		t.Fatalf("active event should resolve open=true, got %v", rc["open"])
	}
	assertNoGuestList(t, rc)
}

func TestIssueOpenLink_RejectsNonHost(t *testing.T) {
	const host, other, space = "hostA", "accountB", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	members := map[string]bool{host + "@" + space: true, other + "@" + space: true}
	srv, store := newTestServer(t, members, clk)
	eventID := createEventForInvites(t, store, space, host)

	resp := doReq(t, http.MethodPost,
		srv.URL+"/v0/api4eventius/spaces/"+space+"/events/"+eventID+"/open-link", other, nil)
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("non-host issue open link: expected 403, got %d", resp.StatusCode)
	}
	_ = resp.Body.Close()
}

func TestResolveToken_UnknownToken404(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	srv, _ := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)

	resp := doReq(t, http.MethodGet, srv.URL+"/v0/api4eventius/rsvp/does-not-exist", "", nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown token: expected 404, got %d", resp.StatusCode)
	}
	_ = resp.Body.Close()
}

// A cancelled event resolves with open=false so the form can stop accepting RSVPs.
func TestResolveToken_CancelledEventOpenFalse(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	srv, store := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)
	eventID := createEventForInvites(t, store, space, host)

	resp := doReq(t, http.MethodPost,
		srv.URL+"/v0/api4eventius/spaces/"+space+"/events/"+eventID+"/open-link", host, nil)
	token := decodeEvent(t, resp)["token"].(string)

	cancel := doReq(t, http.MethodPost,
		srv.URL+"/v0/api4eventius/spaces/"+space+"/events/"+eventID+"/cancel", host, nil)
	if cancel.StatusCode != http.StatusOK {
		t.Fatalf("cancel event: expected 200, got %d", cancel.StatusCode)
	}
	_ = cancel.Body.Close()
	rc := resolve(t, srv.URL, token)
	if rc["open"] != false {
		t.Fatalf("cancelled event should resolve open=false, got %v", rc["open"])
	}
}

// TestLinkStore_GetOrCreate_IdempotentAndResolveByToken proves the store mints
// one token per target, returns the same token on re-issue, resolves by token
// alone, and reports ErrLinkNotFound for an unknown token.
func TestLinkStore_GetOrCreate_IdempotentAndResolveByToken(t *testing.T) {
	const space, event, inv = "spaceA", "ev1", "i1"
	db := sneatcoretesting.NewMemoryDB()
	store := eventius.NewDalgoLinkStore(db)
	ctx := context.Background()

	l1, err := store.GetOrCreateInvitee(ctx, space, event, inv, "tokA")
	if err != nil {
		t.Fatalf("create invitee link: %v", err)
	}
	if l1.Token != "tokA" || l1.Kind != eventius.LinkInvitee || l1.InvitationID != inv {
		t.Fatalf("unexpected invitee link: %#v", l1)
	}
	// Re-issue with a different proposed token must keep the original.
	l1b, err := store.GetOrCreateInvitee(ctx, space, event, inv, "tokB")
	if err != nil {
		t.Fatalf("re-create invitee link: %v", err)
	}
	if l1b.Token != "tokA" {
		t.Fatalf("re-issue minted a new token: %q", l1b.Token)
	}

	open1, err := store.GetOrCreateOpen(ctx, space, event, "openA")
	if err != nil {
		t.Fatalf("create open link: %v", err)
	}
	if open1.Token != "openA" || open1.Kind != eventius.LinkOpen || open1.InvitationID != "" {
		t.Fatalf("unexpected open link: %#v", open1)
	}
	if open1b, err := store.GetOrCreateOpen(ctx, space, event, "openB"); err != nil {
		t.Fatalf("re-create open link: %v", err)
	} else if open1b.Token != "openA" {
		t.Fatalf("open re-issue minted a new token: %q", open1b.Token)
	}

	// Resolve by token alone.
	got, err := store.Resolve(ctx, "tokA")
	if err != nil {
		t.Fatalf("resolve tokA: %v", err)
	}
	if got.SpaceID != space || got.EventID != event || got.InvitationID != inv || got.Kind != eventius.LinkInvitee {
		t.Fatalf("resolve returned wrong link: %#v", got)
	}

	if _, err := store.Resolve(ctx, "ghost"); err != eventius.ErrLinkNotFound {
		t.Fatalf("resolve unknown: expected ErrLinkNotFound, got %v", err)
	}
}

// resolve GETs the public RSVP context for a token (no bearer) and decodes it.
func resolve(t *testing.T, srvURL, token string) map[string]any {
	t.Helper()
	resp := doReq(t, http.MethodGet, srvURL+"/v0/api4eventius/rsvp/"+token, "", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("resolve token: expected 200, got %d", resp.StatusCode)
	}
	return decodeEvent(t, resp)
}

// assertNoGuestList fails if the resolve payload exposes any other invitee or a
// guest list — the RsvpContext must only ever carry event display fields, the
// link kind, and (for invitee links) the bound invitationID.
func assertNoGuestList(t *testing.T, rc map[string]any) {
	t.Helper()
	allowed := map[string]bool{
		"eventTitle": true, "eventStart": true, "eventLocation": true,
		"open": true, "kind": true, "invitationID": true,
	}
	for k := range rc {
		if !allowed[k] {
			t.Fatalf("resolve payload leaked field %q: %#v", k, rc)
		}
	}
	for _, leaked := range []string{"invitations", "invitees", "guests", "guestList", "familySpaceID", "contactID"} {
		if _, ok := rc[leaked]; ok {
			t.Fatalf("resolve payload leaked %q: %#v", leaked, rc)
		}
	}
}
