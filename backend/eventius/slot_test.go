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

// newSlotStore returns a SlotStore backed by a fresh in-memory DB.
func newSlotStore(t *testing.T) eventius.SlotStore {
	t.Helper()
	return eventius.NewDalgoSlotStore(sneatcoretesting.NewMemoryDB())
}

func decodeSlot(t *testing.T, resp *http.Response) map[string]any {
	t.Helper()
	defer func() { _ = resp.Body.Close() }()
	var m map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&m); err != nil {
		t.Fatalf("decode slot: %v", err)
	}
	return m
}

func decodeSlots(t *testing.T, resp *http.Response) []map[string]any {
	t.Helper()
	defer func() { _ = resp.Body.Close() }()
	var out []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode slots: %v", err)
	}
	return out
}

// AC: host-defines-slots
//
// The host adds bring-along slots "Drinks" and "Cake"; both are persisted on the
// event and visible to responders as open (no claimant).
func TestDefineSlots_PersistedAndOpen(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	srv, store := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)
	eventID := createEventForInvites(t, store, space, host)
	slotsURL := srv.URL + "/v0/api4eventius/spaces/" + space + "/events/" + eventID + "/slots"

	for _, label := range []string{"Drinks", "Cake"} {
		resp := doReq(t, http.MethodPost, slotsURL, host, map[string]any{"label": label})
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("define %q: expected 201, got %d", label, resp.StatusCode)
		}
		slot := decodeSlot(t, resp)
		if slot["label"] != label {
			t.Fatalf("expected label %q, got %v", label, slot["label"])
		}
		if _, claimed := slot["claimedBy"]; claimed {
			t.Fatalf("newly defined slot must be open, got %#v", slot)
		}
		if slot["id"] == "" || slot["id"] == nil {
			t.Fatalf("expected non-empty slot id")
		}
	}

	// Both visible to responders as open.
	listResp := doReq(t, http.MethodGet, slotsURL, host, nil)
	if listResp.StatusCode != http.StatusOK {
		t.Fatalf("list: expected 200, got %d", listResp.StatusCode)
	}
	list := decodeSlots(t, listResp)
	if len(list) != 2 {
		t.Fatalf("expected 2 slots, got %d: %#v", len(list), list)
	}
	labels := []string{}
	for _, s := range list {
		labels = append(labels, s["label"].(string))
		if _, claimed := s["claimedBy"]; claimed {
			t.Fatalf("slot %v should be open: %#v", s["label"], s)
		}
	}
	sort.Strings(labels)
	if labels[0] != "Cake" || labels[1] != "Drinks" {
		t.Fatalf("listed labels %v, want [Cake Drinks]", labels)
	}
}

func TestDefineSlot_RejectsNonHost(t *testing.T) {
	const host, other, space = "hostA", "accountB", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	members := map[string]bool{host + "@" + space: true, other + "@" + space: true}
	srv, store := newTestServer(t, members, clk)
	eventID := createEventForInvites(t, store, space, host)
	slotsURL := srv.URL + "/v0/api4eventius/spaces/" + space + "/events/" + eventID + "/slots"

	resp := doReq(t, http.MethodPost, slotsURL, other, map[string]any{"label": "Drinks"})
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("non-host define: expected 403, got %d", resp.StatusCode)
	}
	_ = resp.Body.Close()
	// Nothing recorded.
	listResp := doReq(t, http.MethodGet, slotsURL, host, nil)
	if list := decodeSlots(t, listResp); len(list) != 0 {
		t.Fatalf("expected 0 slots after rejected define, got %d", len(list))
	}
}

