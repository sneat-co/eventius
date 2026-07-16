package eventius

import (
	"context"
	"time"
)

// AttentionKind describes why an attention item was created.
type AttentionKind string

const (
	// AttentionBelowMinimum fires when confirmed headcount drops below the minimum.
	AttentionBelowMinimum AttentionKind = "below-minimum"
	// AttentionMinimumNotMetApproaching fires when minimum is not met and the event
	// start is within the configured horizon.
	AttentionMinimumNotMetApproaching AttentionKind = "minimum-not-met-approaching"
	// AttentionBookingAwaitingConfirmation fires when a booking is created in
	// manual confirmation mode and awaits the vendor's confirm/decline. For
	// booking-scoped attention items the AttentionItem.EventID field carries
	// the booking ID.
	AttentionBookingAwaitingConfirmation AttentionKind = "booking-awaiting-confirmation"
)

// AttentionItem is an unresolved host-attention item for an event.
type AttentionItem struct {
	ID         string        `json:"id"`
	SpaceID    string        `json:"spaceID"`
	EventID    string        `json:"eventID"`
	Kind       AttentionKind `json:"kind"`
	Detail     string        `json:"detail,omitempty"`
	At         time.Time     `json:"at"`
	ResolvedAt *time.Time    `json:"resolvedAt,omitempty"`
}

// AttentionAction describes an action EvaluateAttention wants applied.
type AttentionAction struct {
	Kind    AttentionKind
	Resolve bool // true = resolve existing open item; false = create new
	Detail  string
}

// EvaluateAttention returns attention actions based on rollup transition.
// Returns nil if event.MinParticipants == 0.
// below-minimum: fires when prev.MinimumMet == true && !rollup.MinimumMet (new item).
// Auto-resolve: fires when !prev.MinimumMet && rollup.MinimumMet (Resolve=true).
func EvaluateAttention(event Event, rollup RsvpRollup, prev RsvpRollup, now time.Time) []AttentionAction {
	if event.MinParticipants == 0 {
		return nil
	}

	var actions []AttentionAction

	// Transition: minimum was met, now it isn't → create below-minimum item.
	if prev.MinimumMet && !rollup.MinimumMet {
		headcount := rollup.Adults + rollup.Children
		actions = append(actions, AttentionAction{
			Kind:   AttentionBelowMinimum,
			Detail: formatBelowMinimumDetail(headcount, event.MinParticipants),
		})
	}

	// Transition: minimum was not met, now it is → resolve the open below-minimum item.
	if !prev.MinimumMet && rollup.MinimumMet {
		actions = append(actions, AttentionAction{
			Kind:    AttentionBelowMinimum,
			Resolve: true,
		})
	}

	return actions
}

func formatBelowMinimumDetail(headcount, minimum int) string {
	return formatInt(headcount) + " confirmed, below " + formatInt(minimum) + " minimum"
}

func formatInt(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	neg := n < 0
	if neg {
		n = -n
	}
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	if neg {
		b = append([]byte{'-'}, b...)
	}
	return string(b)
}

// StartingNearAt returns (triggerTime, true) where triggerTime = event.Start - horizon.
// Returns zero/false if MinParticipants==0 or event is not active.
func StartingNearAt(event Event, horizon time.Duration) (time.Time, bool) {
	if event.MinParticipants == 0 || event.Status != StatusActive {
		return time.Time{}, false
	}
	return event.Start.Add(-horizon), true
}

// AttentionStore persists AttentionItems.
type AttentionStore interface {
	CreateAttention(ctx context.Context, item AttentionItem) error
	ResolveAttention(ctx context.Context, spaceID, eventID string, kind AttentionKind, resolvedAt time.Time) error
	ListByEvent(ctx context.Context, spaceID, eventID string) ([]AttentionItem, error)
	ListOpenBySpace(ctx context.Context, spaceID string) ([]AttentionItem, error)
}

// AttentionEmitter publishes attention items to external channels (e.g. Telegram).
type AttentionEmitter interface {
	Emit(ctx context.Context, item AttentionItem) error
}

type noopAttentionEmitter struct{}

func (noopAttentionEmitter) Emit(_ context.Context, _ AttentionItem) error { return nil }

// NewAttentionEmitterTODO returns a no-op AttentionEmitter placeholder.
func NewAttentionEmitterTODO() AttentionEmitter { return noopAttentionEmitter{} }

// noopAttentionStore is a no-op AttentionStore used when no real store is wired.
type noopAttentionStore struct{}

func (noopAttentionStore) CreateAttention(_ context.Context, _ AttentionItem) error { return nil }
func (noopAttentionStore) ResolveAttention(_ context.Context, _, _ string, _ AttentionKind, _ time.Time) error {
	return nil
}
func (noopAttentionStore) ListByEvent(_ context.Context, _, _ string) ([]AttentionItem, error) {
	return nil, nil
}
func (noopAttentionStore) ListOpenBySpace(_ context.Context, _ string) ([]AttentionItem, error) {
	return nil, nil
}

func newNoopAttentionStore() AttentionStore { return noopAttentionStore{} }
