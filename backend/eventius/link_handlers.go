package eventius

import (
	"errors"
	"net/http"
	"time"
)

// rsvpLinkResponse is the wire shape of an issued link (typespec RsvpLink).
type rsvpLinkResponse struct {
	Token string   `json:"token"`
	URL   string   `json:"url"`
	Kind  LinkKind `json:"kind"`
}

// rsvpContextResponse is the public resolve payload (typespec RsvpContext). It
// carries only what the RSVP form needs and NEVER any other invitee / the guest
// list. invitationID is set only for an invitee link.
type rsvpContextResponse struct {
	EventTitle    string    `json:"eventTitle"`
	EventStart    time.Time `json:"eventStart"`
	EventLocation string    `json:"eventLocation"`
	Open          bool      `json:"open"`
	Kind          LinkKind  `json:"kind"`
	InvitationID  string    `json:"invitationID,omitempty"`
}

// linkURL builds the shareable RSVP URL for a token.
func (h *Handler) linkURL(token string) string {
	return h.publicBaseURL + "/r/" + token
}

// issueInviteeLink gets-or-creates the unique RSVP link for one invitation.
// Host-only. Re-issuing returns the same token. (AC: per-invitee-link-and-qr-issued)
func (h *Handler) issueInviteeLink(w http.ResponseWriter, r *http.Request) {
	spaceID := r.PathValue("spaceID")
	eventID := r.PathValue("eventID")
	invitationID := r.PathValue("invitationID")

	if _, ok := h.loadForHostMutation(w, r, spaceID, eventID); !ok {
		return
	}

	if _, err := h.invitations.Get(r.Context(), spaceID, eventID, invitationID); err != nil {
		if errors.Is(err, ErrInvitationNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "invitation not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal", "failed to read invitation")
		return
	}

	link, err := h.links.GetOrCreateInvitee(r.Context(), spaceID, eventID, invitationID, h.newID())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "failed to issue link")
		return
	}
	writeJSON(w, http.StatusOK, rsvpLinkResponse{
		Token: link.Token,
		URL:   h.linkURL(link.Token),
		Kind:  link.Kind,
	})
}

// issueOpenLink gets-or-creates the event's single open (shared) link.
// Host-only. Re-issuing returns the same token. (AC: open-link-issued-and-anonymous)
func (h *Handler) issueOpenLink(w http.ResponseWriter, r *http.Request) {
	spaceID := r.PathValue("spaceID")
	eventID := r.PathValue("eventID")

	if _, ok := h.loadForHostMutation(w, r, spaceID, eventID); !ok {
		return
	}

	link, err := h.links.GetOrCreateOpen(r.Context(), spaceID, eventID, h.newID())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "failed to issue link")
		return
	}
	writeJSON(w, http.StatusOK, rsvpLinkResponse{
		Token: link.Token,
		URL:   h.linkURL(link.Token),
		Kind:  link.Kind,
	})
}

// resolveToken resolves a token to its RSVP context. PUBLIC — no bearer, no
// membership; token possession is the gate. The response carries event display
// info + the link kind (+ invitationID for an invitee link) and NEVER the guest
// list. (AC: open-link-issued-and-anonymous)
func (h *Handler) resolveToken(w http.ResponseWriter, r *http.Request) {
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

	resp := rsvpContextResponse{
		EventTitle:    e.Title,
		EventStart:    e.Start,
		EventLocation: e.Location,
		Open:          e.Status == StatusActive,
		Kind:          link.Kind,
	}
	if link.Kind == LinkInvitee {
		resp.InvitationID = link.InvitationID
	}
	writeJSON(w, http.StatusOK, resp)
}
