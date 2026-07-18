package eventius_test

import (
	"bytes"
	"net/http"
	"testing"
	"time"
)

// These tests exercise the access-control and request-validation branches of the
// HTTP handlers that the happy-path tests don't reach: getEvent's auth/404 gates,
// updateEvent's partial-update and field-validation rules, the slot endpoints'
// body validation, and the RSVP body decoder's reject paths.

func newEdgeServer(t *testing.T, host, space string) (string, string) {
	t.Helper()
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	srv, store := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)
	eventID := createEventForInvites(t, store, space, host)
	return srv.URL, eventID
}

// --- getEvent ---

func TestGetEvent_AuthAndMembershipGates(t *testing.T) {
	const host, stranger, space = "hostA", "stranger", "spaceA"
	srvURL, eventID := newEdgeServer(t, host, space)
	base := srvURL + "/v0/api4eventius/spaces/" + space + "/events/" + eventID

	// Member host -> 200 with the stored fields.
	ok := doReq(t, http.MethodGet, base, host, nil)
	if ok.StatusCode != http.StatusOK {
		t.Fatalf("member get: expected 200, got %d", ok.StatusCode)
	}
	if got := decodeEvent(t, ok); got["id"] != eventID {
		t.Fatalf("member get returned wrong event: %#v", got)
	}

	// Unauthenticated -> 401.
	if r := doReq(t, http.MethodGet, base, "", nil); r.StatusCode != http.StatusUnauthorized {
		_ = r.Body.Close()
		t.Fatalf("unauthenticated get: expected 401, got %d", r.StatusCode)
	}

	// Authenticated non-member -> 403.
	if r := doReq(t, http.MethodGet, base, stranger, nil); r.StatusCode != http.StatusForbidden {
		_ = r.Body.Close()
		t.Fatalf("non-member get: expected 403, got %d", r.StatusCode)
	}
}

func TestGetEvent_UnknownEvent404(t *testing.T) {
	const host, space = "hostA", "spaceA"
	srvURL, _ := newEdgeServer(t, host, space)
	r := doReq(t, http.MethodGet,
		srvURL+"/v0/api4eventius/spaces/"+space+"/events/no-such-event", host, nil)
	if r.StatusCode != http.StatusNotFound {
		t.Fatalf("get unknown event: expected 404, got %d", r.StatusCode)
	}
	_ = r.Body.Close()
}

// --- updateEvent ---

func TestUpdateEvent_PartialFieldsApplied(t *testing.T) {
	const host, space = "hostA", "spaceA"
	srvURL, eventID := newEdgeServer(t, host, space)
	base := srvURL + "/v0/api4eventius/spaces/" + space + "/events/" + eventID

	newStart := time.Date(2026, 9, 9, 18, 0, 0, 0, time.UTC)
	resp := doReq(t, http.MethodPut, base, host, map[string]any{
		"start":       newStart.Format(time.RFC3339),
		"description": "bring umbrellas",
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("partial update: expected 200, got %d", resp.StatusCode)
	}
	got := decodeEvent(t, resp)
	if got["description"] != "bring umbrellas" {
		t.Fatalf("update must apply description, got %v", got["description"])
	}
	gotStart, err := time.Parse(time.RFC3339, got["start"].(string))
	if err != nil || !gotStart.Equal(newStart) {
		t.Fatalf("update must apply start; got %v err=%v", got["start"], err)
	}
}

func TestUpdateEvent_RejectsBlankTitleAndLocation(t *testing.T) {
	const host, space = "hostA", "spaceA"
	srvURL, eventID := newEdgeServer(t, host, space)
	base := srvURL + "/v0/api4eventius/spaces/" + space + "/events/" + eventID

	for _, tc := range []struct {
		name string
		body map[string]any
	}{
		{"blank title", map[string]any{"title": "   "}},
		{"blank location", map[string]any{"location": ""}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := doReq(t, http.MethodPut, base, host, tc.body)
			if r.StatusCode != http.StatusBadRequest {
				_ = r.Body.Close()
				t.Fatalf("%s: expected 400, got %d", tc.name, r.StatusCode)
			}
			_ = r.Body.Close()
		})
	}
}

