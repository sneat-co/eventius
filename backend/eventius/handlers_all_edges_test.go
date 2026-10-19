package eventius

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
)

type mockUserIdentity func(token string) (string, bool)

func (m mockUserIdentity) UserID(ctx context.Context, token string) (string, bool) {
	return m(token)
}

type mockMembershipFn func(userID, spaceID string) (bool, error)

func (m mockMembershipFn) IsMember(ctx context.Context, userID, spaceID string) (bool, error) {
	return m(userID, spaceID)
}

type mockHappeningCreatorFn func(spaceID, creatorID string, spec HappeningSpec) (string, error)

func (m mockHappeningCreatorFn) CreateHappening(ctx context.Context, spaceID, creatorID string, spec HappeningSpec) (string, error) {
	return m(spaceID, creatorID, spec)
}

type mockAttentionStore struct {
	createErr        error
	resolveErr       error
	listByEventErr   error
	listByEventItems []AttentionItem
	listOpenErr      error
	listOpenItems    []AttentionItem
}

func (m mockAttentionStore) CreateAttention(ctx context.Context, item AttentionItem) error {
	return m.createErr
}

func (m mockAttentionStore) ResolveAttention(ctx context.Context, s, h string, k AttentionKind, at time.Time) error {
	return m.resolveErr
}

func (m mockAttentionStore) ListByEvent(ctx context.Context, s, h string) ([]AttentionItem, error) {
	if m.listByEventErr != nil {
		return nil, m.listByEventErr
	}
	return m.listByEventItems, nil
}

func (m mockAttentionStore) ListOpenBySpace(ctx context.Context, s string) ([]AttentionItem, error) {
	if m.listOpenErr != nil {
		return nil, m.listOpenErr
	}
	return m.listOpenItems, nil
}

type mockAttentionEmitter struct{ err error }

func (m mockAttentionEmitter) Emit(ctx context.Context, item AttentionItem) error {
	return m.err
}

type mockGraphEnricher struct{ err error }

func (m mockGraphEnricher) RecordAttendance(ctx context.Context, req RecordAttendanceRequest) error {
	return m.err
}

type mockInvitationAuthorizer struct{ err error }

func (m mockInvitationAuthorizer) AuthorizeInvitationSubmission(ctx context.Context, s, h, i, a string) error {
	return m.err
}

type mockEventStoreWrapper struct {
	EventStore
	getErr          error
	listBySpaceErr  error
	listUpcomingErr error
	updateErr       error
}

func (m mockEventStoreWrapper) Get(ctx context.Context, s, e string) (Event, error) {
	if m.getErr != nil {
		return Event{}, m.getErr
	}
	return m.EventStore.Get(ctx, s, e)
}

func (m mockEventStoreWrapper) ListBySpace(ctx context.Context, s string) ([]Event, error) {
	if m.listBySpaceErr != nil {
		return nil, m.listBySpaceErr
	}
	return m.EventStore.ListBySpace(ctx, s)
}

func (m mockEventStoreWrapper) ListUpcoming(ctx context.Context, s string, now time.Time, h time.Duration) ([]Event, error) {
	if m.listUpcomingErr != nil {
		return nil, m.listUpcomingErr
	}
	return m.EventStore.ListUpcoming(ctx, s, now, h)
}

func (m mockEventStoreWrapper) Update(ctx context.Context, e Event) error {
	if m.updateErr != nil {
		return m.updateErr
	}
	return m.EventStore.Update(ctx, e)
}

type mockInvitationStoreWrapper struct {
	InvitationStore
	getErr         error
	createErr      error
	listByEventErr error
}

func (m mockInvitationStoreWrapper) Get(ctx context.Context, s, e, i string) (Invitation, error) {
	if m.getErr != nil {
		return Invitation{}, m.getErr
	}
	return m.InvitationStore.Get(ctx, s, e, i)
}

func (m mockInvitationStoreWrapper) Create(ctx context.Context, s, e string, inv Invitation) error {
	if m.createErr != nil {
		return m.createErr
	}
	return m.InvitationStore.Create(ctx, s, e, inv)
}

func (m mockInvitationStoreWrapper) ListByEvent(ctx context.Context, s, e string) ([]Invitation, error) {
	if m.listByEventErr != nil {
		return nil, m.listByEventErr
	}
	return m.InvitationStore.ListByEvent(ctx, s, e)
}

