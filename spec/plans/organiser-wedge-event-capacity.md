---
format: https://specscore.org/plan-specification
status: Draft
---
# Plan: Organiser Wedge — event capacity

**Status:** Draft
**Source Feature:** organiser-wedge/event-capacity
**Date:** 2026-08-13
**Owner:** alex
**Supersedes:** —
**Parent:** organiser-wedge-mvp

## Summary

Optional capacity cap with live count-against-cap (engagement WP-8's cap
half; waitlist stays evidence-gated outside this plan).

## Approach

Model + enforcement in the backend with boundary tests first; then the two
surfaces (host view, public responder page) that show the count and the
"full" state.

## Tasks

### Task 1: Capacity model and enforcement

**Id:** task-1
**Verifies:** organiser-wedge/event-capacity#ac:cap-enforced
**Depends-On:** —
**Status:** complete
**Evidence:** e5ff34f

Optional positive-integer capacity on the event; API rejects a yes response
whose headcount would exceed it; maybe/no and lowering an existing yes
remain accepted.

### Task 2: Headcount accounting and boundary tests

**Id:** task-2
**Verifies:** organiser-wedge/event-capacity#ac:headcount-math
**Depends-On:** 1
**Status:** complete
**Evidence:** e5ff34f

Confirmed attendance counts adults+children headcounts of yes-responses and
updates on response change; tests pin exactly-at-cap accepted and cap+1
rejected.

### Task 3: Cap visibility on both surfaces

**Id:** task-3
**Verifies:** organiser-wedge/event-capacity#ac:cap-visible
**Depends-On:** 1
**Status:** complete
**Evidence:** efc4ce7

`N of C confirmed` live on the host view and the public responder page,
including the "event full" presentation; no capacity UI when no cap is set.

## Open Questions

None at this time.

---
*This document follows the https://specscore.org/plan-specification*
