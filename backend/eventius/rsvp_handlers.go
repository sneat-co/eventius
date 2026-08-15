package eventius

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
)

// submitRsvpRequest is the body of POST /api4eventius/rsvp/{token} (typespec
// SubmitRsvpRequest). Headcounts are zeroed by the handler when status == no.
type submitRsvpRequest struct {
	Status   RsvpStatus `json:"status"`
	Adults   int32      `json:"adults"`
	Children int32      `json:"children"`
	Dietary  string     `json:"dietary,omitempty"`
	Comment  string     `json:"comment,omitempty"`
	// SelfIdentifiedName is REQUIRED for an open-link token (the responder
	// self-identifies); ignored for a per-invitee token (attribution comes from
	// the invitation).
	SelfIdentifiedName       string `json:"selfIdentifiedName,omitempty"`
	SelfIdentifiedFamilyName string `json:"selfIdentifiedFamilyName,omitempty"`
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

	body, ok := decodeRsvpBody(w, r)
	if !ok {
		return
	}

	// An open-link response carries no invitation, so the responder MUST
	// self-identify; a per-invitee response is attributed by its invitation and
	// ignores any self-identified name.
	selfName, selfFamily := "", ""
	if link.Kind == LinkOpen {
		if strings.TrimSpace(body.SelfIdentifiedName) == "" {
			writeError(w, http.StatusBadRequest, "bad_request", "selfIdentifiedName is required for an open link")
			return
		}
		selfName = body.SelfIdentifiedName
		selfFamily = body.SelfIdentifiedFamilyName
	}

	adults, children := headcount(body.Status, body.Adults, body.Children)

	// viaAccount is true only when a valid bearer identity is present. An absent
	// or invalid token is allowed (anonymous) and yields false — never rejected.
	responderUserID, viaAccount := h.caller(r)
	if link.Kind == LinkInvitee && h.attendanceAuthorizer != nil {
		if err := h.attendanceAuthorizer.AuthorizeInvitationSubmission(r.Context(), link.SpaceID, link.EventID, link.InvitationID, responderUserID); err != nil {
			if errors.Is(err, ErrAttendanceForbidden) {
				writeError(w, http.StatusForbidden, "forbidden", "sign in with the invited account or guardian to RSVP for attendance")
				return
			}
			if errors.Is(err, ErrAttendanceNotFound) {
				writeError(w, http.StatusConflict, "conflict", "attendance invitation is no longer open")
				return
			}
			writeError(w, http.StatusInternalServerError, "internal", "failed to authorize attendance RSVP")
			return
		}
	}

	// RSVP keying (plan-time decision (c)):
	//   - invitee link: key by the invitation, so one current RSVP exists per
	//     invitation and a re-submit overwrites the invitee's prior RSVP rather
	//     than duplicating it.
	//   - open link: key by (linkToken, normalized(selfIdentifiedName +
	//     selfIdentifiedFamilyName)) so the SAME self-identified person re-POSTing
	//     via the SAME open link updates their record rather than duplicating,
	//     while two different names on the same open link stay distinct. See
	//     openRsvpID for the normalization.
	rsvpID := openRsvpID(link.Token, selfName, selfFamily)
	invitationID := ""
	if link.Kind == LinkInvitee {
		rsvpID = link.InvitationID
		invitationID = link.InvitationID
	}

	// Load prevRsvps before write for attention recomputation.
	prevRsvps, _ := h.rsvps.ListByEvent(r.Context(), link.SpaceID, link.EventID)

	// Capacity enforcement: a yes response whose headcount would push the total
	// confirmed yes-headcount over the event cap is rejected. The existing RSVP
	// for this responder (if any) is excluded from the baseline count before
	// checking, so lowering a yes or switching away from yes is always accepted.
	// (feature: organiser-wedge/event-capacity)
	if err := checkCapacity(e.Capacity, prevRsvps, rsvpID, body.Status, adults, children); err != nil {
		writeError(w, http.StatusConflict, "event_full", "event is full: yes headcount would exceed capacity")
		return
	}

	rsvp := Rsvp{
		ID:                       rsvpID,
		InvitationID:             invitationID,
		SelfIdentifiedName:       selfName,
		SelfIdentifiedFamilyName: selfFamily,
		Status:                   body.Status,
		Adults:                   adults,
		Children:                 children,
		Dietary:                  body.Dietary,
		Comment:                  body.Comment,
		ViaAccount:               viaAccount,
		SubmittedAt:              h.now().UTC(),
	}
	if err := h.rsvps.Create(r.Context(), link.SpaceID, link.EventID, rsvp); err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "failed to persist rsvp")
		return
	}

	// Recompute attention best-effort (never fails the RSVP).
	newRsvps := append(filterRsvp(prevRsvps, rsvpID), rsvp)
	h.recomputeAttention(r.Context(), link.SpaceID, link.EventID, e, prevRsvps, newRsvps)

	// Account path only: enrich the relationship graph with a host↔responder
	// event-attendance edge. The anonymous path (no bearer identity) never does
	// this. Enrichment is best-effort — the RSVP is already persisted, so an
	// enrichment failure is logged and ignored rather than failing the RSVP.
	// This adds a graph edge only; it NEVER grants space membership.
	if viaAccount {
		req := RecordAttendanceRequest{
			HostSpaceID:      link.SpaceID,
			EventID:          link.EventID,
			ResponderUserID:  responderUserID,
			Answer:           rsvp.Status,
			GuestDisplayName: rsvpDisplayName(rsvp),
		}
		if err := h.enricher.RecordAttendance(r.Context(), req); err != nil {
			log.Printf("eventius: failed to record attendance edge for event %q responder %q: %v", link.EventID, responderUserID, err)
		}
	}

	writeJSON(w, http.StatusCreated, rsvp)
}

