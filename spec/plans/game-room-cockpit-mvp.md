---
format: https://specscore.md/plan-specification
status: Draft
---
# Plan: Game Room Cockpit MVP

**Status:** Draft
**Source Feature:** organiser-wedge/game-room-cockpit
**Date:** 2026-08-14
**Owner:** alex
**Supersedes:** —
**Parent:** organiser-wedge-mvp

## Summary

Package the already-shipped Sneat platform records and Ionic components into
the flagship Eventius product for game-room businesses. The MVP creates or
selects a company-Space cockpit, publishes a canonical priced Calendarius
Happening, runs public RSVP/capacity/headcount from one host view, offers Book
Online from canonical terms, and lets a Happening opt into Competios tournament
operations without duplicating event or price authority.

## Approach

The end-to-end journey is the decomposition boundary:

```text
eventius.app → Start running your game room
  └─ signed-out Ionic Happening draft
       ├─ organiser does nothing else: draft remains local; no account/write
       └─ Publish event → sign in
            └─ select existing cockpit OR create company cockpit + venue
                 └─ publish canonical priced Happening + reusable RSVP link
                      └─ focused cockpit host view
                           ├─ share link → anonymous RSVP → live headcount
                           ├─ Book Online → reservation/payment state
                           ├─ add Tournament child Happenings → Competios profiles
                           └─ duplicate next week → clean next Happening
```

Observable good results: at the start, a complete draft is recoverable and the
server has no new user, cockpit or Happening; after publish, every authorised
staff member sees one durable cockpit/Happening and the public link resolves;
in the middle, a different anonymous participant changes RSVP or booking state
and the open organiser view updates; at the end, the next-week Happening has
copied planning/pricing but isolated RSVP/booking/payment/tournament execution.
Epilogues remain useful: the organiser can keep sharing the same link or roll
forward, while a responder can reopen and change their response.

Implementation reuses the existing Ionic Happening form/pricing, Eventius
RSVP/capacity/share/duplicate components, `BusinessRegistrar`, current Space
role authority and provider facades. Provider contracts land before consumers.
No raw Space ID, amount or currency becomes browser authority. The host app
only composes and wires module-owned behavior.

## Tasks

### Task 1: Assemble the signed-out Ionic Happening draft

**Id:** task-1
**Verifies:** organiser-wedge/game-room-cockpit#ac:first-publish-creates-the-cockpit-once
**Depends-On:** —
**Status:** planning

Add the public first-run route and compose the existing Ionic Happening,
schedule/location, capacity and pricing controls. Persist a versioned typed
draft locally before authentication; **Publish event** is the only sign-in
boundary and restores after success, cancellation, denial or refresh.

**Isolation evidence:** route/component tests prove zero server mutation while
signed out, exact draft round-trip (including canonical pricing inputs), and
double-submit prevention.

### Task 2: Resolve or create the organiser cockpit

**Id:** task-2
**Verifies:** organiser-wedge/game-room-cockpit#ac:existing-cockpit-is-reused
**Depends-On:** 1
**Status:** planning

After sign-in, list freshly authorised company/club/group cockpits by name.
Auto-select one, ask for a named choice when several exist, or reuse
`RegisterBusiness` to create one company Space and optional venue location.
Bind request ID/fingerprint so retries cannot create a second cockpit; keep raw
Space IDs out of editable UI.

**Isolation evidence:** provider and component tests cover zero/one/many
cockpits, stale membership, create replay/conflict, partial venue failure and
cold resume.

### Task 3: Publish one canonical priced Happening

**Id:** task-3
**Verifies:** organiser-wedge/game-room-cockpit#ac:happening-remains-canonical
**Depends-On:** 1, 2
**Status:** planning

Use the versioned Calendarius Event-Happening facade to create the single
canonical Happening inside the chosen cockpit and preserve existing Happening
and slot pricing. Ensure the reusable Eventius open-RSVP link in a retry-safe
follow-up and recover partial completion. Eventius and Competios must not store
an authoritative amount/currency copy.

**Isolation evidence:** real-provider conformance plus a page test proves
create replay/conflict, cold reload, existing Ionic pricing preservation,
link ensure replay and fail-closed stale/missing price resolution.

