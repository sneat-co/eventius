package eventius

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
)

// Clock returns the current time; injectable for deterministic tests.
type Clock func() time.Time

// IDGen returns a new unique event id; injectable for deterministic tests.
type IDGen func() string

// Handler wires the event HTTP endpoints onto a store with the auth/membership
// ports. It implements the operations in typespec/api4eventius.tsp.
type Handler struct {
	store                EventStore
	invitations          InvitationStore
	slots                SlotStore
	links                LinkStore
	rsvps                RsvpStore
	membership           Membership
	identity             UserIdentity
	enricher             GraphEnricher
	happenings           HappeningCreator
	attention            AttentionStore
	attentionEmitter     AttentionEmitter
	attendanceAuthorizer InvitationSubmissionAuthorizer
	now                  Clock
	newID                IDGen
	publicBaseURL        string
}

// DefaultPublicBaseURL is the fallback when no public base URL is configured. RSVP
// links are built as publicBaseURL + "/r/" + token.
const DefaultPublicBaseURL = "https://eventius.app"

// NewHandler builds a Handler. now and newID may be nil, in which case
// production defaults (wall clock, random hex id) are used. publicBaseURL may
// be empty, in which case DefaultPublicBaseURL is used.
func NewHandler(store EventStore, invitations InvitationStore, slots SlotStore, links LinkStore, rsvps RsvpStore, membership Membership, identity UserIdentity, enricher GraphEnricher, happenings HappeningCreator, now Clock, newID IDGen, publicBaseURL string, opts ...HandlerOption) *Handler {
	if now == nil {
		now = time.Now
	}
	if newID == nil {
		newID = randomID
	}
	if publicBaseURL == "" {
		publicBaseURL = DefaultPublicBaseURL
	}
	h := &Handler{
		store:            store,
		invitations:      invitations,
		slots:            slots,
		links:            links,
		rsvps:            rsvps,
		membership:       membership,
		identity:         identity,
		enricher:         enricher,
		happenings:       happenings,
		attention:        newNoopAttentionStore(),
		attentionEmitter: NewAttentionEmitterTODO(),
		now:              now,
		newID:            newID,
		publicBaseURL:    publicBaseURL,
	}
	for _, opt := range opts {
		opt(h)
	}
	return h
}

// HandlerOption applies optional configuration to a Handler.
type HandlerOption func(*Handler)

// WithAttentionStore sets the AttentionStore on the Handler.
func WithAttentionStore(s AttentionStore) HandlerOption {
	return func(h *Handler) { h.attention = s }
}

// WithAttentionEmitter sets the AttentionEmitter on the Handler.
func WithAttentionEmitter(e AttentionEmitter) HandlerOption {
	return func(h *Handler) { h.attentionEmitter = e }
}

// InvitationSubmissionAuthorizer applies a stricter rule to a subset of
// invitation links. Ordinary Eventius invitations remain bearer-link capable;
// the Competios adapter uses this hook to require its bound account/guardian.
type InvitationSubmissionAuthorizer interface {
	AuthorizeInvitationSubmission(ctx context.Context, spaceID, happeningID, invitationID, accountID string) error
}

// WithInvitationSubmissionAuthorizer applies an additional authorization check
// before a per-invitee RSVP is persisted.
func WithInvitationSubmissionAuthorizer(authorizer InvitationSubmissionAuthorizer) HandlerOption {
	return func(h *Handler) { h.attendanceAuthorizer = authorizer }
}