// updateRsvp replaces a previously-submitted RSVP while the event is open. It
// targets the RSVP by its rsvpID (so an open-link response can be changed) and
// applies the same no→zero-headcount rule. Rejected with 409 once the event is
// cancelled; 404 if the rsvpID doesn't exist for that token's event. PUBLIC —
// token-gated, no auth required. (AC: rsvp-can-be-changed)
func (h *Handler) updateRsvp(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	rsvpID := r.PathValue("rsvpID")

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

	existing, err := h.rsvps.Get(r.Context(), link.SpaceID, link.EventID, rsvpID)
	if err != nil {
		if errors.Is(err, ErrRsvpNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "rsvp not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal", "failed to read rsvp")
		return
	}

	body, ok := decodeRsvpBody(w, r)
	if !ok {
		return
	}

	adults, children := headcount(body.Status, body.Adults, body.Children)

	// viaAccount reflects this submission; attribution (invitationID and any
	// self-identified name) is preserved from the original RSVP.
	_, viaAccount := h.caller(r)
	if link.Kind == LinkInvitee && h.attendanceAuthorizer != nil {
		responderUserID, _ := h.caller(r)
		if err := h.attendanceAuthorizer.AuthorizeInvitationSubmission(r.Context(), link.SpaceID, link.EventID, link.InvitationID, responderUserID); err != nil {
			if errors.Is(err, ErrAttendanceForbidden) {
				writeError(w, http.StatusForbidden, "forbidden", "sign in with the invited account or guardian to RSVP for attendance")
				return
			}
			if errors.Is(err, ErrAttendanceNotFound) {
				writeError(w, http.StatusConflict, "conflict", "attendance invitation is no longer open")
				return
			}
			writeError(w, http.StatusInternalServerError, "internal", "failed to authorize attendance RSVP")
			return
		}
	}

	updated := Rsvp{
		ID:                       existing.ID,
		InvitationID:             existing.InvitationID,
		SelfIdentifiedName:       existing.SelfIdentifiedName,
		SelfIdentifiedFamilyName: existing.SelfIdentifiedFamilyName,
		Status:                   body.Status,
		Adults:                   adults,
		Children:                 children,
		Dietary:                  body.Dietary,
		Comment:                  body.Comment,
		ViaAccount:               viaAccount,
		SubmittedAt:              h.now().UTC(),
	}

	// Load prevRsvps (contains old version) before write for attention recomputation.
	prevRsvps, _ := h.rsvps.ListByEvent(r.Context(), link.SpaceID, link.EventID)

	// Capacity enforcement on update: same rule as on submit. The existing RSVP
	// is identified by rsvpID and excluded from the baseline so the responder can
	// lower their headcount or switch to yes without double-counting themselves.
	// (feature: organiser-wedge/event-capacity)
	if err := checkCapacity(e.Capacity, prevRsvps, rsvpID, body.Status, adults, children); err != nil {
		writeError(w, http.StatusConflict, "event_full", "event is full: yes headcount would exceed capacity")
		return
	}

	if err := h.rsvps.Update(r.Context(), link.SpaceID, link.EventID, updated); err != nil {
		if errors.Is(err, ErrRsvpNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "rsvp not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal", "failed to update rsvp")
		return
	}

	// Build newRsvps by replacing old with updated.
	newRsvps := append(filterRsvp(prevRsvps, rsvpID), updated)
	h.recomputeAttention(r.Context(), link.SpaceID, link.EventID, e, prevRsvps, newRsvps)

	writeJSON(w, http.StatusOK, updated)
}