### Task 4: Make the cockpit host view run the night

**Id:** task-4
**Verifies:** organiser-wedge/game-room-cockpit#ac:one-cockpit-runs-the-night
**Depends-On:** 3
**Status:** planning

Assemble the existing host, copy-link, RSVP rollup, capacity and
duplicate-next-week blocks into the focused cockpit shell. Add safe visible
refresh with teardown and attention states. Extend the existing Book Online
adapter so reservations and payment delivery derive from current canonical
Happening/slot terms; no live provider call occurs in tests.

**Isolation evidence:** component/backend tests cover clipboard fallback,
anonymous response changes, live refresh, full capacity, booking/settlement
retry and next-week isolation.

### Task 5: Attach Competios to Tournament and game Happenings

**Id:** task-5
**Verifies:** organiser-wedge/game-room-cockpit#ac:competios-is-an-optional-specialist-profile
**Depends-On:** 3
**Status:** planning

Discard the unshipped standalone Competios Event/price/hierarchy experiment and
cut every shipped Competios hierarchy consumer to standard-Linkage child
Happenings. The inventory includes `backend/series`, `backend/seriesinteraction`,
their memory/Firestore repositories and conformance suites; ext-competios
contracts; organiser-operation plans; public API/Angular/Worker `/series` and
`/competitions` routes; Chess Raiders `series4chess`; Sneat bots; and Sneat Go.
The stopped WB `competios-event-api-task-2` worktree is an unshipped experiment:
salvage only execution-ID, migration-receipt and test work that conforms to the
Happening model, and delete its parallel Event, hierarchy and price authority.

Surface Tournament creation, entries, brackets and results inside the cockpit;
attach the Tournament/Competition profile to each Tournament Happening and map
generated child game Happenings to their authoritative Contests/Battles. Every
node owns its own canonical prices. Migration is provider-first and fenced: old
writers stop before checksummed records and routes are switched, no dual-write
or silent fallback remains, and rollback before the writer switch uses the
unchanged source snapshot. Existing public `/series` and `/competitions` URLs
remain visibility-safe permanent read-only aliases; they never authorise a
write. Ordinary Eventius RSVP and host operations remain available with no
profile or during a Competios outage.

**Isolation evidence:** contract/repository/API tests prove reciprocal Linkage
traversal, Tournament/Competition and game/Contest mappings, no copied price or
hierarchy authority, profile absence/outage isolation, and individual plus team
Tournament child creation under one edition Happening. A fleet-wide search and
production/fake migration conformance prove there are zero old hierarchy/price
writers or optional-Happening mappings; the only retained callers are the named
permanent read-only aliases, with mutation tests proving they cannot be used as
command targets.

### Task 6: Enforce cockpit roles on every cold path

**Id:** task-6
**Verifies:** organiser-wedge/game-room-cockpit#ac:cockpit-access-follows-space-roles
**Depends-On:** 2, 3, 4, 5
**Status:** planning

Revalidate current company-Space owner/admin authority for cockpit reads and
every mutation; public RSVP/booking projections remain deliberately narrow.
Prove removed members and guessed IDs cannot reveal attendee, booking, payment
or tournament management data.

**Isolation evidence:** HTTP/integration tests use two staff members, one
removed member and an anonymous responder across cold URLs and stale sessions.

### Task 7: Prove and deploy the flagship journey

**Id:** task-7
**Verifies:** organiser-wedge/game-room-cockpit#ac:one-cockpit-runs-the-night
**Depends-On:** 1, 2, 3, 4, 5, 6
**Status:** planning

Run one production-like browser journey from the public landing through first
publish, share, anonymous response/change, canonical-price Book Online test
mode, optional Tournament creation and duplicate-next-week. Deploy through the
existing Cloudflare Eventius surface, smoke cold URLs/security headers and
capture exact main/CI/deploy receipts before WB cleanup.

**Isolation evidence:** two browser contexts prove the organiser sees the
other actor's changes and that the next-week Happening starts without copied
execution state.

## Open Questions

None at this time.

---
*This document follows the https://specscore.md/plan-specification*
