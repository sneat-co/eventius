---
format: https://specscore.md/feature-specification
status: Draft
---

# Feature: Game Room Cockpit

> [SpecScore.**Studio**](https://specscore.studio): | [Explore](https://specscore.studio/app/github.com/sneat-co/eventius/spec/features/organiser-wedge/game-room-cockpit?op=explore) | [Edit](https://specscore.studio/app/github.com/sneat-co/eventius/spec/features/organiser-wedge/game-room-cockpit?op=edit) | [Ask question](https://specscore.studio/app/github.com/sneat-co/eventius/spec/features/organiser-wedge/game-room-cockpit?op=ask) | [Request change](https://specscore.studio/app/github.com/sneat-co/eventius/spec/features/organiser-wedge/game-room-cockpit?op=request-change) |
**Status:** Draft
**Source Ideas:** —

## Summary

A focused Eventius operating cockpit for game-room businesses: company Space,
venue, priced Happenings, public coordination, Book Online, and optional
Competios tournament operations. This is the flagship commercial Eventius
journey for board-game rooms, game stores, clubs with a venue, and similar
organisers.

## Problem

Game-room operators currently assemble chat messages, forms, calendars,
spreadsheets, payment links and tournament software. The wider Sneat platform
already contains most of the required records and components, but asking an
operator to discover and assemble them is not a sellable product. They need one
place that answers: what is happening, who is coming, what is full, what is
paid, what needs attention, and what should be duplicated next week.

Creating another event, venue or price aggregate inside Eventius or Competios
would split authority and make those answers unreliable. The cockpit must
package the existing platform blocks around one canonical Happening.

## Behavior

The cockpit is a real `company` Sneat Space. It is the private operating home
for the business, its members and roles. The existing Eventius business
registrar creates the company Space, makes the signed-in organiser its owner,
and creates the venue as a location contact. Existing eligible company Spaces
can be selected instead of duplicated. Product copy calls this the **game-room
cockpit** and never asks the organiser for a raw Space ID.

Every night, event or competition programme is a canonical Calendarius
Happening in that cockpit. Its schedule, venue and pricing remain on the
Happening and its slots. The shared Ionic Happening form and pricing components
are composed into the Eventius journey; Eventius does not introduce a parallel
event or price record. Book Online resolves the canonical Happening/slot terms
and records reservation/payment lifecycle through Bookius without trusting a
browser-supplied amount.

Eventius adds the operating loop around that Happening: capacity, one public
RSVP link, anonymous yes/maybe/no responses, headcounts, organiser attention,
and duplicate-for-next-week. The cockpit dashboard leads with today's and the
next scheduled Happenings, capacity/attendance/payment state and the actions
that need attention. It stays within the focused Eventius surface rather than
dropping the operator into the wider Sneat platform.

The cockpit presents a standard Sneat Linkage tree of Happenings. A recurring
annual Cup, its 2026 edition, each Tournament and each game/contest are distinct
parent/child Happenings. Every selected node can have its own schedule,
location, capacity, RSVP/booking target and canonical prices; neither Eventius
nor a product extension persists another hierarchy.

Competios is an optional specialist profile on the applicable child
Happenings. A Tournament Happening maps to a Competition; each generated game
Happening maps to the corresponding Contest/Battle. That adds entries,
brackets, fixtures, standings and results without taking ownership of Linkage,
the Happenings, venues or prices. Disabling or failing the specialist
integration must not make the underlying Happening tree or RSVP journey
unavailable.

The first-run journey is fill-before-auth: draft the first night and optional
price while signed out, sign in only on **Publish event**, then select or create
the company cockpit and publish exactly once. Cold URLs, retries and multiple
operators resolve durable Space/Happening identities and current role checks;
router state is never authority.

## Acceptance Criteria

### AC: first-publish-creates-the-cockpit-once

**Given** a signed-out game-room operator with no eligible company cockpit
**When** they complete the first Happening draft and optional existing pricing,
press **Publish event**, and sign in
**Then** Eventius restores the exact draft, creates one company Sneat Space with
the operator as owner and the supplied venue as a location contact, creates one
canonical Calendarius Happening inside it, and lands on the focused host view;
retry or ambiguous completion creates neither a second cockpit nor a second
Happening.

### AC: existing-cockpit-is-reused

**Given** an operator who owns or administers one or more eligible company
Spaces
**When** they publish a Happening
**Then** Eventius auto-selects the sole eligible cockpit or shows a minimal
named chooser for several, revalidates current authority on submit, and never
exposes or accepts a browser-authored Space ID as authority.

### AC: happening-remains-canonical

**Given** a priced game-room Happening with schedule, venue and slot terms
**When** it is viewed or operated through Eventius, Book Online or Competios
**Then** every surface resolves the same current Calendarius Happening and its
canonical pricing; no Eventius or Competios amount/currency copy can override
it, and a stale or missing referenced price fails closed before booking.

### AC: one-cockpit-runs-the-night

**Given** a published game-room night
**When** the operator shares its link, anonymous guests respond, reservations
or payments change, capacity is approached and the night is duplicated
**Then** the cockpit shows the current attendance, capacity, booking/payment
and attention state without another tool; duplicate-for-next-week creates a new
Happening with copied planning/pricing inputs but no copied RSVP, booking or
payment lifecycle.

### AC: competios-is-an-optional-specialist-profile

**Given** a canonical game-room Happening
**When** the operator enables tournament operations
**Then** Eventius creates each Tournament as a standard-Linkage child
Happening, Competios attaches its typed Tournament/Competition profile there,
and every generated game is another child Happening mapped to its authoritative
Contest/Battle; individual and team Tournaments may each own canonical prices,
while RSVP and ordinary Happening operation continue when no profile exists or
the specialist service is unavailable.

### AC: cockpit-access-follows-space-roles

**Given** two staff members and a removed former member
**When** they open a cold cockpit or Happening management URL
**Then** current company-Space owner/admin roles determine management access,
authorised staff see the same durable state, and the removed member receives no
private event, attendee, booking or payment data.

## Open Questions

None at this time.

---
*This document follows the https://specscore.md/feature-specification*