func randomID() string {
	var b [12]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// Register mounts the event routes onto mux. Routes match the frozen contract.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /v0/api4eventius/spaces/{spaceID}/events", h.createEvent)
	mux.HandleFunc("GET /v0/api4eventius/spaces/{spaceID}/events", h.listEvents)
	mux.HandleFunc("GET /v0/api4eventius/spaces/{spaceID}/events/{eventID}", h.getEvent)
	mux.HandleFunc("PUT /v0/api4eventius/spaces/{spaceID}/events/{eventID}", h.updateEvent)
	mux.HandleFunc("POST /v0/api4eventius/spaces/{spaceID}/events/{eventID}/cancel", h.cancelEvent)
	// duplicateEvent creates a copy of the event one week forward.
	// Host-only. (feature: organiser-wedge/repeat-event, task-1)
	mux.HandleFunc("POST /v0/api4eventius/spaces/{spaceID}/events/{eventID}/duplicate", h.duplicateEvent)
	mux.HandleFunc("POST /v0/api4eventius/spaces/{spaceID}/events/{eventID}/invitations", h.addInvitee)
	mux.HandleFunc("GET /v0/api4eventius/spaces/{spaceID}/events/{eventID}/invitations", h.listInvitations)
	mux.HandleFunc("POST /v0/api4eventius/spaces/{spaceID}/events/{eventID}/slots", h.defineSlot)
	mux.HandleFunc("GET /v0/api4eventius/spaces/{spaceID}/events/{eventID}/slots", h.listSlots)
	mux.HandleFunc("POST /v0/api4eventius/spaces/{spaceID}/events/{eventID}/slots/{slotID}/claim", h.claimSlot)
	mux.HandleFunc("POST /v0/api4eventius/spaces/{spaceID}/events/{eventID}/slots/{slotID}/release", h.releaseSlot)
	mux.HandleFunc("POST /v0/api4eventius/spaces/{spaceID}/events/{eventID}/invitations/{invitationID}/link", h.issueInviteeLink)
	mux.HandleFunc("POST /v0/api4eventius/spaces/{spaceID}/events/{eventID}/open-link", h.issueOpenLink)
	// resolveToken is PUBLIC: no bearer, no membership — token possession is the gate.
	mux.HandleFunc("GET /v0/api4eventius/rsvp/{token}", h.resolveToken)
	// submitRsvp is PUBLIC: token-gated, no auth required (anonymous allowed).
	mux.HandleFunc("POST /v0/api4eventius/rsvp/{token}", h.submitRsvp)
	// updateRsvp is PUBLIC: token-gated, keyed by rsvpID (lets an open-link
	// responder change their RSVP while the event is open).
	mux.HandleFunc("PUT /v0/api4eventius/rsvp/{token}/{rsvpID}", h.updateRsvp)
	mux.HandleFunc("GET /v0/api4eventius/spaces/{spaceID}/events/{eventID}/rsvps", h.listRsvps)
	// Host overview and attention endpoints.
	mux.HandleFunc("GET /v0/api4eventius/spaces/{spaceID}/overview", h.listUpcomingEvents)
	mux.HandleFunc("GET /v0/api4eventius/spaces/{spaceID}/attention", h.listOpenAttention)
}

// --- request bodies (match the wire contract) ---

type createEventRequest struct {
	Title           string    `json:"title"`
	Start           time.Time `json:"start"`
	Location        string    `json:"location"`
	Description     string    `json:"description,omitempty"`
	DurationMinutes int       `json:"durationMinutes,omitempty"`
	// Vertical routes the occasion (occasion-family §4b) and selects the response
	// identity mode via the verticals registry. Optional; empty creates a plain
	// engine event. When set it must be a known vertical.
	Vertical string `json:"vertical,omitempty"`
	// Label is the occasion's free-text celebration label (open string). Optional.
	Label           string `json:"label,omitempty"`
	MinParticipants *int   `json:"minParticipants,omitempty"`
	// Capacity is the optional maximum confirmed yes-headcount. 0 or absent = uncapped.
	// (feature: organiser-wedge/event-capacity)
	Capacity *int `json:"capacity,omitempty"`
}

// createEventResponse is returned on a successful create. The frontend reads the
// event itself Firestore-direct (happening + overlay); the create response only
// needs to identify the new happening so the UI can navigate to it.
type createEventResponse struct {
	ID string `json:"id"`
}

type updateEventRequest struct {
	Title           *string    `json:"title,omitempty"`
	Start           *time.Time `json:"start,omitempty"`
	Location        *string    `json:"location,omitempty"`
	Description     *string    `json:"description,omitempty"`
	MinParticipants *int       `json:"minParticipants,omitempty"`
	// Capacity is the optional maximum confirmed yes-headcount. 0 = uncapped.
	// (feature: organiser-wedge/event-capacity)
	Capacity *int `json:"capacity,omitempty"`
}