type mockSlotStoreWrapper struct {
	SlotStore
	createErr      error
	claimErr       error
	releaseErr     error
	listByEventErr error
}

func (m mockSlotStoreWrapper) Create(ctx context.Context, s, e string, slot BringAlongSlot) error {
	if m.createErr != nil {
		return m.createErr
	}
	return m.SlotStore.Create(ctx, s, e, slot)
}

func (m mockSlotStoreWrapper) Claim(ctx context.Context, s, e, id string, c SlotClaimant) (BringAlongSlot, error) {
	if m.claimErr != nil {
		return BringAlongSlot{}, m.claimErr
	}
	return m.SlotStore.Claim(ctx, s, e, id, c)
}

func (m mockSlotStoreWrapper) Release(ctx context.Context, s, e, id, ref string) (BringAlongSlot, error) {
	if m.releaseErr != nil {
		return BringAlongSlot{}, m.releaseErr
	}
	return m.SlotStore.Release(ctx, s, e, id, ref)
}

func (m mockSlotStoreWrapper) ListByEvent(ctx context.Context, s, e string) ([]BringAlongSlot, error) {
	if m.listByEventErr != nil {
		return nil, m.listByEventErr
	}
	return m.SlotStore.ListByEvent(ctx, s, e)
}

type mockLinkStoreWrapper struct {
	LinkStore
	getOrCreateInviteeErr error
	getOrCreateOpenErr    error
	resolveErr            error
}

func (m mockLinkStoreWrapper) GetOrCreateInvitee(ctx context.Context, s, e, i, t string) (Link, error) {
	if m.getOrCreateInviteeErr != nil {
		return Link{}, m.getOrCreateInviteeErr
	}
	return m.LinkStore.GetOrCreateInvitee(ctx, s, e, i, t)
}

func (m mockLinkStoreWrapper) GetOrCreateOpen(ctx context.Context, s, e, t string) (Link, error) {
	if m.getOrCreateOpenErr != nil {
		return Link{}, m.getOrCreateOpenErr
	}
	return m.LinkStore.GetOrCreateOpen(ctx, s, e, t)
}

func (m mockLinkStoreWrapper) Resolve(ctx context.Context, tok string) (Link, error) {
	if m.resolveErr != nil {
		return Link{}, m.resolveErr
	}
	return m.LinkStore.Resolve(ctx, tok)
}

type mockRsvpStoreWrapper struct {
	RsvpStore
	getErr         error
	createErr      error
	updateErr      error
	listByEventErr error
}

func (m mockRsvpStoreWrapper) Get(ctx context.Context, s, e, r string) (Rsvp, error) {
	if m.getErr != nil {
		return Rsvp{}, m.getErr
	}
	return m.RsvpStore.Get(ctx, s, e, r)
}

func (m mockRsvpStoreWrapper) Create(ctx context.Context, s, e string, rsvp Rsvp) error {
	if m.createErr != nil {
		return m.createErr
	}
	return m.RsvpStore.Create(ctx, s, e, rsvp)
}

func (m mockRsvpStoreWrapper) Update(ctx context.Context, s, e string, rsvp Rsvp) error {
	if m.updateErr != nil {
		return m.updateErr
	}
	return m.RsvpStore.Update(ctx, s, e, rsvp)
}

func (m mockRsvpStoreWrapper) ListByEvent(ctx context.Context, s, e string) ([]Rsvp, error) {
	if m.listByEventErr != nil {
		return nil, m.listByEventErr
	}
	return m.RsvpStore.ListByEvent(ctx, s, e)
}

