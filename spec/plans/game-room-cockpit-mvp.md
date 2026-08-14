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

Package the already-shipped Sneat platform records and UI components into the
flagship Eventius product for game-room businesses. The MVP creates or
selects a company-Space cockpit, publishes a canonical priced Calendarius
Happening, runs public RSVP/capacity/headcount from one host view, offers Book
Online from canonical terms, and lets a Happening opt into Competios tournament
operations without duplicating event or price authority.

## Approach

The end-to-end journey is the decomposition boundary:

```text
eventius.app → Start running your game room
  └─ PrimeNG public page + signed-out Ionic Happening-form island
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

Interactive public routes and the new authenticated cockpit shell use Angular
with PrimeNG; static marketing remains Astro. The cockpit shell supplies a
responsive context menu for Space, Happening and Tournament routes and never
renders an empty desktop pane. The public draft page reuses the mature Ionic
Happening/slot/pricing form body inside PrimeNG page chrome; RSVP and other
public pages reuse framework-neutral validation and Eventius service logic in
PrimeNG-native controls.
Existing high-investment Ionic calendar and Happening/slot edit/pricing
components remain lazy specialist islands. Other lightweight Ionic list/detail
pages are migrated to the PrimeNG shell rather than copied indefinitely.
Either library may host a component from the other only for an audited
capability or reuse gap, with one state owner and no nested page shells.
`BusinessRegistrar`, current Space role authority and provider facades remain
unchanged. Provider contracts land before consumers. No raw Space ID, amount or
currency becomes browser authority. The host app only composes and wires
module-owned behavior.

The first-release UI cutover is explicit. Existing management paths continue to
use the word `events`, but after the provider cutover their `:eventID` parameter
is the canonical `HappeningID`; the removed Eventius Event aggregate is never a
second resolver.

| Current surface | First-release owner and canonical disposition |
| --- | --- |
| Astro `/` | Retained static marketing; links into the public PrimeNG shell. |
| Root `App` Ionic split pane and `EventiusSpaceMenuComponent` | Replaced by one PrimeNG public/cockpit shell and contextual menu; both components are deleted after every route below passes. |
| Client `''` and `/app` (`EventiusHomePageComponent`) | `''` redirects to `/app`; `/app` becomes the PrimeNG cockpit chooser/dashboard with no side panel until an authorised Space context is selected; the Ionic home component is then deleted. |
| Shared `/login` and `/signed-out` | Retain the proven shared auth UI as an explicit no-sidebar island; `/signed-out` continues to redirect to `/login`, and publish resumes the preserved draft rather than an app home. |
| `/my` (`MyProfilePageComponent`) | Same path, replaced by a PrimeNG account/profile page; delete the Ionic page after signed-in, cold-link and sign-out parity. |
| `**` fallback | Replace the unconditional `/app` redirect with a PrimeNG not-found route; invalid public paths reveal no cockpit and the Worker returns a real 404 where it owns resolution. |
| `/space/:spaceType/:spaceID/events` (`EventsListPageComponent`) | Same path, replaced by the PrimeNG Happening list/dashboard. |
| Space-relative `/eventius` | Retained authenticated compatibility redirect to `events`; it has no component or mutation authority. |
| `/space/:spaceType/:spaceID/events/new` (`CreateEventPageComponent`) | Authorised redirect to retained Ionic `/space/:spaceType/:spaceID/new-happening`; the legacy Eventius form is removed. |
| `/space/:spaceType/:spaceID/events/:eventID` (`EventPageComponent`) | Same path with `:eventID` resolved as `HappeningID`, replaced by the PrimeNG host overview. |
| `/space/:spaceType/:spaceID/events/:eventID/edit` (`EditEventPageComponent`) | Authorised redirect to retained Ionic `/space/:spaceType/:spaceID/happening/:happeningID`; the legacy Eventius editor is removed. |
| Event `invitees`, `share-links`, `responses` and `bring-along` child routes/components | Same child paths, replaced one-for-one by PrimeNG cockpit pages; each old Ionic page is deleted after its cold-route/E2E parity gate. |
| `/space/:spaceType/:spaceID/calendar`, `/new-happening`, `/happening/:happeningID` | Newly mounted existing Calendarius Ionic calendar and Happening/slot edit/pricing islands; every exit returns to the invoking cockpit context. |
| `/new-event` | PrimeNG public page chrome hosting the headless existing Ionic Happening/slot/pricing form island; no Ionic header, split pane or route authority. |
| `/r/:token` | PrimeNG-native public route; the current Ionic RSVP renderer is removed after parity and route tests. |
| Public Event/Tournament and Book Online routes | PrimeNG under the exact public routing contract below. |
| Eventius contracts, runtime services, draft schema and validators | Framework-neutral and shared by both presentations. |

The cutover removes the old public/cockpit renderers only after the new routes
pass. There is no indefinite dual UI, route-selected authority, or silent
fallback. Before the switch the old UI remains the rollback; after the switch,
a zero-import/zero-route scan and E2E receipt permit its deletion.

The initial public route grammar reuses the Competios canonical vocabulary:

- `/events` lists only publicly discoverable Edition Happenings;
- `/events/:eventSlug` is a one-off Edition Happening;
- `/events/:seriesSlug/<1..4 immutable edition path segments>` is a recurring
  Edition Happening;
- either Event path may append `/tournaments/:tournamentSlug` for one child
  Tournament Happening;
- `/r/:token` and `/book/:token` are non-enumerable public action links whose
  server-side records bind one exact `{spaceID, happeningID}`; Book Online also
  binds the selected canonical price ID and Happening version. Neither token
  derives a parent target or accepts browser money.

Public listings contain public resources only. An unlisted node resolves only
through its exact non-enumerated link, while private, missing and unauthorised
nodes return the same not-found response. Public projections expose no Space
membership, attendee, booking/payment audit, opaque aggregate ID or cockpit
action. The first release does not add a standalone public game-Happening URL;
games remain durable child Happenings and their Competios battle link is shown
from the Tournament. Adding a game URL requires the owning route grammar to
reserve it without colliding with the existing `/games` catalogue.

The UI gates are measurable. Browser coverage runs at `390×844` and `1440×900`.
At both widths the active menu item has `aria-current`; keyboard users can open
the drawer, traverse every visible item, close every drawer/overlay with Escape
and regain focus on its opener. Automated accessibility scans cover public,
cockpit and Ionic-island routes and permit no serious or critical WCAG 2.2 AA
violations. A production-build manifest records actual gzip bytes: the public
PrimeNG shell and PrimeNG-native entry routes are at most 180 KiB initial JS+CSS
and load no Ionic route chunk; `/new-event` may then lazy-load at most 220 KiB
for its intentional Ionic form island. The authenticated PrimeNG cockpit is at
most 300 KiB before opening an island; first navigation into any retained Ionic
island adds at most 220 KiB.
CSP smoke tests assert no blocked executable/style injection or hydration error.
These replace the current undifferentiated 647.35 KiB estimated-transfer
baseline; a mechanical budget cannot be raised by deleting an approved route.

## Tasks

### Task 1: Assemble the signed-out mixed Happening draft

**Id:** task-1
**Verifies:** organiser-wedge/game-room-cockpit#ac:first-publish-creates-the-cockpit-once
**Depends-On:** —
**Status:** planning

Add the public first-run route in the lazy public Angular/PrimeNG shell. Refactor
the mature Ionic Happening/slot/pricing form into a headless content component
and reuse it inside the PrimeNG page, sharing the framework-neutral draft schema
and validation. Do not import Ionic navigation, header or page chrome into this
public route, and do not rebuild the same form in PrimeNG. Persist a versioned
typed draft locally before authentication;
**Publish event** is the only sign-in boundary and restores after success,
cancellation, denial or refresh.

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
**Verifies:** organiser-wedge/game-room-cockpit#ac:one-cockpit-runs-the-night, organiser-wedge/game-room-cockpit#ac:public-and-cockpit-components-have-one-authority
**Depends-On:** 3
**Status:** planning

Build the responsive PrimeNG cockpit shell and contextual side menu first. It
shows the selected Space plus dashboard/Happenings/calendar; a selected
Happening adds overview/edit/prices/RSVP/booking/Tournaments; a selected
Tournament adds entries/bracket/results. Desktop gets a persistent panel,
mobile a drawer, and public routes no panel. Loading, denied and missing context
must never leave a blank reserved column.

Migrate the lightweight host summary, copy-link, RSVP rollup, capacity and
duplicate-next-week blocks into that shell. Retain calendar and mature
Happening/slot edit/pricing flows as explicit lazy Ionic islands with reliable
return navigation to the same Happening context. Replace the
current public Ionic `/r/:token` renderer with a PrimeNG public renderer on the
same canonical route and API contract; remove the old public renderer after
parity and zero-caller checks. Add safe visible refresh with teardown and
attention states. The public Book Online route also uses PrimeNG and derives
reservations/payment delivery from current canonical Happening/slot terms; no
live provider call occurs in tests.

**Isolation evidence:** shell/route tests cover Space/Happening/Tournament menu
contents, active item, cold reload, desktop/mobile behavior, loading/error and
no empty panel; island tests prove edit/calendar return to the same context.
Component/backend tests cover clipboard fallback, anonymous response changes,
live refresh, full capacity, booking/settlement retry and next-week isolation.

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

The Tournament management page and shared bracket/progression visualisation are
PrimeNG-native inside the cockpit shell. The first deliberate mixed-component
spike instead proves that the retained Ionic Happening editor and Calendarius
calendar can open from and return to the PrimeNG context shell without nested
headers, duplicate overlays, lost context or copied state. PrimeNG components
may still be introduced inside an Ionic island where Ionic has no equivalent,
but only behind the same theme-token, overlay/focus, phone/desktop,
keyboard/screen-reader, CSP and bundle gates. A failed embedding gate keeps the
Ionic workflow on its own explicit route without changing domain/API contracts.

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
**Verifies:** organiser-wedge/game-room-cockpit#ac:one-cockpit-runs-the-night, organiser-wedge/game-room-cockpit#ac:public-and-cockpit-components-have-one-authority
**Depends-On:** 1, 2, 3, 4, 5, 6
**Status:** planning

Run one production-like browser journey from the Astro landing through the
PrimeNG first-publish flow and context-menu cockpit, retained Ionic
Happening/calendar island, PrimeNG anonymous response/change, canonical-price
PrimeNG Book Online test mode, optional PrimeNG Tournament creation/bracket,
and duplicate-next-week. Deploy through
the existing Cloudflare Eventius surface, smoke cold URLs/security headers,
assert public routes disclose no cockpit data, and capture exact main/CI/deploy
receipts before WB cleanup.

**Isolation evidence:** two browser contexts prove the organiser sees the
other actor's changes and that the next-week Happening starts without copied
execution state.

## Open Questions

None at this time.

---
*This document follows the https://specscore.md/plan-specification*