// --- handlers ---

// createEvent creates an eventius-hosted event: a single Calendarius happening
// (via the HappeningCreator port) plus the eventius overlay marking it as an
// event. Reads are Firestore-direct, so the response carries only the new
// happeningID. The caller must be a member of the space.
func (h *Handler) createEvent(w http.ResponseWriter, r *http.Request) {
	spaceID := r.PathValue("spaceID")
	userID, _ := h.caller(r) // CreateEvent maps an empty userID to ErrUnauthorized

	var body createEventRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	if strings.TrimSpace(body.Title) == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "title is required")
		return
	}
	if strings.TrimSpace(body.Location) == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "location is required")
		return
	}
	// A declared vertical must be one the engine knows (it routes the occasion and
	// selects the response identity mode). An empty vertical is a plain engine
	// event and is allowed.
	if body.Vertical != "" && !IsKnownVertical(body.Vertical) {
		writeError(w, http.StatusBadRequest, "bad_request", "unknown vertical")
		return
	}
	if body.MinParticipants != nil && *body.MinParticipants < 0 {
		writeError(w, http.StatusBadRequest, "bad_request", "minParticipants must be >= 0")
		return
	}
	if body.Capacity != nil && *body.Capacity < 0 {
		writeError(w, http.StatusBadRequest, "bad_request", "capacity must be >= 0")
		return
	}

	spec := HappeningSpec{
		Title:           body.Title,
		Start:           body.Start.UTC(),
		Location:        body.Location,
		DurationMinutes: body.DurationMinutes,
		Vertical:        body.Vertical,
		Label:           body.Label,
	}
	happeningID, err := CreateEvent(r.Context(), h.membership, h.happenings, userID, spaceID, spec)
	switch {
	case errors.Is(err, ErrUnauthorized):
		writeError(w, http.StatusUnauthorized, "unauthorized", "missing or invalid bearer token")
		return
	case errors.Is(err, ErrForbidden):
		writeError(w, http.StatusForbidden, "forbidden", "caller is not a member of the space")
		return
	case err != nil:
		writeError(w, http.StatusInternalServerError, "internal", "failed to create event")
		return
	}
	writeJSON(w, http.StatusCreated, createEventResponse{ID: happeningID})
}

// listEvents returns all events of the space (active and cancelled) ordered
// most-recent-first by start. The caller must be a member of the space.
func (h *Handler) listEvents(w http.ResponseWriter, r *http.Request) {
	spaceID := r.PathValue("spaceID")

	if !h.requireMember(w, r, spaceID) {
		return
	}

	events, err := h.store.ListBySpace(r.Context(), spaceID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "failed to list events")
		return
	}
	writeJSON(w, http.StatusOK, events)
}

func (h *Handler) getEvent(w http.ResponseWriter, r *http.Request) {
	spaceID := r.PathValue("spaceID")
	eventID := r.PathValue("eventID")
	userID, ok := h.caller(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "missing or invalid bearer token")
		return
	}
	member, err := h.membership.IsMember(r.Context(), userID, spaceID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "membership check failed")
		return
	}
	if !member {
		writeError(w, http.StatusForbidden, "forbidden", "caller is not a member of the space")
		return
	}

	e, err := h.store.Get(r.Context(), spaceID, eventID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "event not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal", "failed to read event")
		return
	}
	writeJSON(w, http.StatusOK, e)
}