func TestHandlers_EdgeBranches(t *testing.T) {
	ctx, db := sneatcoretesting.SetupMemoryDB(t)
	now := time.Date(2026, 8, 14, 12, 0, 0, 0, time.UTC)
	testErr := errors.New("simulated error")

	realStore := NewDalgoStore(db)
	realInvStore := NewDalgoInvitationStore(db)
	realSlotStore := NewDalgoSlotStore(db)
	realLinkStore := NewDalgoLinkStore(db)
	realRsvpStore := NewDalgoRsvpStore(db)

	identity := mockUserIdentity(func(token string) (string, bool) {
		if token == "invalid" {
			return "", false
		}
		return token, true
	})
	membership := mockMembershipFn(func(userID, spaceID string) (bool, error) {
		if userID == "err_member" {
			return false, testErr
		}
		if userID == "stranger" {
			return false, nil
		}
		return true, nil
	})
	happenings := mockHappeningCreatorFn(func(spaceID, creatorID string, spec HappeningSpec) (string, error) {
		if spec.Title == "fail_happening" {
			return "", testErr
		}
		return "hap-1", nil
	})

	h := NewHandler(
		realStore, realInvStore, realSlotStore, realLinkStore, realRsvpStore,
		membership, identity, mockGraphEnricher{}, happenings,
		func() time.Time { return now }, func() string { return "id-1" },
		"",
	)

	// Create a test event owned by "host1" in "space1"
	testEvent := Event{
		ID:        "evt1",
		SpaceID:   "space1",
		Title:     "Test Event",
		Location:  "Park",
		Start:     now.Add(2 * time.Hour),
		CreatedBy: "host1",
		Status:    StatusActive,
		CreatedAt: now,
	}
	if err := realStore.Create(ctx, testEvent); err != nil {
		t.Fatalf("Create testEvent: %v", err)
	}

	makeReq := func(method, path, body, auth string, pathValues map[string]string) (*httptest.ResponseRecorder, *http.Request) {
		r := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		if auth != "" {
			r.Header.Set("Authorization", "Bearer "+auth)
		}
		for k, v := range pathValues {
			r.SetPathValue(k, v)
		}
		w := httptest.NewRecorder()
		return w, r
	}

	// 1. createEvent: invalid JSON body -> 400 (line 192)
	w, r := makeReq("POST", "/events", "{bad json", "host1", map[string]string{"spaceID": "space1"})
	h.createEvent(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for bad json, got %d", w.Code)
	}

	// 2. createEvent: happenings failure -> 500 (line 236)
	w, r = makeReq("POST", "/events", `{"title":"fail_happening","location":"here"}`, "host1", map[string]string{"spaceID": "space1"})
	h.createEvent(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 for happening creation failure, got %d", w.Code)
	}

	// 3. listEvents: store.ListBySpace failure -> 500 (line 253)
	hWithStoreErr := *h
	hWithStoreErr.store = mockEventStoreWrapper{EventStore: realStore, listBySpaceErr: testErr}
	w, r = makeReq("GET", "/events", "", "host1", map[string]string{"spaceID": "space1"})
	hWithStoreErr.listEvents(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 for listEvents store error, got %d", w.Code)
	}

	// 4. getEvent: membership error -> 500 (line 269)
	w, r = makeReq("GET", "/events/evt1", "", "err_member", map[string]string{"spaceID": "space1", "eventID": "evt1"})
	h.getEvent(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 for getEvent membership error, got %d", w.Code)
	}

	// 5. getEvent: store.Get internal error -> 500 (line 283)
	hWithStoreErr.store = mockEventStoreWrapper{EventStore: realStore, getErr: testErr}
	w, r = makeReq("GET", "/events/evt1", "", "host1", map[string]string{"spaceID": "space1", "eventID": "evt1"})
	hWithStoreErr.getEvent(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 for getEvent store error, got %d", w.Code)
	}

	// 6. updateEvent: with non-empty Title and Location -> applies both (lines 308, 315)
	w, r = makeReq("PUT", "/events/evt1", `{"title":"New Title","location":"New Location"}`, "host1", map[string]string{"spaceID": "space1", "eventID": "evt1"})
	h.updateEvent(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for updateEvent with Title and Location, got %d", w.Code)
	}

	// 7. updateEvent: store.Update error -> 500 (line 340)
	hWithStoreErr.store = mockEventStoreWrapper{EventStore: realStore, updateErr: testErr}
	w, r = makeReq("PUT", "/events/evt1", `{"title":"Title"}`, "host1", map[string]string{"spaceID": "space1", "eventID": "evt1"})
	hWithStoreErr.updateEvent(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 for updateEvent update error, got %d", w.Code)
	}

	// 8. cancelEvent: store.Update error -> 500 (line 359)
	w, r = makeReq("POST", "/events/evt1/cancel", "", "host1", map[string]string{"spaceID": "space1", "eventID": "evt1"})
	hWithStoreErr.cancelEvent(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 for cancelEvent update error, got %d", w.Code)
	}

	// 9. addInvitee: invalid JSON -> 400 (line 386)
	w, r = makeReq("POST", "/events/evt1/invitations", "{bad", "host1", map[string]string{"spaceID": "space1", "eventID": "evt1"})
	h.addInvitee(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for bad json in addInvitee, got %d", w.Code)
	}

	// 10. addInvitee: person invitee with familySpaceID -> 400 (line 406)
	w, r = makeReq("POST", "/events/evt1/invitations", `{"inviteeType":"person","contactID":"c1","familySpaceID":"f1"}`, "host1", map[string]string{"spaceID": "space1", "eventID": "evt1"})
	h.addInvitee(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for person with familySpaceID, got %d", w.Code)
	}

	// 11. addInvitee: invitations.Create error -> 500 (line 422)
	hWithInvErr := *h
	hWithInvErr.invitations = mockInvitationStoreWrapper{InvitationStore: realInvStore, createErr: testErr}
	w, r = makeReq("POST", "/events/evt1/invitations", `{"inviteeType":"person","contactID":"c1"}`, "host1", map[string]string{"spaceID": "space1", "eventID": "evt1"})
	hWithInvErr.addInvitee(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 for invitations.Create error, got %d", w.Code)
	}

	// 12. listInvitations: membership error (line 441) and list error (line 451)
	w, r = makeReq("GET", "/events/evt1/invitations", "", "err_member", map[string]string{"spaceID": "space1", "eventID": "evt1"})
	h.listInvitations(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 for listInvitations membership error, got %d", w.Code)
	}

	hWithInvErr.invitations = mockInvitationStoreWrapper{InvitationStore: realInvStore, listByEventErr: testErr}
	w, r = makeReq("GET", "/events/evt1/invitations", "", "host1", map[string]string{"spaceID": "space1", "eventID": "evt1"})
	hWithInvErr.listInvitations(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 for listInvitations list error, got %d", w.Code)
	}

	// 13. defineSlot: slots.Create error -> 500 (line 499)
	hWithSlotErr := *h
	hWithSlotErr.slots = mockSlotStoreWrapper{SlotStore: realSlotStore, createErr: testErr}
	w, r = makeReq("POST", "/events/evt1/slots", `{"label":"Food"}`, "host1", map[string]string{"spaceID": "space1", "eventID": "evt1"})
	hWithSlotErr.defineSlot(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 for defineSlot error, got %d", w.Code)
	}

	// 14. listSlots: slots.ListByEvent error -> 500 (line 516)
	hWithSlotErr.slots = mockSlotStoreWrapper{SlotStore: realSlotStore, listByEventErr: testErr}
	w, r = makeReq("GET", "/events/evt1/slots", "", "host1", map[string]string{"spaceID": "space1", "eventID": "evt1"})
	hWithSlotErr.listSlots(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 for listSlots error, got %d", w.Code)
	}

	// 15. claimSlot: bad json -> 400 (line 535); claim error -> 500 (line 552)
	w, r = makeReq("POST", "/events/evt1/slots/s1/claim", "{bad", "host1", map[string]string{"spaceID": "space1", "eventID": "evt1", "slotID": "s1"})
	h.claimSlot(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for claimSlot bad json, got %d", w.Code)
	}

	hWithSlotErr.slots = mockSlotStoreWrapper{SlotStore: realSlotStore, claimErr: testErr}
	w, r = makeReq("POST", "/events/evt1/slots/s1/claim", `{"ref":"u1","label":"User"}`, "host1", map[string]string{"spaceID": "space1", "eventID": "evt1", "slotID": "s1"})
	hWithSlotErr.claimSlot(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 for claimSlot claim error, got %d", w.Code)
	}

	// 16. releaseSlot: bad json -> 400 (line 571); slot not found -> 404 (line 582); other error -> 500 (line 588)
	w, r = makeReq("POST", "/events/evt1/slots/s1/release", "{bad", "host1", map[string]string{"spaceID": "space1", "eventID": "evt1", "slotID": "s1"})
	h.releaseSlot(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for releaseSlot bad json, got %d", w.Code)
	}

	hWithSlotErr.slots = mockSlotStoreWrapper{SlotStore: realSlotStore, releaseErr: ErrSlotNotFound}
	w, r = makeReq("POST", "/events/evt1/slots/s1/release", `{"ref":"u1"}`, "host1", map[string]string{"spaceID": "space1", "eventID": "evt1", "slotID": "s1"})
	hWithSlotErr.releaseSlot(w, r)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for releaseSlot not found, got %d", w.Code)
	}

	hWithSlotErr.slots = mockSlotStoreWrapper{SlotStore: realSlotStore, releaseErr: testErr}
	w, r = makeReq("POST", "/events/evt1/slots/s1/release", `{"ref":"u1"}`, "host1", map[string]string{"spaceID": "space1", "eventID": "evt1", "slotID": "s1"})
	hWithSlotErr.releaseSlot(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 for releaseSlot error, got %d", w.Code)
	}

	// 17. requireMember: membership error -> false and 500 (line 604)
	w, r = makeReq("GET", "/events", "", "err_member", map[string]string{"spaceID": "space1"})
	if h.requireMember(w, r, "space1") {
		t.Fatalf("expected requireMember to return false on membership error")
	}
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 from requireMember on error, got %d", w.Code)
	}

	// 18. loadForHostMutation: store.Get internal error -> 500 (line 631)
	hWithStoreErr.store = mockEventStoreWrapper{EventStore: realStore, getErr: testErr}
	w, r = makeReq("PUT", "/events/evt1", `{}`, "host1", map[string]string{"spaceID": "space1", "eventID": "evt1"})
	if _, ok := hWithStoreErr.loadForHostMutation(w, r, "space1", "evt1"); ok {
		t.Fatalf("expected loadForHostMutation to fail on store error")
	}
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 from loadForHostMutation on store error, got %d", w.Code)
	}

	// 19. listUpcomingEvents:
	// - horizon query param parsed (lines 677-679)
	// - rsvps.ListByEvent error (best-effort nil, line 692)
	// - open attention items increment openCount (lines 701-702)
	// - store.ListUpcoming error -> 500 (line 684)
	hUpcoming := *h
	hUpcoming.attention = mockAttentionStore{
		listByEventItems: []AttentionItem{
			{ID: "att1", ResolvedAt: nil},
			{ID: "att2", ResolvedAt: &now},
		},
	}
	hUpcoming.rsvps = mockRsvpStoreWrapper{RsvpStore: realRsvpStore, listByEventErr: testErr}
	w, r = makeReq("GET", "/events/upcoming?horizon=72h", "", "host1", map[string]string{"spaceID": "space1"})
	r.URL.RawQuery = "horizon=72h"
	hUpcoming.listUpcomingEvents(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 from listUpcomingEvents with horizon, got %d", w.Code)
	}

	hUpcoming.store = mockEventStoreWrapper{EventStore: realStore, listUpcomingErr: testErr}
	w, r = makeReq("GET", "/events/upcoming", "", "host1", map[string]string{"spaceID": "space1"})
	hUpcoming.listUpcomingEvents(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 for listUpcomingEvents error, got %d", w.Code)
	}

	// 20. listOpenAttention: attention.ListOpenBySpace error -> 500 (line 724)
	hAttErr := *h
	hAttErr.attention = mockAttentionStore{listOpenErr: testErr}
	w, r = makeReq("GET", "/attention", "", "host1", map[string]string{"spaceID": "space1"})
	hAttErr.listOpenAttention(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 for listOpenAttention error, got %d", w.Code)
	}

	// 21. link_handlers.go edge branches:
	// - issueInviteeLink: invitations.Get error -> 500 (line 55)
	// - issueInviteeLink: links.GetOrCreateInvitee error -> 500 (line 61)
	// - issueOpenLink: links.GetOrCreateOpen error -> 500 (line 83)
	// - resolveToken: links.Resolve error -> 500 (line 106)
	// - resolveToken: store.Get ErrNotFound -> 404 (line 113)
	// - resolveToken: store.Get other error -> 500 (line 116)
	hLinkTest := *h
	hLinkTest.invitations = mockInvitationStoreWrapper{InvitationStore: realInvStore, getErr: testErr}
	w, r = makeReq("POST", "/events/evt1/invitations/inv1/link", "", "host1", map[string]string{"spaceID": "space1", "eventID": "evt1", "invitationID": "inv1"})
	hLinkTest.issueInviteeLink(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 from issueInviteeLink on invitations.Get error, got %d", w.Code)
	}

	hLinkTest.invitations = realInvStore
	_ = realInvStore.Create(ctx, "space1", "evt1", Invitation{ID: "inv1", CreatedAt: now})
	hLinkTest.links = mockLinkStoreWrapper{LinkStore: realLinkStore, getOrCreateInviteeErr: testErr}
	w, r = makeReq("POST", "/events/evt1/invitations/inv1/link", "", "host1", map[string]string{"spaceID": "space1", "eventID": "evt1", "invitationID": "inv1"})
	hLinkTest.issueInviteeLink(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 from issueInviteeLink on links.GetOrCreateInvitee error, got %d", w.Code)
	}

	hLinkTest.links = mockLinkStoreWrapper{LinkStore: realLinkStore, getOrCreateOpenErr: testErr}
	w, r = makeReq("POST", "/events/evt1/open-link", "", "host1", map[string]string{"spaceID": "space1", "eventID": "evt1"})
	hLinkTest.issueOpenLink(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 from issueOpenLink on links.GetOrCreateOpen error, got %d", w.Code)
	}

	hLinkTest.links = mockLinkStoreWrapper{LinkStore: realLinkStore, resolveErr: testErr}
	w, r = makeReq("GET", "/r/tok1", "", "", map[string]string{"token": "tok1"})
	hLinkTest.resolveToken(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 from resolveToken on links.Resolve error, got %d", w.Code)
	}

	// Create valid link to an event
	openLink, _ := realLinkStore.GetOrCreateOpen(ctx, "space1", "evt1", "valid_tok")
	_ = openLink

	hLinkTest.links = realLinkStore
	hLinkTest.store = mockEventStoreWrapper{EventStore: realStore, getErr: ErrNotFound}
	w, r = makeReq("GET", "/r/valid_tok", "", "", map[string]string{"token": "valid_tok"})
	hLinkTest.resolveToken(w, r)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 from resolveToken on event not found, got %d", w.Code)
	}

	hLinkTest.store = mockEventStoreWrapper{EventStore: realStore, getErr: testErr}
	w, r = makeReq("GET", "/r/valid_tok", "", "", map[string]string{"token": "valid_tok"})
	hLinkTest.resolveToken(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 from resolveToken on store.Get error, got %d", w.Code)
	}

	// 22. rsvp_handlers.go edge branches:
	// - submitRsvp: links.Resolve error -> 500 (line 45)
	// - submitRsvp: store.Get ErrNotFound -> 404 (line 52)
	// - submitRsvp: store.Get other error -> 500 (line 55)
	// - submitRsvp: authorizer ErrAttendanceForbidden (line 89), ErrAttendanceNotFound (line 93), other error (line 96)
	// - submitRsvp: rsvps.Create error -> 500 (line 144)
	// - submitRsvp: enricher error -> logged, 201 (line 166)
	hRsvpTest := *h
	hRsvpTest.links = mockLinkStoreWrapper{LinkStore: realLinkStore, resolveErr: testErr}
	w, r = makeReq("POST", "/r/valid_tok/rsvp", `{"selfIdentifiedName":"Alice"}`, "", map[string]string{"token": "valid_tok"})
	hRsvpTest.submitRsvp(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 from submitRsvp on resolve error, got %d", w.Code)
	}

	hRsvpTest.links = realLinkStore
	hRsvpTest.store = mockEventStoreWrapper{EventStore: realStore, getErr: ErrNotFound}
	w, r = makeReq("POST", "/r/valid_tok/rsvp", `{"selfIdentifiedName":"Alice"}`, "", map[string]string{"token": "valid_tok"})
	hRsvpTest.submitRsvp(w, r)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 from submitRsvp on event not found, got %d", w.Code)
	}

	hRsvpTest.store = mockEventStoreWrapper{EventStore: realStore, getErr: testErr}
	w, r = makeReq("POST", "/r/valid_tok/rsvp", `{"selfIdentifiedName":"Alice"}`, "", map[string]string{"token": "valid_tok"})
	hRsvpTest.submitRsvp(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 from submitRsvp on event store error, got %d", w.Code)
	}

	// Create invitee link for authorizer testing
	invLink, _ := realLinkStore.GetOrCreateInvitee(ctx, "space1", "evt1", "inv1", "inv_tok")
	_ = invLink

	hRsvpTest.store = realStore
	hRsvpTest.attendanceAuthorizer = mockInvitationAuthorizer{err: ErrAttendanceForbidden}
	w, r = makeReq("POST", "/r/inv_tok/rsvp", `{"status":"yes"}`, "user1", map[string]string{"token": "inv_tok"})
	hRsvpTest.submitRsvp(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 from submitRsvp on ErrAttendanceForbidden, got %d", w.Code)
	}

	hRsvpTest.attendanceAuthorizer = mockInvitationAuthorizer{err: ErrAttendanceNotFound}
	w, r = makeReq("POST", "/r/inv_tok/rsvp", `{"status":"yes"}`, "user1", map[string]string{"token": "inv_tok"})
	hRsvpTest.submitRsvp(w, r)
	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409 from submitRsvp on ErrAttendanceNotFound, got %d", w.Code)
	}

	hRsvpTest.attendanceAuthorizer = mockInvitationAuthorizer{err: testErr}
	w, r = makeReq("POST", "/r/inv_tok/rsvp", `{"status":"yes"}`, "user1", map[string]string{"token": "inv_tok"})
	hRsvpTest.submitRsvp(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 from submitRsvp on authorizer error, got %d", w.Code)
	}

	// rsvps.Create error -> 500
	hRsvpTest.attendanceAuthorizer = nil
	hRsvpTest.rsvps = mockRsvpStoreWrapper{RsvpStore: realRsvpStore, createErr: testErr}
	w, r = makeReq("POST", "/r/valid_tok/rsvp", `{"selfIdentifiedName":"Alice","status":"yes"}`, "", map[string]string{"token": "valid_tok"})
	hRsvpTest.submitRsvp(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 from submitRsvp on rsvps.Create error, got %d", w.Code)
	}

	// enricher error -> logged, 201
	hRsvpTest.rsvps = realRsvpStore
	hRsvpTest.enricher = mockGraphEnricher{err: testErr}
	w, r = makeReq("POST", "/r/valid_tok/rsvp", `{"selfIdentifiedName":"Bob","status":"yes"}`, "user1", map[string]string{"token": "valid_tok"})
	hRsvpTest.submitRsvp(w, r)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 from submitRsvp with enricher error, got %d", w.Code)
	}

	// 23. updateRsvp edge branches:
	// - links.Resolve error -> 500 (line 188)
	// - store.Get ErrNotFound -> 404 (line 195)
	// - store.Get other error -> 500 (line 198)
	// - rsvps.Get other error -> 500 (line 212)
	// - attendanceAuthorizer: ErrAttendanceForbidden (line 230), ErrAttendanceNotFound (line 234), other error (line 237)
	// - rsvps.Update ErrRsvpNotFound -> 404 (line 270)
	// - rsvps.Update other error -> 500 (line 273)
	bobRsvpID := openRsvpID("valid_tok", "Bob", "")
	hRsvpTest.links = mockLinkStoreWrapper{LinkStore: realLinkStore, resolveErr: testErr}
	w, r = makeReq("PUT", "/r/valid_tok/rsvp/"+bobRsvpID, `{"status":"yes"}`, "", map[string]string{"token": "valid_tok", "rsvpID": bobRsvpID})
	hRsvpTest.updateRsvp(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 from updateRsvp on resolve error, got %d", w.Code)
	}

	hRsvpTest.links = realLinkStore
	hRsvpTest.store = mockEventStoreWrapper{EventStore: realStore, getErr: ErrNotFound}
	w, r = makeReq("PUT", "/r/valid_tok/rsvp/"+bobRsvpID, `{"status":"yes"}`, "", map[string]string{"token": "valid_tok", "rsvpID": bobRsvpID})
	hRsvpTest.updateRsvp(w, r)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 from updateRsvp on event not found, got %d", w.Code)
	}

	hRsvpTest.store = mockEventStoreWrapper{EventStore: realStore, getErr: testErr}
	w, r = makeReq("PUT", "/r/valid_tok/rsvp/"+bobRsvpID, `{"status":"yes"}`, "", map[string]string{"token": "valid_tok", "rsvpID": bobRsvpID})
	hRsvpTest.updateRsvp(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 from updateRsvp on event store error, got %d", w.Code)
	}

	hRsvpTest.store = realStore
	hRsvpTest.rsvps = mockRsvpStoreWrapper{RsvpStore: realRsvpStore, getErr: testErr}
	w, r = makeReq("PUT", "/r/valid_tok/rsvp/"+bobRsvpID, `{"status":"yes"}`, "", map[string]string{"token": "valid_tok", "rsvpID": bobRsvpID})
	hRsvpTest.updateRsvp(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 from updateRsvp on rsvps.Get error, got %d", w.Code)
	}

	// Invitee authorizer on updateRsvp
	_ = realRsvpStore.Create(ctx, "space1", "evt1", Rsvp{ID: "inv1", InvitationID: "inv1", Status: "yes", SubmittedAt: now})
	hRsvpTest.rsvps = realRsvpStore
	hRsvpTest.attendanceAuthorizer = mockInvitationAuthorizer{err: ErrAttendanceForbidden}
	w, r = makeReq("PUT", "/r/inv_tok/rsvp/inv1", `{"status":"yes"}`, "user1", map[string]string{"token": "inv_tok", "rsvpID": "inv1"})
	hRsvpTest.updateRsvp(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 from updateRsvp on ErrAttendanceForbidden, got %d", w.Code)
	}

	hRsvpTest.attendanceAuthorizer = mockInvitationAuthorizer{err: ErrAttendanceNotFound}
	w, r = makeReq("PUT", "/r/inv_tok/rsvp/inv1", `{"status":"yes"}`, "user1", map[string]string{"token": "inv_tok", "rsvpID": "inv1"})
	hRsvpTest.updateRsvp(w, r)
	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409 from updateRsvp on ErrAttendanceNotFound, got %d", w.Code)
	}

	hRsvpTest.attendanceAuthorizer = mockInvitationAuthorizer{err: testErr}
	w, r = makeReq("PUT", "/r/inv_tok/rsvp/inv1", `{"status":"yes"}`, "user1", map[string]string{"token": "inv_tok", "rsvpID": "inv1"})
	hRsvpTest.updateRsvp(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 from updateRsvp on authorizer error, got %d", w.Code)
	}

	// rsvps.Update ErrRsvpNotFound and other error
	hRsvpTest.attendanceAuthorizer = nil
	hRsvpTest.rsvps = mockRsvpStoreWrapper{RsvpStore: realRsvpStore, updateErr: ErrRsvpNotFound}
	w, r = makeReq("PUT", "/r/valid_tok/rsvp/"+bobRsvpID, `{"status":"yes"}`, "", map[string]string{"token": "valid_tok", "rsvpID": bobRsvpID})
	hRsvpTest.updateRsvp(w, r)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 from updateRsvp on ErrRsvpNotFound, got %d", w.Code)
	}

	hRsvpTest.rsvps = mockRsvpStoreWrapper{RsvpStore: realRsvpStore, updateErr: testErr}
	w, r = makeReq("PUT", "/r/valid_tok/rsvp/"+bobRsvpID, `{"status":"yes"}`, "", map[string]string{"token": "valid_tok", "rsvpID": bobRsvpID})
	hRsvpTest.updateRsvp(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 from updateRsvp on rsvps.Update error, got %d", w.Code)
	}

	// 24. recomputeAttention:
	// - recover on panic (line 290)
	// - attention.ResolveAttention error (line 301)
	// - attention.CreateAttention error (line 313)
	// - attentionEmitter.Emit error (line 316)
	panickingStore := mockAttentionStore{
		listByEventErr: testErr,
	}
	hPanic := *h
	hPanic.now = func() time.Time { panic("attention recompute panic") }
	hPanic.recomputeAttention(ctx, "space1", "evt1", testEvent, nil, nil) // Should not panic!

	hAttActions := *h
	minPart := 5
	eventWithMin := testEvent
	eventWithMin.MinParticipants = minPart

	// Resolve attention error: prev Rollup was at threshold, new Rollup drops below threshold (or vice versa)
	prevRsvps := []Rsvp{
		{ID: "r1", Status: "yes", Adults: 2},
		{ID: "r2", Status: "yes", Adults: 2},
	}
	newRsvps := []Rsvp{
		{ID: "r1", Status: "yes", Adults: 3},
		{ID: "r2", Status: "yes", Adults: 2},
	}
	hAttActions.attention = mockAttentionStore{
		resolveErr: testErr,
		createErr:  testErr,
	}
	hAttActions.attentionEmitter = mockAttentionEmitter{err: testErr}

	// Trigger both creation and resolution of attention items
	hAttActions.recomputeAttention(ctx, "space1", "evt1", eventWithMin, prevRsvps, newRsvps)
	hAttActions.recomputeAttention(ctx, "space1", "evt1", eventWithMin, newRsvps, prevRsvps)
	_ = panickingStore

	// 25. listRsvps: rsvps.ListByEvent error -> 500 (line 438)
	hRsvpsErr := *h
	hRsvpsErr.rsvps = mockRsvpStoreWrapper{RsvpStore: realRsvpStore, listByEventErr: testErr}
	w, r = makeReq("GET", "/events/evt1/rsvps", "", "host1", map[string]string{"spaceID": "space1", "eventID": "evt1"})
	hRsvpsErr.listRsvps(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 from listRsvps on rsvps.ListByEvent error, got %d", w.Code)
	}
}
