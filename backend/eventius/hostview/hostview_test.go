package hostview_test

import (
	"strings"
	"testing"
	"time"

	"github.com/sneat-co/eventius/backend/eventius"
	"github.com/sneat-co/eventius/backend/eventius/hostview"
)

var (
	t0 = time.Date(2026, 8, 15, 18, 0, 0, 0, time.UTC)
	t1 = time.Date(2026, 8, 20, 19, 30, 0, 0, time.UTC)
)

func TestBuildEventOverview_SortedByStart(t *testing.T) {
	events := []eventius.EventWithRollup{
		{Event: eventius.Event{ID: "e2", Title: "Party", Start: t1}, Rollup: eventius.RsvpRollup{Adults: 3}},
		{Event: eventius.Event{ID: "e1", Title: "Dinner", Start: t0}, Rollup: eventius.RsvpRollup{Adults: 2}},
	}
	out := hostview.BuildEventOverview(events, time.UTC)
	if len(out.Lines) != 2 {
		t.Fatalf("expected 2 lines, got %d", len(out.Lines))
	}
	if !strings.HasPrefix(out.Lines[0], "Dinner") {
		t.Errorf("first line should be Dinner (earliest start), got: %q", out.Lines[0])
	}
	if !strings.HasPrefix(out.Lines[1], "Party") {
		t.Errorf("second line should be Party, got: %q", out.Lines[1])
	}
}

func TestBuildEventOverview_WithMinParticipants(t *testing.T) {
	events := []eventius.EventWithRollup{
		{
			Event:  eventius.Event{ID: "e1", Title: "Dinner", Start: t0, MinParticipants: 10},
			Rollup: eventius.RsvpRollup{Adults: 4, Children: 1, MinParticipants: 10},
		},
	}
	out := hostview.BuildEventOverview(events, time.UTC)
	if len(out.Lines) != 1 {
		t.Fatalf("expected 1 line")
	}
	if !strings.Contains(out.Lines[0], "5/10") {
		t.Errorf("line should contain 5/10 headcount/min, got: %q", out.Lines[0])
	}
}

func TestBuildEventOverview_WithOpenAttentionFlag(t *testing.T) {
	events := []eventius.EventWithRollup{
		{
			Event:  eventius.Event{ID: "e1", Title: "Reunion", Start: t0},
			Rollup: eventius.RsvpRollup{OpenAttention: 1},
		},
	}
	out := hostview.BuildEventOverview(events, time.UTC)
	if len(out.Lines) != 1 {
		t.Fatalf("expected 1 line")
	}
	if !strings.Contains(out.Lines[0], "⚠") {
		t.Errorf("line should contain ⚠ when openAttention>0, got: %q", out.Lines[0])
	}
}

func TestBuildEventOverview_NoOpenAttentionNoFlag(t *testing.T) {
	events := []eventius.EventWithRollup{
		{
			Event:  eventius.Event{ID: "e1", Title: "Reunion", Start: t0},
			Rollup: eventius.RsvpRollup{OpenAttention: 0},
		},
	}
	out := hostview.BuildEventOverview(events, time.UTC)
	if len(out.Lines) != 1 {
		t.Fatalf("expected 1 line")
	}
	if strings.Contains(out.Lines[0], "⚠") {
		t.Errorf("line should NOT contain ⚠ when openAttention=0, got: %q", out.Lines[0])
	}
}

func TestBuildEventOverview_NilZoneUsesUTC(t *testing.T) {
	events := []eventius.EventWithRollup{
		{Event: eventius.Event{ID: "e1", Title: "Test", Start: t0}},
	}
	out := hostview.BuildEventOverview(events, nil)
	if len(out.Lines) != 1 {
		t.Fatalf("expected 1 line")
	}
	if out.Lines[0] == "" {
		t.Errorf("line should not be empty")
	}
}

func TestBuildEventOverview_EmptyList(t *testing.T) {
	out := hostview.BuildEventOverview(nil, time.UTC)
	if len(out.Lines) != 0 {
		t.Fatalf("expected 0 lines for empty events, got %d", len(out.Lines))
	}
}

