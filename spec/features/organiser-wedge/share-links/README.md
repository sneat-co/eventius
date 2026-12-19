---
format: https://specscore.org/feature-specification
status: Draft
---

# Feature: share-links

> [SpecsCore.**Studio**](https://specscore.studio): | [Explore](https://specscore.studio/app/github.com/sneat-co/eventius/spec/features/organiser-wedge/share-links?op=explore) | [Edit](https://specscore.studio/app/github.com/sneat-co/eventius/spec/features/organiser-wedge/share-links?op=edit) | [Ask question](https://specscore.studio/app/github.com/sneat-co/eventius/spec/features/organiser-wedge/share-links?op=ask) | [Request change](https://specscore.studio/app/github.com/sneat-co/eventius/spec/features/organiser-wedge/share-links?op=request-change) |
**Status:** Draft
**Source Ideas:** —

## Summary

Reliable public RSVP share links: every minted link and QR (web handler AND
bot service) is built from an explicitly injected public origin, the library
fallback is a resolvable host, and a synthetic check follows a freshly minted
link so this class of failure cannot ship dark again.

## Problem

On 2026-08-13 the organiser-GTM audit found every production-minted RSVP
link/QR pointing at `https://eventius.sneat.app` — a host with no DNS record.
The slice was implemented, tested and deployed, yet broken at exactly its
purpose: the link pasted into a group chat. Root causes: the host integration
passed `""` for publicBaseURL, a library default constant supplied a stale
host, and the bot service hardcoded the same stale host; no test or check
ever *followed* a minted URL. Recorded as backstage lesson L2026-08-13-1220.

## Behavior

- The public origin is **deployment configuration**: hosts inject it
  explicitly (sneat-go composition and `eventiusd` read
  `EVENTIUS_PUBLIC_BASE_URL`; `integration.HTTPDeps.PublicBaseURL`;
  `BotService.WithPublicBaseURL`).
- The library fallback `eventius.DefaultPublicBaseURL` is
  `https://eventius.app` — a resolvable production host — and exists only so
  a misconfigured deployment still mints working links.
- Links are always `<origin>/r/<token>`; web and bot mint from the same
  origin value.
- A scheduled/post-deploy synthetic mints (or reads) a link and GETs it,
  asserting HTTP 200 plus a responder-page marker.

## Acceptance Criteria

### AC: resolvable-default

**Given** a host that supplies no public base URL
**When** a share link is minted by the web handler or the bot service
**Then** the URL uses `https://eventius.app` and never the retired
`eventius.sneat.app` host, with regression tests at both layers.

### AC: injected-origin

**Given** a host that supplies a public origin (env / `HTTPDeps.PublicBaseURL`
/ `BotService.WithPublicBaseURL`)
**When** any share link is minted — web handler or bot service
**Then** the minted URL uses the supplied origin verbatim.

### AC: minted-link-smoke

**Given** the deployed production service
**When** the automated smoke obtains a freshly minted share link and GETs it
**Then** it asserts HTTP 200 plus a responder-page marker and fails loudly
otherwise.

## Open Questions

None at this time.

---
*This document follows the https://specscore.org/feature-specification*
