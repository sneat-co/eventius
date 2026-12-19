---
format: https://specscore.org/feature-specification
status: Draft
---

# Feature: repeat-event

> [SpecsCore.**Studio**](https://specscore.studio): | [Explore](https://specscore.studio/app/github.com/sneat-co/eventius/spec/features/organiser-wedge/repeat-event?op=explore) | [Edit](https://specscore.studio/app/github.com/sneat-co/eventius/spec/features/organiser-wedge/repeat-event?op=edit) | [Ask question](https://specscore.studio/app/github.com/sneat-co/eventius/spec/features/organiser-wedge/repeat-event?op=ask) | [Request change](https://specscore.studio/app/github.com/sneat-co/eventius/spec/features/organiser-wedge/repeat-event?op=request-change) |
**Status:** Draft
**Source Ideas:** —

## Summary

"Same again next Thursday": one action duplicates an event forward — same
title, location and time-of-day, next occurrence's date, **fresh** RSVP state
and share links. This is deliberately clone-forward, not recurrence: it is
the honest 20% that closes the weekly-loop gap for pilot organisers now,
while full Calendarius-backed recurrence (which Eventius does not surface
today — creation hardcodes `RepeatPeriodOnce`) remains a separate, later
step.

## Problem

Every audited organiser cadence is weekly, but an Eventius organiser must
re-create their event from scratch each week — retyping details and
re-distributing a brand-new link with zero continuity. The GTM engagement's
pilot workaround ("duplicate it manually") is exactly the friction this
feature removes; without it, week 2 is where pilots die.

## Behavior

- From an event's host view, **Duplicate for next week** creates a new event:
  same title, location, start time-of-day, capacity settings; date advanced
  to the next same weekday; no RSVPs, invitations or links carried over.
- The new event mints its own share link/QR (per
  [share-links](../share-links/README.md)); the old event and its responses
  remain untouched and browsable.
- After creation the organiser lands on the new event's details/host view
  (per the repo's create→details UX rule) with the share action prominent.
- Web first; the bot's event commands gain the same action when the bot
  surface is next touched.

## Acceptance Criteria

### AC: clone-forward

**Given** an existing event with responses and links
**When** the organiser duplicates it for next week
**Then** a new event exists one week forward (same weekday, time-of-day,
title, location, capacity) with empty RSVP state and a working fresh share
link, and the source event is unchanged.

### AC: one-action

**Given** an event's host view
**When** the organiser triggers the duplicate action
**Then** it is a single interaction that lands the organiser on the new
event's details/host view with the share action prominent.

## Open Questions

- Should duplicate optionally notify last week's yes-responders? Deferred —
  needs pilot evidence and a notification-consent stance; not in the first
  cut.

---
*This document follows the https://specscore.org/feature-specification*