// AC: claim-prevents-duplicates
//
// Claiming an open "Drinks" slot sets claimedBy {ref,label}; a second claim on
// the same slot is rejected with 409 and the first claimant is unchanged;
// releasing by the claiming ref returns "Drinks" to open.
func TestClaimSlot_PreventsDuplicatesAndReleaseReopens(t *testing.T) {
	const host, space = "hostA", "spaceA"
	const smith, smithLabel = "smith-family-space", "Smith Family"
	const jones, jonesLabel = "jones-family-space", "Jones Family"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	members := map[string]bool{host + "@" + space: true}
	srv, store := newTestServer(t, members, clk)
	eventID := createEventForInvites(t, store, space, host)
	slotsURL := srv.URL + "/v0/api4eventius/spaces/" + space + "/events/" + eventID + "/slots"

	// Host defines "Drinks".
	defResp := doReq(t, http.MethodPost, slotsURL, host, map[string]any{"label": "Drinks"})
	if defResp.StatusCode != http.StatusCreated {
		t.Fatalf("define: expected 201, got %d", defResp.StatusCode)
	}
	slotID := decodeSlot(t, defResp)["id"].(string)
	claimURL := slotsURL + "/" + slotID + "/claim"
	releaseURL := slotsURL + "/" + slotID + "/release"

	// Smith Family claims "Drinks".
	claimResp := doReq(t, http.MethodPost, claimURL, host, map[string]any{"ref": smith, "label": smithLabel})
	if claimResp.StatusCode != http.StatusOK {
		t.Fatalf("claim: expected 200, got %d", claimResp.StatusCode)
	}
	claimed := decodeSlot(t, claimResp)
	by, ok := claimed["claimedBy"].(map[string]any)
	if !ok {
		t.Fatalf("expected claimedBy on claimed slot, got %#v", claimed)
	}
	if by["ref"] != smith || by["label"] != smithLabel {
		t.Fatalf("claimedBy wrong: %#v", by)
	}

	// Listing no longer offers it as open (it shows the Smith Family claimant).
	list := decodeSlots(t, doReq(t, http.MethodGet, slotsURL, host, nil))
	if len(list) != 1 {
		t.Fatalf("expected 1 slot, got %d", len(list))
	}
	if listBy, ok := list[0]["claimedBy"].(map[string]any); !ok || listBy["label"] != smithLabel {
		t.Fatalf("listed slot should show Smith Family claimant, got %#v", list[0])
	}

	// A SECOND claim on the same slot -> 409, first claimant unchanged.
	dupResp := doReq(t, http.MethodPost, claimURL, host, map[string]any{"ref": jones, "label": jonesLabel})
	if dupResp.StatusCode != http.StatusConflict {
		t.Fatalf("duplicate claim: expected 409, got %d", dupResp.StatusCode)
	}
	_ = dupResp.Body.Close()
	after := decodeSlots(t, doReq(t, http.MethodGet, slotsURL, host, nil))
	if by, ok := after[0]["claimedBy"].(map[string]any); !ok || by["ref"] != smith {
		t.Fatalf("first claimant changed after rejected duplicate: %#v", after[0])
	}

	// Release by a DIFFERENT ref -> 403, still claimed by Smith.
	badRelease := doReq(t, http.MethodPost, releaseURL, host, map[string]any{"ref": jones})
	if badRelease.StatusCode != http.StatusForbidden {
		t.Fatalf("release by non-claimant: expected 403, got %d", badRelease.StatusCode)
	}
	_ = badRelease.Body.Close()
	stillClaimed := decodeSlots(t, doReq(t, http.MethodGet, slotsURL, host, nil))
	if _, claimedBy := stillClaimed[0]["claimedBy"]; !claimedBy {
		t.Fatalf("slot wrongly reopened by non-claimant release: %#v", stillClaimed[0])
	}

	// Release by the claiming ref -> slot returns to open.
	relResp := doReq(t, http.MethodPost, releaseURL, host, map[string]any{"ref": smith})
	if relResp.StatusCode != http.StatusOK {
		t.Fatalf("release: expected 200, got %d", relResp.StatusCode)
	}
	released := decodeSlot(t, relResp)
	if _, claimedBy := released["claimedBy"]; claimedBy {
		t.Fatalf("released slot must be open, got %#v", released)
	}

	reopened := decodeSlots(t, doReq(t, http.MethodGet, slotsURL, host, nil))
	if _, claimedBy := reopened[0]["claimedBy"]; claimedBy {
		t.Fatalf("listed slot must be open after release, got %#v", reopened[0])
	}
}

