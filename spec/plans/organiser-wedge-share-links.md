---
format: https://specscore.org/plan-specification
status: Draft
---
# Plan: Organiser Wedge — share links

**Status:** Draft
**Source Feature:** organiser-wedge/share-links
**Date:** 2026-08-13
**Owner:** alex
**Supersedes:** —
**Parent:** organiser-wedge-mvp

## Summary

Reliable public RSVP share links: correct the library fallback, inject the
public origin from hosts, and add the minted-link smoke — the distribution
step of the organiser wedge (backstage engagement WP-1 + developer-workflow
finding 1; lesson L2026-08-13-1220).

## Approach

Library first (fallback + injection seams + regression tests, one eventius
backend release), then host injection in sneat-go (small PR, explicit env),
then the synthetic that keeps the failure class closed. Task 1's code
accompanies this plan's introduction commit.

## Tasks

### Task 1: Resolvable origin in library and bot service

**Id:** task-1
**Verifies:** organiser-wedge/share-links#ac:resolvable-default
**Depends-On:** —
**Status:** complete
**Evidence:** dd22d3b

Export `DefaultPublicBaseURL = "https://eventius.app"`, add
`HTTPDeps.PublicBaseURL` pass-through and `BotService.WithPublicBaseURL`,
de-hardcode the bot's minted URL, and add regression tests asserting the
retired `eventius.sneat.app` host can never be minted again.

### Task 2: Host injection of the public origin

**Id:** task-2
**Verifies:** organiser-wedge/share-links#ac:injected-origin
**Depends-On:** 1
**Status:** in_progress
**Evidence:** sneat-go 3ae93d07

sneat-go composition passes `EVENTIUS_PUBLIC_BASE_URL` (default
`https://eventius.app` set in the wiring — public origins are deployment
configuration) to the HTTP handler deps and the bot service; bump the
eventius backend dependency; verify a freshly minted link resolves on a
phone after deploy.

### Task 3: Minted-link synthetic smoke

**Id:** task-3
**Verifies:** organiser-wedge/share-links#ac:minted-link-smoke
**Depends-On:** 2
**Status:** planning

An automated post-deploy/scheduled check obtains a fresh share link and GETs
it, asserting HTTP 200 + responder-page marker, failing loudly on anything
else.

## Open Questions

None at this time.

---
*This document follows the https://specscore.org/plan-specification*
