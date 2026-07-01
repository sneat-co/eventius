package eventius

import (
	"context"
	"errors"
	"time"
)

// SlotClaimant identifies who claimed a slot: an opaque reference plus a display
// label, so the slot can render "Drinks — Smith Family" without resolving the
// reference. The JSON tags match the frozen wire contract
// (typespec/api4eventius-bringalong.tsp).
type SlotClaimant struct {
	Ref   string `json:"ref"`
	Label string `json:"label"`
}

// BringAlongSlot is a bring-along item slot on an event. ClaimedBy nil means the
// slot is open. The JSON tags match the frozen wire contract.
type BringAlongSlot struct {
	ID        string        `json:"id"`
	Label     string        `json:"label"`
	Note      string        `json:"note,omitempty"`
	ClaimedBy *SlotClaimant `json:"claimedBy,omitempty"`
	CreatedAt time.Time     `json:"createdAt"`
}

// ErrSlotNotFound is returned by a SlotStore when no slot exists at the key.
var ErrSlotNotFound = errors.New("slot not found")

// ErrAlreadyClaimed is returned by Claim when the slot already has a claimant;
// the handler maps it to HTTP 409. The existing claimant is left unchanged.
var ErrAlreadyClaimed = errors.New("slot already claimed")

// ErrNotClaimant is returned by Release when the requesting ref does not match
// the current claimant (the handler maps it to HTTP 403). It is also returned
// when the slot is open (no claimant to release).
var ErrNotClaimant = errors.New("not the claiming ref")

// SlotStore persists an event's bring-along slots as a child collection of the
// event, keyed by (spaceID, eventID, slotID). Claim and Release are atomic.
type SlotStore interface {
	Create(ctx context.Context, spaceID, eventID string, slot BringAlongSlot) error
	ListByEvent(ctx context.Context, spaceID, eventID string) ([]BringAlongSlot, error)
	// Claim atomically sets claimant on an open slot. If the slot is already
	// claimed it returns ErrAlreadyClaimed without writing. Returns the updated
	// slot on success.
	Claim(ctx context.Context, spaceID, eventID, slotID string, claimant SlotClaimant) (BringAlongSlot, error)
	// Release atomically clears the claimant if ref matches the current
	// claimant; otherwise returns ErrNotClaimant. Returns the reopened slot.
	Release(ctx context.Context, spaceID, eventID, slotID, ref string) (BringAlongSlot, error)
}