func TestSlotEndpoints_RejectNonMember(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	srv, store := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)
	eventID := createEventForInvites(t, store, space, host)
	slotsURL := srv.URL + "/v0/api4eventius/spaces/" + space + "/events/" + eventID + "/slots"

	defResp := doReq(t, http.MethodPost, slotsURL, host, map[string]any{"label": "Drinks"})
	slotID := decodeSlot(t, defResp)["id"].(string)

	if r := doReq(t, http.MethodGet, slotsURL, "stranger", nil); r.StatusCode != http.StatusForbidden {
		t.Fatalf("non-member list: expected 403, got %d", r.StatusCode)
	} else {
		_ = r.Body.Close()
	}
	if r := doReq(t, http.MethodPost, slotsURL+"/"+slotID+"/claim", "stranger", map[string]any{"ref": "x", "label": "X"}); r.StatusCode != http.StatusForbidden {
		t.Fatalf("non-member claim: expected 403, got %d", r.StatusCode)
	} else {
		_ = r.Body.Close()
	}
	if r := doReq(t, http.MethodPost, slotsURL+"/"+slotID+"/release", "stranger", map[string]any{"ref": "x"}); r.StatusCode != http.StatusForbidden {
		t.Fatalf("non-member release: expected 403, got %d", r.StatusCode)
	} else {
		_ = r.Body.Close()
	}
}

// TestSlotStore_AtomicClaimRejectsSecond proves the store's Claim is a
// read-modify-write that rejects a second claim with ErrAlreadyClaimed and
// leaves the first claimant intact, and Release enforces the claiming ref.
func TestSlotStore_AtomicClaimRejectsSecond(t *testing.T) {
	const space, event, slotID = "spaceA", "ev1", "s1"
	store := newSlotStore(t)
	ctx := context.Background()

	if err := store.Create(ctx, space, event, eventius.BringAlongSlot{ID: slotID, Label: "Drinks", CreatedAt: time.Now().UTC()}); err != nil {
		t.Fatalf("create slot: %v", err)
	}

	smith := eventius.SlotClaimant{Ref: "smith-family-space", Label: "Smith Family"}
	got, err := store.Claim(ctx, space, event, slotID, smith)
	if err != nil {
		t.Fatalf("first claim: %v", err)
	}
	if got.ClaimedBy == nil || got.ClaimedBy.Ref != smith.Ref {
		t.Fatalf("first claim did not set claimant: %#v", got)
	}

	// Second claim must be rejected and must not overwrite the first claimant.
	jones := eventius.SlotClaimant{Ref: "jones-family-space", Label: "Jones Family"}
	if _, err := store.Claim(ctx, space, event, slotID, jones); err != eventius.ErrAlreadyClaimed {
		t.Fatalf("second claim: expected ErrAlreadyClaimed, got %v", err)
	}
	list, _ := store.ListByEvent(ctx, space, event)
	if list[0].ClaimedBy == nil || list[0].ClaimedBy.Ref != smith.Ref {
		t.Fatalf("first claimant overwritten: %#v", list[0])
	}

	// Release by a different ref is rejected.
	if _, err := store.Release(ctx, space, event, slotID, jones.Ref); err != eventius.ErrNotClaimant {
		t.Fatalf("release by non-claimant: expected ErrNotClaimant, got %v", err)
	}
	// Release by the claiming ref reopens it.
	reopened, err := store.Release(ctx, space, event, slotID, smith.Ref)
	if err != nil {
		t.Fatalf("release: %v", err)
	}
	if reopened.ClaimedBy != nil {
		t.Fatalf("released slot still claimed: %#v", reopened)
	}
}
