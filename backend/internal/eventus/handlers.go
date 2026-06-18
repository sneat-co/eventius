package eventus

import (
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
// ports. It implements the operations in typespec/api4eventus.tsp.
type Handler struct {
	store       EventStore
	invitations InvitationStore
	membership  Membership
	identity    UserIdentity
	now         Clock
	newID       IDGen
}

// NewHandler builds a Handler. now and newID may be nil, in which case
// production defaults (wall clock, random hex id) are used.
func NewHandler(store EventStore, invitations InvitationStore, membership Membership, identity UserIdentity, now Clock, newID IDGen) *Handler {
	if now == nil {
		now = time.Now
	}
	if newID == nil {
		newID = randomID
	}
	return &Handler{store: store, invitations: invitations, membership: membership, identity: identity, now: now, newID: newID}
}

func randomID() string {
	var b [12]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// Register mounts the event routes onto mux. Routes match the frozen contract.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api4eventus/spaces/{spaceID}/events", h.createEvent)
	mux.HandleFunc("GET /api4eventus/spaces/{spaceID}/events/{eventID}", h.getEvent)
	mux.HandleFunc("PUT /api4eventus/spaces/{spaceID}/events/{eventID}", h.updateEvent)
	mux.HandleFunc("POST /api4eventus/spaces/{spaceID}/events/{eventID}/cancel", h.cancelEvent)
	mux.HandleFunc("POST /api4eventus/spaces/{spaceID}/events/{eventID}/invitations", h.addInvitee)
	mux.HandleFunc("GET /api4eventus/spaces/{spaceID}/events/{eventID}/invitations", h.listInvitations)
}

// --- request bodies (match the wire contract) ---

type createEventRequest struct {
	Title       string    `json:"title"`
	Start       time.Time `json:"start"`
	Location    string    `json:"location"`
	Description string    `json:"description,omitempty"`
}

type updateEventRequest struct {
	Title       *string    `json:"title,omitempty"`
	Start       *time.Time `json:"start,omitempty"`
	Location    *string    `json:"location,omitempty"`
	Description *string    `json:"description,omitempty"`
}

// --- handlers ---

func (h *Handler) createEvent(w http.ResponseWriter, r *http.Request) {
	spaceID := r.PathValue("spaceID")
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

	now := h.now().UTC()
	e := Event{
		ID:          h.newID(),
		SpaceID:     spaceID,
		Title:       body.Title,
		Start:       body.Start.UTC(),
		Location:    body.Location,
		Description: body.Description,
		Status:      StatusActive,
		CreatedAt:   now,
		UpdatedAt:   now,
		CreatedBy:   userID,
	}
	if err := h.store.Create(r.Context(), e); err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "failed to persist event")
		return
	}
	writeJSON(w, http.StatusCreated, e)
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
