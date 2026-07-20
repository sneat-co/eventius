package eventius_test

import (
	"context"
	"encoding/json"
	"net/http"
	"sort"
	"testing"
	"time"

	"github.com/sneat-co/sneat-go-core/sneatcoretesting"

	"github.com/sneat-co/eventius/backend/eventius"
)

// newInvitationStore returns an InvitationStore backed by a fresh in-memory DB.
func newInvitationStore(t *testing.T) (eventius.InvitationStore, eventius.EventStore) {
	t.Helper()
	db := sneatcoretesting.NewMemoryDB()
	return eventius.NewDalgoInvitationStore(db), eventius.NewDalgoStore(db)
}

// seedEventSeq yields unique ids for directly-seeded events.
var seedEventSeq int

// createEventForInvites seeds an event owned by host in space directly into the
// EventStore and returns its id. It seeds the store rather than going through
// the create route because that route now produces a Calendarius happening plus
// an eventius overlay (read Firestore-direct) — it no longer writes the legacy
// EventStore Event that these EventStore-backed handlers still load. Seeding
// lets the (now-obsolete) invitation/slot/link/rsvp handler tests exercise their
// logic against an existing event.
func createEventForInvites(t *testing.T, store eventius.EventStore, space, host string) string {
	t.Helper()
	seedEventSeq++
	id := "evt" + itoa(seedEventSeq)
	now := time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)
	e := eventius.Event{
		ID:        id,
		SpaceID:   space,
		Title:     "Sophie's 10th Birthday",
		Location:  "123 Party Lane",
		Start:     time.Date(2026, 7, 1, 17, 0, 0, 0, time.UTC),
		Status:    eventius.StatusActive,
		CreatedAt: now,
		UpdatedAt: now,
		CreatedBy: host,
	}
	if err := store.Create(context.Background(), e); err != nil {
		t.Fatalf("seed event: %v", err)
	}
	return id
}

func decodeInvitations(t *testing.T, resp *http.Response) []map[string]any {
	t.Helper()
	defer func() { _ = resp.Body.Close() }()
	var out []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode invitations: %v", err)
	}
	return out
}

// AC: invite-family-from-contacts
//
// A host with the "Smith Family" existing as a family space invites them to an
// event by reference; an invitation referencing the family's space id is
// recorded against the event without the host typing any name or contact
// detail. A person invitee is recorded by contact id the same way.
func TestAddInvitee_FamilyAndPerson_PersistedByReference(t *testing.T) {
	const host, space, family = "hostA", "spaceA", "smith-family-space"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	srv, store := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)
	eventID := createEventForInvites(t, store, space, host)
	invURL := srv.URL + "/v0/api4eventius/spaces/" + space + "/events/" + eventID + "/invitations"

	// Invite the Smith Family by space id only.
	famResp := doReq(t, http.MethodPost, invURL, host, map[string]any{
		"inviteeType":   "family",
		"familySpaceID": family,
	})
	if famResp.StatusCode != http.StatusCreated {
		t.Fatalf("add family invitee: expected 201, got %d", famResp.StatusCode)
	}
	fam := decodeEvent(t, famResp)
	if fam["inviteeType"] != "family" {
		t.Fatalf("expected inviteeType family, got %v", fam["inviteeType"])
	}
	if fam["familySpaceID"] != family {
		t.Fatalf("expected familySpaceID %q, got %v", family, fam["familySpaceID"])
	}
	if _, ok := fam["contactID"]; ok {
		t.Fatalf("family invitation must not carry contactID: %#v", fam)
	}
	if fam["id"] == "" || fam["id"] == nil {
		t.Fatalf("expected non-empty invitation id")
	}
	// No name / contact detail is ever stored or returned.
	for _, leaked := range []string{"name", "title", "email", "phone"} {
		if _, ok := fam[leaked]; ok {
			t.Fatalf("invitation leaked %q: %#v", leaked, fam)
		}
	}

	// Invite a person by contact id only.
	const contact = "bob-contact-id"
	perResp := doReq(t, http.MethodPost, invURL, host, map[string]any{
		"inviteeType": "person",
		"contactID":   contact,
	})
	if perResp.StatusCode != http.StatusCreated {
		t.Fatalf("add person invitee: expected 201, got %d", perResp.StatusCode)
	}
	per := decodeEvent(t, perResp)
	if per["inviteeType"] != "person" || per["contactID"] != contact {
		t.Fatalf("person invitation wrong fields: %#v", per)
	}
	if _, ok := per["familySpaceID"]; ok {
		t.Fatalf("person invitation must not carry familySpaceID: %#v", per)
	}

	// Both are recorded against the event and listable.
	listResp := doReq(t, http.MethodGet, invURL, host, nil)
	if listResp.StatusCode != http.StatusOK {
		t.Fatalf("list: expected 200, got %d", listResp.StatusCode)
	}
	list := decodeInvitations(t, listResp)
	if len(list) != 2 {
		t.Fatalf("expected 2 invitations, got %d: %#v", len(list), list)
	}
	refs := []string{}
	for _, inv := range list {
		switch inv["inviteeType"] {
		case "family":
			refs = append(refs, "family:"+inv["familySpaceID"].(string))
		case "person":
			refs = append(refs, "person:"+inv["contactID"].(string))
		default:
			t.Fatalf("unexpected inviteeType: %#v", inv)
		}
	}
	sort.Strings(refs)
	want := []string{"family:" + family, "person:" + contact}
	if refs[0] != want[0] || refs[1] != want[1] {
		t.Fatalf("listed refs %v, want %v", refs, want)
	}
}

