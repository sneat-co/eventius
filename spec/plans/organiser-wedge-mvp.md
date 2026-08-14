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
`consulting/engagements/2026-08-organiser-gtm/`). Three capability child plans
provide link sharing, repeat and capacity; the Game Room Cockpit child plan
assembles them into the flagship journey. This master owns the umbrella
outcomes: the weekly loop runs unbroken on production, and the shipped surfaces
stay honest.

## Approach

Capability child plans carry the reusable blocks, in priority order:
[organiser-wedge-share-links](organiser-wedge-share-links.md) (distribution
first — links must resolve),
[organiser-wedge-repeat-event](organiser-wedge-repeat-event.md), and
[organiser-wedge-event-capacity](organiser-wedge-event-capacity.md).
[game-room-cockpit-mvp](game-room-cockpit-mvp.md) depends on those reusable
blocks as they become relevant and owns their standalone product composition,
PrimeNG public journeys and cockpit shell, retained specialist Ionic
Happening/calendar islands, and optional Competios integration. Either UI
library may host a component from the other for a tested capability/reuse gap,
but no screen duplicates state or equivalent controls. Tasks 3 and 4 below are
the master acceptance gates for its first weekly-night slice, not a parallel
implementation. The master's Tasks 1 and 2 run after that slice lands. Repeat
and capacity are independent; either reusable block may ship first.

The remaining integration work packages those completed capabilities into a
standalone journey that never exposes the broader platform navigation:

```text
landing / /app
  └─ Start a club night → /new-event (signed-out Happening draft)
       └─ Publish event → /login#/new-event?publish=1
            └─ authenticated resume → organiser-cockpit resolution
                 ├─ choose existing company/club/group cockpit
                 ├─ or create company cockpit + venue contact
                 └─ selected cockpit → create canonical Happening + ensure open link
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

Add a public `/new-event` entry from the landing and `/app`. Render PrimeNG page
chrome around a headless reuse of the mature Ionic Happening/slot/pricing form,
sharing its framework-neutral draft and validation logic without importing an
Ionic header, split pane or navigation. Persist only its typed draft state
before any auth transition. **Publish event** is the first
sign-in boundary; return to the same route, restore the
draft, resolve exactly one eligible organiser cockpit or show a minimal named
chooser. When an event-organising business has none, reuse `RegisterBusiness`
to create one company Space plus its optional venue location contact. Community
club/group Spaces remain selectable. Do not expose raw Space IDs or create a
parallel Eventius event/price aggregate.

Create the canonical Calendarius Happening inside that cockpit and ensure its
idempotent open RSVP link. Successful creation uses the returned
Space/Happening IDs and `replaceUrl` to the host view; cancel, denial, outage
and ambiguous completion stay recoverable without a second cockpit or
Happening.

**Isolation evidence:** route tests prove no server mutation while signed out;
component tests cover full draft round-trip through login, zero/one/many
cockpit resolution, company-cockpit creation through the existing registrar,
Happening pricing preservation, double-submit protection, partial
cockpit/Happening/link recovery and cold reload; one browser journey starts on
the landing while signed out and reaches the durable host URL after sign-in.

### Task 4: Guided host, sharing and live weekly loop

**Id:** task-4
**Verifies:** organiser-wedge#ac:one-host-view-runs-the-weekly-loop
**Depends-On:** 3
**Status:** planning

Make the PrimeNG cockpit host the standalone control surface with a real
Space/Happening context side menu; never reserve an empty desktop panel and use
a drawer on narrow screens. Preserve the mature Ionic Happening/calendar flows
as explicit islands that return to this context. Ensure and display the open
RSVP URL, provide clipboard plus visible-text fallback, show yes/maybe/no and
confirmed/capacity rollups, and refresh safely while visible. Keep anonymous
`/r/:token` submission and change-response working without auth through the
PrimeNG public shell. The existing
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
