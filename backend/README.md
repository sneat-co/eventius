# Eventius backend

This module owns Eventius domain and application integration. Bot delivery is
implemented in `github.com/sneat-co/sneat-bots/extensions/eventius`; host-only
Calendarius, Invitus, identity, and provider bindings are supplied by Sneat-Go
ports.

Go service for eventius. Module path: `github.com/sneat-co/eventius/backend`
(the module is rooted here in `backend/`, not at the repo root).

## Canonical Events vertical

`eventius.Application` implements the platform-neutral
`facade4eventius.Service`. It owns validation, space authorization,
idempotency and observability while composing two canonical ports:

- an Event Happening port, backed by Calendarius (`kind: "event"`); the Event
  ID is the Happening ID and there is no second Eventius event document;
- an Invitation port, backed by Invitus `Invite` and `InviteResponse` records.

Creation requires a title only. Date, time, location and description are
independent planning fields; the facade derives `planning` versus `scheduled`
from date and time rather than persisting a separate scheduling state. RSVP is
the shared `participation.Coarse` `yes` / `maybe` / `no` vocabulary and a
response never joins its author to the event Space.

The older eventius-mvp HTTP engine and its event/invitation/RSVP stores remain
only for compatibility with existing callers and tests. New delivery adapters
must call `facade4eventius.Service`, not those legacy stores or handlers.

HTTP keeps these two surfaces side by side: the frozen legacy engine remains
at `/v0/api4eventius`, while the facade-aligned Events vertical is at
`/v1/api4eventius`. The versions deliberately do not share routes because the
same v0 paths have incompatible request and persistence semantics.

## Requirements

- Go 1.26+

## Run

```bash
go run ./cmd/eventiusd         # listens on :8080 (override with EVENTIUS_ADDR)
curl localhost:8080/health    # -> 200 {"status":"ok"}
```

## Build & test

```bash
go build ./...
go test ./...
```

## Layout

```
backend/
├── cmd/eventiusd/       # main package — HTTP server entrypoint
└── internal/health/    # health-check handler + test
```