func (h *Handler) updateEvent(w http.ResponseWriter, r *http.Request) {
	spaceID := r.PathValue("spaceID")
	eventID := r.PathValue("eventID")

	e, ok := h.loadForHostMutation(w, r, spaceID, eventID)
	if !ok {
		return
	}

	var body updateEventRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	if body.Title != nil {
		if strings.TrimSpace(*body.Title) == "" {
			writeError(w, http.StatusBadRequest, "bad_request", "title must not be empty")
			return
		}
		e.Title = *body.Title
	}
	if body.Location != nil {
		if strings.TrimSpace(*body.Location) == "" {
			writeError(w, http.StatusBadRequest, "bad_request", "location must not be empty")
			return
		}
		e.Location = *body.Location
	}
	if body.Start != nil {
		e.Start = body.Start.UTC()
	}
	if body.Description != nil {
		e.Description = *body.Description
	}
	if body.MinParticipants != nil {
		if *body.MinParticipants < 0 {
			writeError(w, http.StatusBadRequest, "bad_request", "minParticipants must be >= 0")
			return
		}
		e.MinParticipants = *body.MinParticipants
	}
	if body.Capacity != nil {
		if *body.Capacity < 0 {
			writeError(w, http.StatusBadRequest, "bad_request", "capacity must be >= 0")
			return
		}
		e.Capacity = *body.Capacity
	}
	e.UpdatedAt = h.now().UTC()

	if err := h.store.Update(r.Context(), e); err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "failed to update event")
		return
	}
	writeJSON(w, http.StatusOK, e)
}

func (h *Handler) cancelEvent(w http.ResponseWriter, r *http.Request) {
	spaceID := r.PathValue("spaceID")
	eventID := r.PathValue("eventID")

	e, ok := h.loadForHostMutation(w, r, spaceID, eventID)
	if !ok {
		return
	}

	e.Status = StatusCancelled
	e.UpdatedAt = h.now().UTC()

	if err := h.store.Update(r.Context(), e); err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "failed to cancel event")
		return
	}
	writeJSON(w, http.StatusOK, e)
}

// addInviteeRequest is the body of POST .../invitations. Exactly one of
// familySpaceID / contactID must be set, matching inviteeType. No name or
// contact detail is accepted — only the id.
type addInviteeRequest struct {
	InviteeType   InviteeType `json:"inviteeType"`
	FamilySpaceID string      `json:"familySpaceID,omitempty"`
	ContactID     string      `json:"contactID,omitempty"`
}

// addInvitee records a family or person invitee against the event by reference.
// Host-only: the caller must be the event creator.
func (h *Handler) addInvitee(w http.ResponseWriter, r *http.Request) {
	spaceID := r.PathValue("spaceID")
	eventID := r.PathValue("eventID")

	if _, ok := h.loadForHostMutation(w, r, spaceID, eventID); !ok {
		return
	}

	var body addInviteeRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}

	switch body.InviteeType {
	case InviteeFamily:
		if body.FamilySpaceID == "" {
			writeError(w, http.StatusBadRequest, "bad_request", "familySpaceID is required for a family invitee")
			return
		}
		if body.ContactID != "" {
			writeError(w, http.StatusBadRequest, "bad_request", "contactID must not be set for a family invitee")
			return
		}
	case InviteePerson:
		if body.ContactID == "" {
			writeError(w, http.StatusBadRequest, "bad_request", "contactID is required for a person invitee")
			return
		}
		if body.FamilySpaceID != "" {
			writeError(w, http.StatusBadRequest, "bad_request", "familySpaceID must not be set for a person invitee")
			return
		}
	default:
		writeError(w, http.StatusBadRequest, "bad_request", "inviteeType must be \"family\" or \"person\"")
		return
	}

	inv := Invitation{
		ID:            h.newID(),
		InviteeType:   body.InviteeType,
		FamilySpaceID: body.FamilySpaceID,
		ContactID:     body.ContactID,
		CreatedAt:     h.now().UTC(),
	}
	if err := h.invitations.Create(r.Context(), spaceID, eventID, inv); err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "failed to persist invitation")
		return
	}
	writeJSON(w, http.StatusCreated, inv)
}

