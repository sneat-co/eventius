package eventius_test

import (
	"testing"
	"time"

	"github.com/sneat-co/eventius/backend/eventius"
)

func TestEvaluateAttention_NoMinimum(t *testing.T) {
	event := eventius.Event{MinParticipants: 0, Status: eventius.StatusActive}
	actions := eventius.EvaluateAttention(event, eventius.RsvpRollup{}, eventius.RsvpRollup{}, time.Now())
	if len(actions) != 0 {
		t.Fatalf("expected no actions when MinParticipants=0, got %d", len(actions))
	}
}

func TestEvaluateAttention_Table(t *testing.T) {
	now := time.Date(2026, 7, 16, 12, 0, 0, 0, time.UTC)
	event := eventius.Event{MinParticipants: 5, Status: eventius.StatusActive}

	cases := []struct {
		name        string
		prev        eventius.RsvpRollup
		rollup      eventius.RsvpRollup
		wantActions int
		wantKind    eventius.AttentionKind
		wantResolve bool
	}{
		{
			name:        "stable-met: no actions",
			prev:        eventius.RsvpRollup{MinimumMet: true},
			rollup:      eventius.RsvpRollup{MinimumMet: true},
			wantActions: 0,
		},
		{
			name:        "stable-unmet: no actions",
			prev:        eventius.RsvpRollup{MinimumMet: false},
			rollup:      eventius.RsvpRollup{MinimumMet: false},
			wantActions: 0,
		},
		{
			name:        "met->unmet: below-minimum created",
			prev:        eventius.RsvpRollup{MinimumMet: true},
			rollup:      eventius.RsvpRollup{MinimumMet: false, Adults: 2},
			wantActions: 1,
			wantKind:    eventius.AttentionBelowMinimum,
			wantResolve: false,
		},
		{
			name:        "unmet->met: resolve below-minimum",
			prev:        eventius.RsvpRollup{MinimumMet: false},
			rollup:      eventius.RsvpRollup{MinimumMet: true, Adults: 5},
			wantActions: 1,
			wantKind:    eventius.AttentionBelowMinimum,
			wantResolve: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			actions := eventius.EvaluateAttention(event, tc.rollup, tc.prev, now)
			if len(actions) != tc.wantActions {
				t.Fatalf("actions count=%d, want %d", len(actions), tc.wantActions)
			}
			if tc.wantActions > 0 {
				a := actions[0]
				if a.Kind != tc.wantKind {
					t.Errorf("Kind=%q, want %q", a.Kind, tc.wantKind)
				}
				if a.Resolve != tc.wantResolve {
					t.Errorf("Resolve=%v, want %v", a.Resolve, tc.wantResolve)
				}
			}
		})
	}
}

func TestStartingNearAt(t *testing.T) {
	start := time.Date(2026, 8, 1, 18, 0, 0, 0, time.UTC)
	horizon := 48 * time.Hour

	t.Run("active with minimum", func(t *testing.T) {
		event := eventius.Event{
			MinParticipants: 5,
			Status:          eventius.StatusActive,
			Start:           start,
		}
		trigger, ok := eventius.StartingNearAt(event, horizon)
		if !ok {
			t.Fatal("expected ok=true for active event with MinParticipants>0")
		}
		want := start.Add(-horizon)
		if !trigger.Equal(want) {
			t.Errorf("trigger=%v, want %v", trigger, want)
		}
	})

	t.Run("no minimum", func(t *testing.T) {
		event := eventius.Event{
			MinParticipants: 0,
			Status:          eventius.StatusActive,
			Start:           start,
		}
		_, ok := eventius.StartingNearAt(event, horizon)
		if ok {
			t.Fatal("expected ok=false when MinParticipants=0")
		}
	})

	t.Run("cancelled event", func(t *testing.T) {
		event := eventius.Event{
			MinParticipants: 5,
			Status:          eventius.StatusCancelled,
			Start:           start,
		}
		_, ok := eventius.StartingNearAt(event, horizon)
		if ok {
			t.Fatal("expected ok=false for cancelled event")
		}
	})
}