func TestBuildAttentionList_FilterResolved(t *testing.T) {
	resolved := time.Date(2026, 7, 1, 10, 0, 0, 0, time.UTC)
	items := []eventius.AttentionItem{
		{ID: "a1", EventID: "e1", Kind: eventius.AttentionBelowMinimum, At: t0},
		{ID: "a2", EventID: "e1", Kind: eventius.AttentionBelowMinimum, At: t1, ResolvedAt: &resolved},
	}
	events := map[string]eventius.Event{
		"e1": {ID: "e1", Title: "Dinner"},
	}
	out := hostview.BuildAttentionList(items, events)
	if len(out.Lines) != 1 {
		t.Fatalf("expected 1 open item (resolved filtered), got %d", len(out.Lines))
	}
	if !strings.Contains(out.Lines[0], "🔻") {
		t.Errorf("below-minimum should start with 🔻, got: %q", out.Lines[0])
	}
}

func TestBuildAttentionList_SortedByAt(t *testing.T) {
	items := []eventius.AttentionItem{
		{ID: "a2", EventID: "e1", Kind: eventius.AttentionBelowMinimum, At: t1, Detail: "second detail"},
		{ID: "a1", EventID: "e1", Kind: eventius.AttentionBelowMinimum, At: t0, Detail: "first detail"},
	}
	events := map[string]eventius.Event{
		"e1": {ID: "e1", Title: "Dinner"},
	}
	out := hostview.BuildAttentionList(items, events)
	if len(out.Lines) != 2 {
		t.Fatalf("expected 2 lines")
	}
	if !strings.Contains(out.Lines[0], "first detail") {
		t.Errorf("first line should contain 'first detail' (earlier At), got: %q", out.Lines[0])
	}
}

func TestBuildAttentionList_UnknownEvent(t *testing.T) {
	items := []eventius.AttentionItem{
		{ID: "a1", EventID: "unknown-event", Kind: eventius.AttentionBelowMinimum, At: t0},
	}
	out := hostview.BuildAttentionList(items, map[string]eventius.Event{})
	if len(out.Lines) != 1 {
		t.Fatalf("expected 1 line even for unknown event")
	}
	if !strings.Contains(out.Lines[0], "unknown-event") {
		t.Errorf("should fall back to eventID as title, got: %q", out.Lines[0])
	}
}

func TestBuildAttentionList_MinimumNotMetApproaching(t *testing.T) {
	items := []eventius.AttentionItem{
		{ID: "a1", EventID: "e1", Kind: eventius.AttentionMinimumNotMetApproaching, At: t0},
	}
	events := map[string]eventius.Event{"e1": {ID: "e1", Title: "Dinner"}}
	out := hostview.BuildAttentionList(items, events)
	if len(out.Lines) != 1 {
		t.Fatalf("expected 1 line")
	}
	if !strings.Contains(out.Lines[0], "⏰") {
		t.Errorf("approaching-minimum should contain ⏰, got: %q", out.Lines[0])
	}
}

func TestBuildRsvpRequestMessage(t *testing.T) {
	event := eventius.Event{
		Title:    "Sophie's 10th Birthday",
		Start:    t0,
		Location: "123 Party Lane",
	}
	rsvpURL := "https://eventius.sneat.app/r/abc123"

	out := hostview.BuildRsvpRequestMessage(event, rsvpURL)
	if out.URL != rsvpURL {
		t.Errorf("URL=%q, want %q", out.URL, rsvpURL)
	}
	if len(out.Lines) != 3 {
		t.Fatalf("expected 3 lines, got %d: %v", len(out.Lines), out.Lines)
	}
	if !strings.Contains(out.Lines[0], "Sophie's 10th Birthday") {
		t.Errorf("first line should contain event title, got: %q", out.Lines[0])
	}
	if !strings.Contains(out.Lines[1], "123 Party Lane") {
		t.Errorf("second line should contain location, got: %q", out.Lines[1])
	}
	if !strings.Contains(out.Lines[2], rsvpURL) {
		t.Errorf("third line should contain RSVP URL, got: %q", out.Lines[2])
	}
}

func TestBuildRsvpRequestMessage_NoLocation(t *testing.T) {
	event := eventius.Event{
		Title:    "Birthday Party",
		Start:    t0,
		Location: "",
	}
	rsvpURL := "https://example.com/r/tok"
	out := hostview.BuildRsvpRequestMessage(event, rsvpURL)
	if len(out.Lines) != 3 {
		t.Fatalf("expected 3 lines, got %d", len(out.Lines))
	}
	// Second line should not contain the location when empty.
	if strings.Contains(out.Lines[1], "Party Lane") {
		t.Errorf("second line should not have location when empty, got: %q", out.Lines[1])
	}
	// RSVP line must still be present.
	if !strings.Contains(out.Lines[2], rsvpURL) {
		t.Errorf("third line should contain RSVP URL, got: %q", out.Lines[2])
	}
}