// listInvitations returns the event's invitations. The caller must be a member
// of the space.
func (h *Handler) listInvitations(w http.ResponseWriter, r *http.Request) {
	spaceID := r.PathValue("spaceID")
	eventID := r.PathValue("eventID")

	userID, ok := h.caller(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "missing or invalid bearer token")
		return
	}
	member, err := h.membership.IsMember(r.Context(), userID, spaceID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "membership check failed")
		return
	}
	if !member {
		writeError(w, http.StatusForbidden, "forbidden", "caller is not a member of the space")
		return
	}

	invitations, err := h.invitations.ListByEvent(r.Context(), spaceID, eventID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "failed to list invitations")
		return
	}
	writeJSON(w, http.StatusOK, invitations)
}

// --- bring-along slots ---

type defineSlotRequest struct {
	Label string `json:"label"`
	Note  string `json:"note,omitempty"`
}

type claimSlotRequest struct {
	Ref   string `json:"ref"`
	Label string `json:"label"`
}

type releaseSlotRequest struct {
	Ref string `json:"ref"`
}

// defineSlot adds a bring-along slot to the event. Host-only.
func (h *Handler) defineSlot(w http.ResponseWriter, r *http.Request) {
	spaceID := r.PathValue("spaceID")
	eventID := r.PathValue("eventID")

	if _, ok := h.loadForHostMutation(w, r, spaceID, eventID); !ok {
		return
	}

	var body defineSlotRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	if strings.TrimSpace(body.Label) == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "label is required")
		return
	}

	slot := BringAlongSlot{
		ID:        h.newID(),
		Label:     body.Label,
		Note:      body.Note,
		CreatedAt: h.now().UTC(),
	}
	if err := h.slots.Create(r.Context(), spaceID, eventID, slot); err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "failed to persist slot")
		return
	}
	writeJSON(w, http.StatusCreated, slot)
}

// listSlots returns the event's slots (open and claimed). Space member.
func (h *Handler) listSlots(w http.ResponseWriter, r *http.Request) {
	spaceID := r.PathValue("spaceID")
	eventID := r.PathValue("eventID")

	if !h.requireMember(w, r, spaceID) {
		return
	}

	slots, err := h.slots.ListByEvent(r.Context(), spaceID, eventID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "failed to list slots")
		return
	}
	writeJSON(w, http.StatusOK, slots)
}

// claimSlot claims an open slot for the requesting claimant. If the slot is
// already claimed it returns 409 and the existing claimant is unchanged.
func (h *Handler) claimSlot(w http.ResponseWriter, r *http.Request) {
	spaceID := r.PathValue("spaceID")
	eventID := r.PathValue("eventID")
	slotID := r.PathValue("slotID")

	if !h.requireMember(w, r, spaceID) {
		return
	}

	var body claimSlotRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	if strings.TrimSpace(body.Ref) == "" || strings.TrimSpace(body.Label) == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "ref and label are required")
		return
	}

	slot, err := h.slots.Claim(r.Context(), spaceID, eventID, slotID, SlotClaimant(body))
	switch {
	case errors.Is(err, ErrSlotNotFound):
		writeError(w, http.StatusNotFound, "not_found", "slot not found")
		return
	case errors.Is(err, ErrAlreadyClaimed):
		writeError(w, http.StatusConflict, "conflict", "slot is already claimed")
		return
	case err != nil:
		writeError(w, http.StatusInternalServerError, "internal", "failed to claim slot")
		return
	}
	writeJSON(w, http.StatusOK, slot)
}

// releaseSlot returns a claimed slot to open. Only the claiming ref may release;
// a mismatch (or an unclaimed slot) is rejected with 403.
func (h *Handler) releaseSlot(w http.ResponseWriter, r *http.Request) {
	spaceID := r.PathValue("spaceID")
	eventID := r.PathValue("eventID")
	slotID := r.PathValue("slotID")

	if !h.requireMember(w, r, spaceID) {
		return
	}

	var body releaseSlotRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	if strings.TrimSpace(body.Ref) == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "ref is required")
		return
	}

	slot, err := h.slots.Release(r.Context(), spaceID, eventID, slotID, body.Ref)
	switch {
	case errors.Is(err, ErrSlotNotFound):
		writeError(w, http.StatusNotFound, "not_found", "slot not found")
		return
	case errors.Is(err, ErrNotClaimant):
		writeError(w, http.StatusForbidden, "forbidden", "only the claiming ref may release this slot")
		return
	case err != nil:
		writeError(w, http.StatusInternalServerError, "internal", "failed to release slot")
		return
	}
	writeJSON(w, http.StatusOK, slot)
}

