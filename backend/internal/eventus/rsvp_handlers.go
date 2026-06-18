package eventus

import (
	"encoding/json"
	"errors"
	"net/http"
)

// submitRsvpRequest is the body of POST /api4eventus/rsvp/{token} (typespec
// SubmitRsvpRequest). Headcounts are zeroed by the handler when status == no.
type submitRsvpRequest struct {
	Status   RsvpStatus `json:"status"`
	Adults   int32      `json:"adults"`
	Children int32      `json:"children"`
	Dietary  string     `json:"dietary,omitempty"`
	Comment  string     `json:"comment,omitempty"`
}

// submitRsvp records an RSVP against a link token. PUBLIC — no auth required
// (anonymous). If a valid bearer token IS supplied the RSVP is recorded as an
// account submission (viaAccount=true); an absent/invalid token is allowed and
// yields viaAccount=false. Submitting NEVER grants the responder any membership
// or role in the host's space — there is deliberately no membership-mutation
// call here, so attend-not-join holds by construction. (AC:
// rsvp-full-fields-captured, no-rsvp-zeroes-headcount, rsvp-does-not-join-space)
func (h *Handler) submitRsvp(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")

	link, err := h.links.Resolve(r.Context(), token)
	if err != nil {
		if errors.Is(err, ErrLinkNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "link not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal", "failed to resolve link")
		return
	}

	e, err := h.store.Get(r.Context(), link.SpaceID, link.EventID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "event not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal", "failed to read event")
		return
	}
	if e.Status != StatusActive {
		writeError(w, http.StatusConflict, "conflict", "event closed")
		return
	}

	var body submitRsvpRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	switch body.Status {
	case RsvpYes, RsvpNo, RsvpMaybe:
	default:
		writeError(w, http.StatusBadRequest, "bad_request", "status must be \"yes\", \"no\" or \"maybe\"")
		return
	}

	adults, children := body.Adults, body.Children
	if body.Status == RsvpNo {
		// A non-attendance never contributes a headcount, whatever was submitted.
		adults, children = 0, 0
	}

	// viaAccount is true only when a valid bearer identity is present. An absent
	// or invalid token is allowed (anonymous) and yields false — never rejected.
	_, viaAccount := h.caller(r)

	// Key an invitee-link RSVP deterministically by its invitation so one current
	// RSVP exists per invitation; an open-link RSVP gets a fresh id.
	rsvpID := h.newID()
	invitationID := ""
	if link.Kind == LinkInvitee {
		rsvpID = link.InvitationID
		invitationID = link.InvitationID
	}

	rsvp := Rsvp{
		ID:           rsvpID,
		InvitationID: invitationID,
		Status:       body.Status,
		Adults:       adults,
		Children:     children,
		Dietary:      body.Dietary,
		Comment:      body.Comment,
		ViaAccount:   viaAccount,
		SubmittedAt:  h.now().UTC(),
	}
	if err := h.rsvps.Create(r.Context(), link.SpaceID, link.EventID, rsvp); err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "failed to persist rsvp")
		return
	}
	writeJSON(w, http.StatusCreated, rsvp)
}

// listRsvps returns the event's RSVPs (host view). The caller must be a member
// of the space. (AC: rsvp-full-fields-captured — visible to the host)
func (h *Handler) listRsvps(w http.ResponseWriter, r *http.Request) {
	spaceID := r.PathValue("spaceID")
	eventID := r.PathValue("eventID")

	if !h.requireMember(w, r, spaceID) {
		return
	}

	rsvps, err := h.rsvps.ListByEvent(r.Context(), spaceID, eventID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "failed to list rsvps")
		return
	}
	writeJSON(w, http.StatusOK, rsvps)
}
