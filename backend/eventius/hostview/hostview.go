// Package hostview provides channel-agnostic render models for the EventiusBot
// (Stage 1 engine surface, owner directive 2026-07-16). All builders are pure
// functions (no I/O) over eventius domain objects with deterministic ordering;
// the bot (Stage 2, sneat-bots) maps them to platform messages. No bots-fw or
// sneat-go imports — mirrors GameBoard's chatdelivery package.
//
// RSVP-request affordance (deliberate non-addition): the bot's "send out RSVP
// requests" flow COMPOSES two existing calls — the link-issuance endpoints
// (POST .../invitations/{invitationID}/link for a per-invitee link, or
// POST .../events/{eventID}/open-link for the shared link) followed by
// BuildRsvpRequestMessage(event, linkURL). No IssueAndBuildRequest convenience
// wrapper is added here: it would need a context plus store access, pulling
// I/O into a render-model package whose whole contract is purity. The two-call
// composition in the Stage 2 bot layer is the intended seam.
package hostview

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/sneat-co/eventius/backend/eventius"
)

// OverviewContent holds rendered lines for an event overview.
type OverviewContent struct {
	Lines []string
}

// AttentionContent holds rendered lines for an attention list.
type AttentionContent struct {
	Lines []string
}

// RequestContent holds rendered lines and URL for an RSVP request.
type RequestContent struct {
	Lines []string
	URL   string
}

// BuildEventOverview builds one summary line per event, sorted by Start ascending.
// Format: "<title>, <weekday> <date> <time> — <headcount>/<min> ⚠" (⚠ if openAttention > 0)
// If MinParticipants == 0, show just headcount without /min.
// zone: if nil, UTC is used.
func BuildEventOverview(events []eventius.EventWithRollup, zone *time.Location) OverviewContent {
	if zone == nil {
		zone = time.UTC
	}

	// Sort by Start ascending.
	sorted := make([]eventius.EventWithRollup, len(events))
	copy(sorted, events)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Start.Before(sorted[j].Start)
	})

	lines := make([]string, 0, len(sorted))
	for _, er := range sorted {
		start := er.Start.In(zone)
		dateStr := start.Format("Mon 02 Jan 15:04")
		headcount := er.Rollup.Adults + er.Rollup.Children

		var countStr string
		if er.MinParticipants > 0 {
			countStr = fmt.Sprintf("%d/%d", headcount, er.MinParticipants)
		} else {
			countStr = fmt.Sprintf("%d", headcount)
		}

		line := fmt.Sprintf("%s, %s — %s", er.Title, dateStr, countStr)
		if er.Rollup.OpenAttention > 0 {
			line += " ⚠"
		}
		lines = append(lines, line)
	}
	return OverviewContent{Lines: lines}
}

// BuildAttentionList builds one human-readable line per unresolved attention item.
// Sorted by At ascending.
// Format:
//
//	below-minimum: "🔻 <EventTitle>: <headcount> confirmed, below the <min> minimum (<detail>)"
//	minimum-not-met-approaching: "⏰ <EventTitle>: <headcount> confirmed, <min> needed, event soon"
func BuildAttentionList(items []eventius.AttentionItem, events map[string]eventius.Event) AttentionContent {
	// Filter resolved.
	open := make([]eventius.AttentionItem, 0, len(items))
	for _, item := range items {
		if item.ResolvedAt == nil {
			open = append(open, item)
		}
	}
	// Sort by At ascending.
	sort.Slice(open, func(i, j int) bool {
		return open[i].At.Before(open[j].At)
	})

	lines := make([]string, 0, len(open))
	for _, item := range open {
		e := events[item.EventID]
		title := e.Title
		if title == "" {
			title = item.EventID
		}
		var line string
		switch item.Kind {
		case eventius.AttentionBelowMinimum:
			detail := item.Detail
			if detail != "" {
				line = fmt.Sprintf("🔻 %s: %s", title, detail)
			} else {
				line = fmt.Sprintf("🔻 %s: below minimum", title)
			}
		case eventius.AttentionMinimumNotMetApproaching:
			line = fmt.Sprintf("⏰ %s: confirmed headcount insufficient, event soon", title)
		default:
			line = fmt.Sprintf("⚠ %s: %s", title, item.Kind)
		}
		lines = append(lines, line)
	}
	return AttentionContent{Lines: lines}
}

// BuildRsvpRequestMessage builds share text for an RSVP request.
// Format:
//
//	"You're invited to <title>"
//	"<date>, <location>"
//	"Please RSVP: <rsvpURL>"
func BuildRsvpRequestMessage(event eventius.Event, rsvpURL string) RequestContent {
	dateStr := event.Start.UTC().Format("Mon, 02 Jan 2006 15:04 UTC")
	parts := []string{dateStr}
	if strings.TrimSpace(event.Location) != "" {
		parts = append(parts, event.Location)
	}
	lines := []string{
		fmt.Sprintf("You're invited to %s", event.Title),
		strings.Join(parts, ", "),
		fmt.Sprintf("Please RSVP: %s", rsvpURL),
	}
	return RequestContent{Lines: lines, URL: rsvpURL}
}