// recomputeAttention evaluates attention transitions and applies actions
// best-effort (never fails the RSVP call). All errors are logged and swallowed.
func (h *Handler) recomputeAttention(ctx context.Context, spaceID, eventID string, event Event, prevRsvps, newRsvps []Rsvp) {
	// Use recover to ensure we never panic-out of the RSVP handler.
	defer func() {
		if r := recover(); r != nil {
			log.Printf("eventius: attention recomputation panicked for event %q: %v", eventID, r)
		}
	}()

	prevRollup := ComputeRollupWithCapacity(prevRsvps, event.MinParticipants, event.Capacity)
	newRollup := ComputeRollupWithCapacity(newRsvps, event.MinParticipants, event.Capacity)
	actions := EvaluateAttention(event, newRollup, prevRollup, h.now())

	for _, action := range actions {
		if action.Resolve {
			if err := h.attention.ResolveAttention(ctx, spaceID, eventID, action.Kind, h.now()); err != nil {
				log.Printf("eventius: failed to resolve attention for event %q kind %q: %v", eventID, action.Kind, err)
			}
		} else {
			item := AttentionItem{
				ID:      attentionID(spaceID, eventID, string(action.Kind)),
				SpaceID: spaceID,
				EventID: eventID,
				Kind:    action.Kind,
				Detail:  action.Detail,
				At:      h.now(),
			}
			if err := h.attention.CreateAttention(ctx, item); err != nil {
				log.Printf("eventius: failed to create attention item for event %q: %v", eventID, err)
			}
			if err := h.attentionEmitter.Emit(ctx, item); err != nil {
				log.Printf("eventius: attention emitter failed for event %q: %v", eventID, err)
			}
		}
	}
}

// attentionID produces a deterministic id for an attention item, keyed by
// (spaceID, eventID, kind) so create-and-resolve pairs match.
func attentionID(spaceID, eventID, kind string) string {
	sum := sha256.Sum256([]byte("attention|" + spaceID + "|" + eventID + "|" + kind))
	return "att-" + hex.EncodeToString(sum[:12])
}

// filterRsvp returns a copy of rsvps excluding any entry with the given id.
func filterRsvp(rsvps []Rsvp, excludeID string) []Rsvp {
	result := make([]Rsvp, 0, len(rsvps))
	for _, r := range rsvps {
		if r.ID != excludeID {
			result = append(result, r)
		}
	}
	return result
}

