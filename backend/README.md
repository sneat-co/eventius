# Eventius backend

This module owns Eventius domain and application integration. Bot delivery is
implemented in `github.com/sneat-co/sneat-bots/extensions/eventius`; host-only
Calendarius, identity, and provider bindings are supplied by Sneat-Go ports.

Go service for eventius. Module path: `github.com/sneat-co/eventius/backend`
(the module is rooted here in `backend/`, not at the repo root).

> **Status: engine implemented.** The eventius-mvp engine is live in this
> module: event CRUD, invitations (reference-only), per-invitee + open links,
> token-resolved RSVP (anonymous + account paths, attend-not-join), bring-along
> slots, host response views — 17 routes at full TypeSpec parity, RSVP status
> on the shared `participation.Coarse` vocabulary, occasion `vertical`/`label`
> routing with a verticals registry (personal-events = anonymous). Host-side
> adapters (GraphEnricher, HappeningCreator…) live in the composition root.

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