func TestUpdateEvent_InvalidJSON400(t *testing.T) {
	const host, space = "hostA", "spaceA"
	srvURL, eventID := newEdgeServer(t, host, space)
	base := srvURL + "/v0/api4eventius/spaces/" + space + "/events/" + eventID
	r := postRaw(t, http.MethodPut, base, host, "{not json")
	if r.StatusCode != http.StatusBadRequest {
		t.Fatalf("invalid JSON update: expected 400, got %d", r.StatusCode)
	}
	_ = r.Body.Close()
}

func TestUpdateEvent_NonHost403(t *testing.T) {
	const host, member, space = "hostA", "memberB", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	srv, store := newTestServer(t, map[string]bool{
		host + "@" + space:   true,
		member + "@" + space: true,
	}, clk)
	eventID := createEventForInvites(t, store, space, host)
	base := srv.URL + "/v0/api4eventius/spaces/" + space + "/events/" + eventID

	// A space member who is not the host cannot modify the event.
	r := doReq(t, http.MethodPut, base, member, map[string]any{"title": "Hijacked"})
	if r.StatusCode != http.StatusForbidden {
		t.Fatalf("non-host update: expected 403, got %d", r.StatusCode)
	}
	_ = r.Body.Close()
}

// --- slot body validation ---

func TestDefineSlot_RejectsBlankLabelAndBadJSON(t *testing.T) {
	const host, space = "hostA", "spaceA"
	srvURL, eventID := newEdgeServer(t, host, space)
	base := srvURL + "/v0/api4eventius/spaces/" + space + "/events/" + eventID + "/slots"

	blank := doReq(t, http.MethodPost, base, host, map[string]any{"label": "  "})
	if blank.StatusCode != http.StatusBadRequest {
		t.Fatalf("blank slot label: expected 400, got %d", blank.StatusCode)
	}
	_ = blank.Body.Close()
	bad := postRaw(t, http.MethodPost, base, host, "}{")
	if bad.StatusCode != http.StatusBadRequest {
		t.Fatalf("bad JSON slot: expected 400, got %d", bad.StatusCode)
	}
	_ = bad.Body.Close()
}

func TestClaimSlot_ValidationAndUnknownSlot(t *testing.T) {
	const host, space = "hostA", "spaceA"
	srvURL, eventID := newEdgeServer(t, host, space)

	// Missing ref/label -> 400.
	missing := doReq(t, http.MethodPost,
		srvURL+"/v0/api4eventius/spaces/"+space+"/events/"+eventID+"/slots/s1/claim",
		host, map[string]any{"ref": "u1"})
	if missing.StatusCode != http.StatusBadRequest {
		t.Fatalf("claim missing label: expected 400, got %d", missing.StatusCode)
	}
	_ = missing.Body.Close()
	// Unknown slot -> 404.
	unknown := doReq(t, http.MethodPost,
		srvURL+"/v0/api4eventius/spaces/"+space+"/events/"+eventID+"/slots/no-such-slot/claim",
		host, map[string]any{"ref": "u1", "label": "Salad"})
	if unknown.StatusCode != http.StatusNotFound {
		t.Fatalf("claim unknown slot: expected 404, got %d", unknown.StatusCode)
	}
	_ = unknown.Body.Close()
}

func TestReleaseSlot_RejectsMissingRef(t *testing.T) {
	const host, space = "hostA", "spaceA"
	srvURL, eventID := newEdgeServer(t, host, space)
	r := doReq(t, http.MethodPost,
		srvURL+"/v0/api4eventius/spaces/"+space+"/events/"+eventID+"/slots/s1/release",
		host, map[string]any{})
	if r.StatusCode != http.StatusBadRequest {
		t.Fatalf("release missing ref: expected 400, got %d", r.StatusCode)
	}
	_ = r.Body.Close()
}

// --- listInvitations auth gate ---

