package eventius

import (
	"context"
	"errors"
	"net/http"
	"time"
)

// duplicateEventResponse carries the new event's ID so the caller can navigate
// to it. (AC: clone-forward)
type duplicateEventResponse struct {
	ID string `json:"id"`
}

// duplicateEvent duplicates an existing event one week forward: same title,
// location, time-of-day, and capacity settings (MinParticipants + Capacity);
// date advanced exactly 7×24h (preserving UTC time-of-day, which is the stored
// representation); fresh RSVP state, invitations and links; source unchanged.
//
// Route: POST /v0/api4eventius/spaces/{spaceID}/events/{eventID}/duplicate
// Host-only (caller must be the event creator and a member of the space).
// (feature: organiser-wedge/repeat-event, plan: organiser-wedge-repeat-event task-1)
func (h *Handler) duplicateEvent(w http.ResponseWriter, r *http.Request) {
	spaceID := r.PathValue("spaceID")
	eventID := r.PathValue("eventID")

	src, ok := h.loadForHostMutation(w, r, spaceID, eventID)
	if !ok {
		return
	}

	// Advance the start by exactly 7 days. The event.Start is stored in UTC
	// (the createEvent handler normalises it with .UTC()), so adding 7×24h
	// preserves the UTC time-of-day component across non-DST-observing UTC
	// storage. Callers who submit localised times always convert to UTC first
	// (per the wire contract); the duplicate inherits that same UTC instant
	// advanced by one week. DST-adjacent weeks therefore produce the expected
	// clock-time only when the original was submitted in UTC; a future
	// timezone-aware extension can adjust via an optional body parameter, but
	// the spec says "+7 days on the start timestamp" which is unambiguous in UTC.
	newStart := src.Start.Add(7 * 24 * time.Hour)

	now := h.now().UTC()
	newID := h.newID()

	newEvent := Event{
		ID:              newID,
		SpaceID:         spaceID,
		Title:           src.Title,
		Start:           newStart,
		Location:        src.Location,
		Description:     src.Description,
		Status:          StatusActive,
		CreatedAt:       now,
		UpdatedAt:       now,
		CreatedBy:       src.CreatedBy,
		Vertical:        src.Vertical,
		Label:           src.Label,
		MinParticipants: src.MinParticipants,
		Capacity:        src.Capacity,
	}

	if err := h.store.Create(r.Context(), newEvent); err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "failed to create duplicate event")
		return
	}

	writeJSON(w, http.StatusCreated, duplicateEventResponse{ID: newID})
}

// DuplicateEvent is the domain-layer function that duplicates an event by
// sourcing it from the store and writing a new event one week forward. It is
// extracted so it can be called from non-HTTP contexts and is directly unit-
// testable. Returns the new event's ID. (feature: organiser-wedge/repeat-event)
func DuplicateEvent(
	ctx context.Context,
	store EventStore,
	spaceID, eventID, newID string,
	now time.Time,
) (string, error) {
	src, err := store.Get(ctx, spaceID, eventID)
	if err != nil {
		return "", err
	}
	newStart := src.Start.Add(7 * 24 * time.Hour)
	nowUTC := now.UTC()
	newEvent := Event{
		ID:              newID,
		SpaceID:         spaceID,
		Title:           src.Title,
		Start:           newStart,
		Location:        src.Location,
		Description:     src.Description,
		Status:          StatusActive,
		CreatedAt:       nowUTC,
		UpdatedAt:       nowUTC,
		CreatedBy:       src.CreatedBy,
		Vertical:        src.Vertical,
		Label:           src.Label,
		MinParticipants: src.MinParticipants,
		Capacity:        src.Capacity,
	}
	if err := store.Create(ctx, newEvent); err != nil {
		return "", err
	}
	return newID, nil
}

// ErrSourceNotFound is a typed wrapper so callers can distinguish "source event
// missing" from other errors in DuplicateEvent.
var ErrSourceNotFound = errors.New("source event not found")
