---
format: https://specscore.org/plan-specification
status: Draft
---
# Plan: Organiser Wedge MVP

**Status:** Draft
**Source Feature:** organiser-wedge
**Date:** 2026-08-13
**Owner:** alex
**Supersedes:** —

## Summary

Master plan for the organiser wedge (`spec/features/organiser-wedge/**`) —
the Eventius work of the organiser-GTM engagement (backstage
`consulting/engagements/2026-08-organiser-gtm/`). The engineering lands in
three child plans; this master owns the umbrella outcomes: the weekly loop
runs unbroken on production, and the shipped surfaces stay honest.

## Approach

Child plans carry the build, in priority order:
[organiser-wedge-share-links](organiser-wedge-share-links.md) (distribution
first — links must resolve),
[organiser-wedge-repeat-event](organiser-wedge-repeat-event.md), and
[organiser-wedge-event-capacity](organiser-wedge-event-capacity.md). The
master's own tasks are the umbrella gates, run once the children land:
a production walkthrough of the whole loop, and an honest-surface review.
Repeat-event and event-capacity are independent of each other; either may
ship first.

## Tasks

### Task 1: Wedge loop walkthrough on production

**Id:** task-1
**Verifies:** organiser-wedge#ac:unbroken-loop
**Depends-On:** —
**Status:** planning

With the child plans delivered, run the full weekly loop as a stranger would
(seeded demo club from the GTM engagement): publish → paste link into a real
group chat → RSVP from a phone with headcounts → watch host view → duplicate
for next week. Every hesitation feeds the GTM demo plan.

### Task 2: Honest-surface review

**Id:** task-2
**Verifies:** organiser-wedge#ac:honest-surface
**Depends-On:** 1
**Status:** planning

Review every wedge surface (web app, responder page, landing copy touched by
the wedge) against the engagement's readiness discipline: nothing implies
unbuilt capability; waitlist/recurrence affordances absent until their
features ship.

## Open Questions

None at this time.

---
*This document follows the https://specscore.org/plan-specification*