func TestAddInvitee_RejectsNonHost(t *testing.T) {
	const host, other, space = "hostA", "accountB", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	members := map[string]bool{host + "@" + space: true, other + "@" + space: true}
	srv, store := newTestServer(t, members, clk)
	eventID := createEventForInvites(t, store, space, host)
	invURL := srv.URL + "/v0/api4eventius/spaces/" + space + "/events/" + eventID + "/invitations"

	resp := doReq(t, http.MethodPost, invURL, other, map[string]any{
		"inviteeType":   "family",
		"familySpaceID": "smith-family-space",
	})
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("non-host add: expected 403, got %d", resp.StatusCode)
	}
	_ = resp.Body.Close()
	// And nothing was recorded.
	listResp := doReq(t, http.MethodGet, invURL, host, nil)
	if listResp.StatusCode != http.StatusOK {
		t.Fatalf("list: expected 200, got %d", listResp.StatusCode)
	}
	if list := decodeInvitations(t, listResp); len(list) != 0 {
		t.Fatalf("expected 0 invitations after rejected add, got %d", len(list))
	}
}

func TestAddInvitee_MissingEvent(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	srv, _ := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)

	resp := doReq(t, http.MethodPost,
		srv.URL+"/v0/api4eventius/spaces/"+space+"/events/missing/invitations", host, map[string]any{
			"inviteeType": "family", "familySpaceID": "x",
		})
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("missing event: expected 404, got %d", resp.StatusCode)
	}
	_ = resp.Body.Close()
}

func TestAddInvitee_RejectsInvalidRefs(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	srv, store := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)
	eventID := createEventForInvites(t, store, space, host)
	invURL := srv.URL + "/v0/api4eventius/spaces/" + space + "/events/" + eventID + "/invitations"

	cases := []map[string]any{
		{"inviteeType": "family"},                                         // missing familySpaceID
		{"inviteeType": "family", "contactID": "c"},                       // family with contactID
		{"inviteeType": "family", "familySpaceID": "f", "contactID": "c"}, // both set
		{"inviteeType": "person"},                                         // missing contactID
		{"inviteeType": "person", "familySpaceID": "f"},                   // person with familySpaceID
		{"inviteeType": "bogus", "familySpaceID": "f"},                    // unknown type
		{"familySpaceID": "f"},                                            // missing inviteeType
	}
	for _, body := range cases {
		resp := doReq(t, http.MethodPost, invURL, host, body)
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("expected 400 for %#v, got %d", body, resp.StatusCode)
		}
		_ = resp.Body.Close()
	}

	// Nothing recorded.
	listResp := doReq(t, http.MethodGet, invURL, host, nil)
	if list := decodeInvitations(t, listResp); len(list) != 0 {
		t.Fatalf("expected 0 invitations after rejected adds, got %d", len(list))
	}
}

func TestListInvitations_RejectsNonMember(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	srv, store := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)
	eventID := createEventForInvites(t, store, space, host)
	invURL := srv.URL + "/v0/api4eventius/spaces/" + space + "/events/" + eventID + "/invitations"

	resp := doReq(t, http.MethodGet, invURL, "stranger", nil)
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("non-member list: expected 403, got %d", resp.StatusCode)
	}
	_ = resp.Body.Close()
}

// TestInvitationStore_PersistsAtEventChildKey proves the store persists each
// invitation as a child of the event and lists them back by reference only.
func TestInvitationStore_PersistsAtEventChildKey(t *testing.T) {
	const space, event = "spaceA", "ev1"
	store, _ := newInvitationStore(t)
	ctx := context.Background()

	fam := eventius.Invitation{ID: "i1", InviteeType: eventius.InviteeFamily, FamilySpaceID: "smith-family-space", CreatedAt: time.Now().UTC()}
	per := eventius.Invitation{ID: "i2", InviteeType: eventius.InviteePerson, ContactID: "bob-contact-id", CreatedAt: time.Now().UTC()}
	if err := store.Create(ctx, space, event, fam); err != nil {
		t.Fatalf("create family invitation: %v", err)
	}
	if err := store.Create(ctx, space, event, per); err != nil {
		t.Fatalf("create person invitation: %v", err)
	}

	got, err := store.ListByEvent(ctx, space, event)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2, got %d", len(got))
	}

	// A different event must not see these invitations.
	if other, err := store.ListByEvent(ctx, space, "ev-other"); err != nil {
		t.Fatalf("list other: %v", err)
	} else if len(other) != 0 {
		t.Fatalf("expected 0 for other event, got %d", len(other))
	}
}