// decodeRsvpBody decodes and validates the shared SubmitRsvpRequest body. On any
// failure it writes the error response and returns ok=false.
func decodeRsvpBody(w http.ResponseWriter, r *http.Request) (submitRsvpRequest, bool) {
	var body submitRsvpRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return submitRsvpRequest{}, false
	}
	if !body.Status.IsValid() {
		writeError(w, http.StatusBadRequest, "bad_request", "status must be \"yes\", \"no\" or \"maybe\"")
		return submitRsvpRequest{}, false
	}
	return body, true
}

// rsvpDisplayName builds the responder's display name from the RSVP's
// self-identified fields (open-link path). It returns "" for an invitee-link
// RSVP, whose name is not carried on the RSVP (it lives in the host's
// spaceus/contactus, keyed by the invitation) and must be resolved host-side.
func rsvpDisplayName(rsvp Rsvp) string {
	return strings.TrimSpace(rsvp.SelfIdentifiedName + " " + rsvp.SelfIdentifiedFamilyName)
}

// headcount applies the no→zero rule: a non-attendance never contributes a
// headcount, whatever was submitted.
func headcount(status RsvpStatus, adults, children int32) (int32, int32) {
	if status == RsvpNo {
		return 0, 0
	}
	return adults, children
}

// CheckCapacityForTest exposes checkCapacity for white-box unit tests in the
// eventius_test package. Production code uses checkCapacity directly.
func CheckCapacityForTest(capacity int, rsvps []Rsvp, prevRsvpID string, status RsvpStatus, adults, children int32) error {
	return checkCapacity(capacity, rsvps, prevRsvpID, status, adults, children)
}

// checkCapacity enforces the event capacity cap for a yes response. It returns
// ErrEventFull when the new yes headcount (newAdults+newChildren) would push the
// total confirmed headcount over the cap.
//
// prevRsvpID is the ID of the previous RSVP for this responder ("" when
// submitting for the first time). Its contribution is subtracted before adding
// the new one, so lowering an existing yes or switching away from yes is always
// accepted. capacity=0 means uncapped; newStatus != yes is always accepted.
// (feature: organiser-wedge/event-capacity)
func checkCapacity(capacity int, existingRsvps []Rsvp, prevRsvpID string, newStatus RsvpStatus, newAdults, newChildren int32) error {
	if capacity <= 0 || newStatus != RsvpYes {
		return nil
	}
	current := 0
	for _, r := range existingRsvps {
		if r.Status == RsvpYes && r.ID != prevRsvpID {
			current += int(r.Adults) + int(r.Children)
		}
	}
	if current+int(newAdults)+int(newChildren) > capacity {
		return ErrEventFull
	}
	return nil
}

// openRsvpID derives the deterministic RSVP id for an open-link response, keyed
// by (linkToken, normalized(selfIdentifiedName+selfIdentifiedFamilyName)) — see
// plan-time decision (c). Keying by the token (not the raw event) scopes the id
// to the open link that carried it, and the normalized name makes a re-POST by
// the same self-identified person idempotent (their store record is overwritten)
// while keeping two different people on the same link distinct. The id is a
// SHA-256 hash so it is opaque and never leaks the responder's name into the
// document key.
func openRsvpID(token, name, family string) string {
	sum := sha256.Sum256([]byte("open|" + token + "|" + normalizeIdentity(name, family)))
	return "open-" + hex.EncodeToString(sum[:16])
}

// normalizeIdentity produces the stable, case- and whitespace-insensitive
// identity string used to key open-link RSVPs. It joins the given and family
// names with a single space, lowercases (Unicode-aware via strings.ToLower), and
// collapses all runs of whitespace to a single space, so "  Jordan   Rivera "
// and "jordan rivera" key to the same responder. Two genuinely different names
// stay distinct.
func normalizeIdentity(name, family string) string {
	return strings.Join(strings.Fields(strings.ToLower(name+" "+family)), " ")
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
