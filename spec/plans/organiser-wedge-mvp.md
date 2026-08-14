---
format: https://specscore.md/plan-specification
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

The remaining integration work packages those completed capabilities into a
standalone journey that never exposes the broader platform navigation:

```text
landing / /app
  └─ Start a club night → /new-event (signed-out durable draft)
       └─ Publish event → /login#/new-event?publish=1
            └─ authenticated resume → organising-group resolution
                 └─ create event + ensure open link
                      └─ /space/:type/:spaceID/events/:eventID (host view)
                           ├─ Copy invite link → /r/:token (anonymous responder)
                           │                         └─ yes/maybe/no → host rollup refreshes
                           └─ Duplicate for next week → new event host view
```

Observable good results: before submit, the complete draft exists locally and
the server has no event; after publish, one durable event and reusable link
exist and cold-reload by URL; while people respond, the other actor—the
organiser—sees the new rollup without leaving the host view; after duplication,
the new week has copied planning fields but no responses and the old week is
unchanged. Epilogues are explicit: a responder can reopen and change their
answer, while the organiser can copy the same link again or roll forward.

## Tasks

### Task 1: Wedge loop walkthrough on production

**Id:** task-1
**Verifies:** organiser-wedge#ac:unbroken-loop
**Depends-On:** 3, 4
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

### Task 3: Signed-out draft and publish handoff

**Id:** task-3
**Verifies:** organiser-wedge#ac:standalone-draft-publishes-after-auth
**Depends-On:** —
**Status:** planning

Add a public `/new-event` entry from the landing and `/app`. Persist the typed
group/title/date/time/location/duration/capacity/description draft before any
auth transition. **Publish event** is the first sign-in boundary; return to the
same route, restore the draft, resolve exactly one eligible organising group or
show a minimal group chooser, create a shared team Space from the drafted group
name when none exists, then create the event and ensure its idempotent open
RSVP link. Successful creation uses the returned Space/Event IDs and
`replaceUrl` to the host view; cancel, denial, outage and ambiguous completion
stay recoverable without a second event.

**Isolation evidence:** route tests prove no server mutation while signed out;
component tests cover full draft round-trip through login, zero/one/many group
resolution, double-submit protection, partial create/link recovery and cold
reload; one browser journey starts on the landing while signed out and reaches
the durable host URL after sign-in.

### Task 4: Guided host, sharing and live weekly loop

**Id:** task-4
**Verifies:** organiser-wedge#ac:one-host-view-runs-the-weekly-loop
**Depends-On:** 3
**Status:** planning

Make the host view the standalone control surface: ensure and display the open
RSVP URL, provide clipboard plus visible-text fallback, show yes/maybe/no and
confirmed/capacity rollups, and refresh safely while visible. Keep anonymous
`/r/:token` submission and change-response working without auth. The existing
**Duplicate for next week** action must navigate with replace semantics to the
new host view, automatically expose its fresh link and prove no RSVP/link state
copied from the source.

**Isolation evidence:** component/backend tests cover copy fallback, polling
teardown, response changes, capacity-full behavior, duplicate retry and source
isolation. The production E2E uses two browser contexts: an organiser publishes
and copies, an anonymous responder answers then changes the answer, the open
organiser view observes both, and duplication yields the clean next-week host.

## Open Questions

None at this time.

---
*This document follows the https://specscore.md/plan-specification*