func TestListInvitations_RejectsUnauthenticated(t *testing.T) {
	const host, space = "hostA", "spaceA"
	srvURL, eventID := newEdgeServer(t, host, space)
	r := doReq(t, http.MethodGet,
		srvURL+"/v0/api4eventius/spaces/"+space+"/events/"+eventID+"/invitations", "", nil)
	if r.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauthenticated list invitations: expected 401, got %d", r.StatusCode)
	}
	_ = r.Body.Close()
}

// --- RSVP body decoder reject paths ---

func TestSubmitRsvp_RejectsInvalidJSONAndStatus(t *testing.T) {
	const host, space = "hostA", "spaceA"
	srvURL, eventID := newEdgeServer(t, host, space)
	token := issueOpenToken(t, srvURL, space, eventID, host)
	endpoint := srvURL + "/v0/api4eventius/rsvp/" + token

	// Malformed JSON body -> 400.
	bad := postRaw(t, http.MethodPost, endpoint, "", "not-json")
	if bad.StatusCode != http.StatusBadRequest {
		t.Fatalf("malformed rsvp body: expected 400, got %d", bad.StatusCode)
	}
	_ = bad.Body.Close()
	// Unknown status value -> 400.
	wrong := doReq(t, http.MethodPost, endpoint, "", map[string]any{
		"status": "perhaps", "selfIdentifiedName": "Jordan",
	})
	if wrong.StatusCode != http.StatusBadRequest {
		t.Fatalf("invalid rsvp status: expected 400, got %d", wrong.StatusCode)
	}
	_ = wrong.Body.Close()
}

// --- resolveToken invitee branch ---

// An invitee link resolves with kind="invitee" and surfaces the invitationID,
// the branch the open-link resolve tests don't exercise.
func TestResolveToken_InviteeLinkCarriesInvitationID(t *testing.T) {
	const host, space, family = "hostA", "spaceA", "smith-family-space"
	srvURL, eventID := newEdgeServer(t, host, space)
	invID := createInvitation(t, srvURL, space, eventID, host, family)
	token := issueInviteeToken(t, srvURL, space, eventID, invID, host)

	rc := resolve(t, srvURL, token)
	if rc["kind"] != "invitee" {
		t.Fatalf("invitee link must resolve kind=invitee, got %v", rc["kind"])
	}
	if rc["invitationID"] != invID {
		t.Fatalf("invitee resolve must carry invitationID %q, got %v", invID, rc["invitationID"])
	}
	if rc["open"] != true {
		t.Fatalf("active event must resolve open=true, got %v", rc["open"])
	}
}

// --- updateRsvp edge paths ---

func TestUpdateRsvp_UnknownToken404(t *testing.T) {
	const host, space = "hostA", "spaceA"
	srvURL, _ := newEdgeServer(t, host, space)
	r := updateRsvp(t, srvURL, "no-such-token", "any-rsvp", "", map[string]any{
		"status": "no",
	})
	if r.StatusCode != http.StatusNotFound {
		t.Fatalf("update via unknown token: expected 404, got %d", r.StatusCode)
	}
	_ = r.Body.Close()
}

func TestUpdateRsvp_MalformedBody400(t *testing.T) {
	const host, space = "hostA", "spaceA"
	srvURL, eventID := newEdgeServer(t, host, space)
	token := issueOpenToken(t, srvURL, space, eventID, host)

	created := decodeEvent(t, doReq(t, http.MethodPost, srvURL+"/v0/api4eventius/rsvp/"+token, "", map[string]any{
		"status": "yes", "adults": 1, "children": 0, "selfIdentifiedName": "Jordan",
	}))
	rsvpID := created["id"].(string)

	r := postRaw(t, http.MethodPut, srvURL+"/v0/api4eventius/rsvp/"+token+"/"+rsvpID, "", "{oops")
	if r.StatusCode != http.StatusBadRequest {
		t.Fatalf("update with malformed body: expected 400, got %d", r.StatusCode)
	}
	_ = r.Body.Close()
}

// postRaw sends an arbitrary (possibly invalid) raw body, so the JSON-decode
// error branches can be reached.
func postRaw(t *testing.T, method, url, bearer, raw string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(method, url, bytes.NewReader([]byte(raw)))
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
