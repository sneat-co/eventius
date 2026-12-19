---
format: https://specscore.org/plan-specification
status: Draft
---
# Plan: Organiser Wedge — repeat event

**Status:** Draft
**Source Feature:** organiser-wedge/repeat-event
**Date:** 2026-08-13
**Owner:** alex
**Supersedes:** —
**Parent:** organiser-wedge-mvp

## Summary

Clone-forward duplication — "same again next Thursday" — closing the
weekly-loop gap (engagement WP-6's first honest cut; full Calendarius
recurrence stays out of scope).

## Approach

Backend operation first (pure domain + store, fully testable), then the
single-interaction web entry point per the repo's create→details UX rule.

## Tasks

### Task 1: Duplicate-forward backend operation

**Id:** task-1
**Verifies:** organiser-wedge/repeat-event#ac:clone-forward
**Depends-On:** —
**Status:** complete
**Evidence:** e5ff34f

A duplicate operation on the event handler/store: same title, location,
time-of-day and capacity; date advanced one week; fresh RSVP state,
invitations and links; source event untouched. Unit tests cover field copy,
date math (incl. DST-adjacent weeks) and isolation of the source.

### Task 2: One-action host-view entry point

**Id:** task-2
**Verifies:** organiser-wedge/repeat-event#ac:one-action
**Depends-On:** 1
**Status:** complete
**Evidence:** efc4ce7

"Duplicate for next week" on the event host view (web app): one interaction,
lands on the new event's details/host view with the share action prominent.

## Open Questions

None at this time.

---
*This document follows the https://specscore.org/plan-specification*