// requireMember authenticates the caller and enforces space membership. On any
// failure it writes the error response and returns false.
func (h *Handler) requireMember(w http.ResponseWriter, r *http.Request, spaceID string) bool {
	userID, ok := h.caller(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "missing or invalid bearer token")
		return false
	}
	member, err := h.membership.IsMember(r.Context(), userID, spaceID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "membership check failed")
		return false
	}
	if !member {
		writeError(w, http.StatusForbidden, "forbidden", "caller is not a member of the space")
		return false
	}
	return true
}

// loadForHostMutation authenticates the caller, loads the event, and enforces
// the host-only rule (caller must equal event.CreatedBy). On any failure it
// writes the appropriate error response and returns ok=false; the caller must
// not mutate or persist in that case (the event is left unchanged).
func (h *Handler) loadForHostMutation(w http.ResponseWriter, r *http.Request, spaceID, eventID string) (Event, bool) {
	userID, ok := h.caller(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "missing or invalid bearer token")
		return Event{}, false
	}

	e, err := h.store.Get(r.Context(), spaceID, eventID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "event not found")
			return Event{}, false
		}
		writeError(w, http.StatusInternalServerError, "internal", "failed to read event")
		return Event{}, false
	}

	if e.CreatedBy != userID {
		writeError(w, http.StatusForbidden, "forbidden", "only the host can modify this event")
		return Event{}, false
	}
	return e, true
}

// caller extracts the authenticated userID from the Authorization header.
func (h *Handler) caller(r *http.Request) (string, bool) {
	token := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
	return h.identity.UserID(r.Context(), token)
}

// --- response helpers ---

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]string{"code": code, "message": message})
}

// EventWithRollup wraps an Event with its computed RSVP rollup for the host overview.
type EventWithRollup struct {
	Event
	Rollup RsvpRollup `json:"rollup"`
}

// listUpcomingEvents returns EventWithRollup for events starting within the
// horizon (default 30 days). The caller must be a member of the space.
func (h *Handler) listUpcomingEvents(w http.ResponseWriter, r *http.Request) {
	spaceID := r.PathValue("spaceID")

	if !h.requireMember(w, r, spaceID) {
		return
	}

	horizon := 30 * 24 * time.Hour
	if q := r.URL.Query().Get("horizon"); q != "" {
		if d, err := time.ParseDuration(q); err == nil {
			horizon = d
		}
	}

	events, err := h.store.ListUpcoming(r.Context(), spaceID, h.now(), horizon)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "failed to list events")
		return
	}

	result := make([]EventWithRollup, 0, len(events))
	for _, e := range events {
		rsvps, err := h.rsvps.ListByEvent(r.Context(), spaceID, e.ID)
		if err != nil {
			rsvps = nil // best-effort
		}
		rollup := ComputeRollupWithCapacity(rsvps, e.MinParticipants, e.Capacity)

		// Count open attention items for this event.
		items, err := h.attention.ListByEvent(r.Context(), spaceID, e.ID)
		if err == nil {
			openCount := 0
			for _, item := range items {
				if item.ResolvedAt == nil {
					openCount++
				}
			}
			rollup.OpenAttention = openCount
		}

		result = append(result, EventWithRollup{Event: e, Rollup: rollup})
	}
	writeJSON(w, http.StatusOK, result)
}

// listOpenAttention returns open attention items for the space. The caller must
// be a member of the space.
func (h *Handler) listOpenAttention(w http.ResponseWriter, r *http.Request) {
	spaceID := r.PathValue("spaceID")

	if !h.requireMember(w, r, spaceID) {
		return
	}

	items, err := h.attention.ListOpenBySpace(r.Context(), spaceID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "failed to list attention items")
		return
	}
	writeJSON(w, http.StatusOK, items)
}
