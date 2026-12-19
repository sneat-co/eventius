---
format: https://specscore.org/feature-specification
status: Draft
---

# Feature: organiser-wedge

> [SpecsCore.**Studio**](https://specscore.studio): | [Explore](https://specscore.studio/app/github.com/sneat-co/eventius/spec/features/organiser-wedge?op=explore) | [Edit](https://specscore.studio/app/github.com/sneat-co/eventius/spec/features/organiser-wedge?op=edit) | [Ask question](https://specscore.studio/app/github.com/sneat-co/eventius/spec/features/organiser-wedge?op=ask) | [Request change](https://specscore.studio/app/github.com/sneat-co/eventius/spec/features/organiser-wedge?op=request-change) |
**Status:** Draft
**Source Ideas:** [eventius](https://github.com/sneat-co/backstage/blob/main/spec/ideas/eventius.md)

## Summary

The **organiser wedge**: a community organiser (board-game night, chess club,
game store event) publishes an event, drops **one share link/QR into the chat
their community already uses** (WhatsApp/Facebook/Discord/Telegram), and sees
who is actually coming — with headcounts — before the night. This umbrella
binds the three capabilities that make the already-shipped Eventius
event + anonymous-RSVP slice genuinely usable week after week by a real
organiser: [share-links](share-links/README.md) (minted links must resolve),
[repeat-event](repeat-event/README.md) ("same again next Thursday"), and
[event-capacity](event-capacity/README.md) (cap + count-against-cap). Scoped
by the organiser-GTM engagement (backstage
`consulting/engagements/2026-08-organiser-gtm/`): the wedge enters the weekly
organiser loop at its highest-pain, lowest-lock-in step — announce →
see-who's-coming — and deliberately does NOT grow into the full events-OS
vision here.

## Problem

Community gaming organisers run weekly nights through group chats where
"who's coming" is scroll-back guesswork: Facebook "going" is noise, Discord
threads bury answers, and headcounts decide tables, teaching load and room
size. The Eventius production slice already collects anonymous RSVPs with
headcounts, but three gaps stop a real organiser from relying on it weekly:
minted links pointed at a dead host (the distribution step itself), every
week requires re-creating the event from scratch, and capped venues cannot
see responses against a limit.

## Behavior

The weekly loop, end to end: organiser opens their event (or duplicates last
week's) → copies the share link/QR → pastes it into their community channel →
participants tap yes/maybe/no + headcounts on the public responder page (no
login, no install) → organiser watches the host view fill in, against the
cap where one is set → Thursday happens → one tap sets up next week. Each
child feature specifies one segment of this loop; this umbrella owns the loop
being **unbroken** — no step may require a Sneat account for participants or
a second tool for the organiser.

## Contents

| Feature | Summary |
|---|---|
| [share-links](share-links/README.md) | Reliable public RSVP share links: injected public origin, resolvable minted URLs, minted-link smoke. |
| [repeat-event](repeat-event/README.md) | Same again next Thursday: clone-forward duplication of an event for recurring nights. |
| [event-capacity](event-capacity/README.md) | Capacity cap for an event with live count-against-cap; waitlist later. |

## Acceptance Criteria

### AC: unbroken-loop

**Given** a real organiser with an existing community group chat
**When** they run the weekly loop (publish → share one link → collect RSVPs
with headcounts → duplicate for next week)
**Then** every step completes using only Eventius surfaces plus their own
chat, with no participant account creation and no second tool for the
organiser.

### AC: honest-surface

**Given** the wedge's shipped surfaces
**When** reviewed against the engagement's readiness discipline
**Then** nothing implies unbuilt capability — capacity/waitlist and
recurrence affordances appear only once their features ship.

## Open Questions

- Does full Calendarius-backed recurrence supersede clone-forward once built,
  or do both remain (duplicate = one-off deviation)? Deferred to
  [repeat-event](repeat-event/README.md) evidence from pilots.

---
*This document follows the https://specscore.org/feature-specification*
