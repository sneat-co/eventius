---
format: https://specscore.org/feature-specification
status: Draft
---

# Feature: event-capacity

> [SpecsCore.**Studio**](https://specscore.studio): | [Explore](https://specscore.studio/app/github.com/sneat-co/eventius/spec/features/organiser-wedge/event-capacity?op=explore) | [Edit](https://specscore.studio/app/github.com/sneat-co/eventius/spec/features/organiser-wedge/event-capacity?op=edit) | [Ask question](https://specscore.studio/app/github.com/sneat-co/eventius/spec/features/organiser-wedge/event-capacity?op=ask) | [Request change](https://specscore.studio/app/github.com/sneat-co/eventius/spec/features/organiser-wedge/event-capacity?op=request-change) |
**Status:** Draft
**Source Ideas:** —

## Summary

An optional **capacity cap** on an event with a live count-against-cap on
both the host view and the public responder page, counting headcounts (not
just responses). Complements the existing `MinParticipants` (a minimum
threshold) with the maximum that capped venues and society events need.
Waitlist with promote-on-cancel is explicitly a later feature, evidence-gated
on a pilot that hits its cap.

## Problem

Capped events are where flaky RSVPs hurt most (the GTM research's university
societies cap events at 20–100 with no count-against-cap tool; venue rooms
have hard table limits), yet Eventius today has no notion of a maximum:
organisers cannot see "23 of 30" or stop the 31st yes. Audit confirmed no
capacity/waitlist code exists anywhere in the slice.

## Behavior

- Organiser optionally sets a capacity (positive integer) at create/edit;
  absent means uncapped and nothing capacity-related is shown.
- Confirmed attendance counts **headcounts of yes-responses** (adults +
  children), not response rows.
- Host view and responder page show `N of C confirmed` live.
- When yes-headcount would exceed the cap, the responder page presents the
  event as **full**: yes is unavailable with a clear message; maybe/no remain
  possible; the organiser may still adjust the cap.
- No waitlist in this feature: full is full, stated honestly (see Open
  Questions).

## Acceptance Criteria

### AC: cap-visible

**Given** an event with a capacity set (and another without)
**When** the host view and public responder page render
**Then** both show live confirmed-headcount against the cap for the capped
event, and no capacity UI appears for the uncapped one.

### AC: cap-enforced

**Given** an event whose confirmed yes-headcount is at its cap
**When** a further yes response would exceed the cap
**Then** the API rejects it and the responder page presents "event full",
while maybe/no responses and lowering an existing yes remain accepted.

### AC: headcount-math

**Given** yes-responses carrying adults+children headcounts
**When** responses are added, changed away from yes, or resized
**Then** capacity accounting reflects headcounts (not response rows) with
boundary tests covering exactly-at-cap accepted and cap+1 rejected.

## Open Questions

- Waitlist with promote-on-cancel: gated on a real pilot hitting its cap
  (GTM work-package WP-8's rule); when built it becomes a sibling feature,
  not scope creep here.
- Should organiser-side manual additions bypass the cap? Default no;
  revisit with pilot evidence.

---
*This document follows the https://specscore.org/feature-specification*
