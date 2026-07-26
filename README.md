# eventius

Eventius — Sneat's Events vertical: a family-first planner with RSVP as one
entry point. It is a standalone full-stack product, part of
[Sneat](https://sneat.app), following the Listus / Docus / DebtUs `-us` naming
convention.

**License:** [AGPL-3.0](LICENSE)

## What is Eventius

Eventius is a relationship-graph-aware coordinator. The first vertical lets
space members create a title-only event, add date, time, location, and
description independently as plans converge, invite people, and collect
**yes / maybe / no** responses. `/events`, `/rsvp`, and future planning UX such
as Togethered are different doors into the same domain; they do not create
different event models.

## Canonical ownership

- **Calendarius** persists the canonical Happening. An Eventius event is a
  Happening with `kind: "event"`; `EventID == HappeningID`. A Happening may be
  title-only or partially scheduled, so planning does not require a placeholder
  date or time.
- **Eventius** owns event lifecycle, authorization, metadata, queries and the
  platform-neutral application facade. Its facade orchestrates the other
  modules; it does not keep a second Event aggregate.
- **Invitus** owns canonical `Invite` and `InviteResponse` records. Invitation,
  response and event IDs are separate first-class identities.
- **RSVP** owns the response experience and semantics on top of those records.
  Responding to an invitation never makes someone a member of the event's
  Space.

Every mutation carries a client request ID and is idempotent. Telegram belongs
only in the delivery adapter; the Eventius, Calendarius and Invitus contracts
remain reusable by web, mobile and future clients.

> **Migration note.** Older Eventius-local HTTP handlers and stores remain in
> the repository only as compatibility surfaces for existing tests and callers.
> They are not the persistence model for this vertical and must not be extended
> with new Eventius-local event, invitation or RSVP state.

## Repository layout

This repo hosts two independent toolchains in subdirectories — neither
`package.json` nor `go.mod` lives at the repo root:

| Directory | Stack | Description |
|-----------|-------|-------------|
| [`frontend/`](frontend) | Nx · Angular 21 · Ionic 8 · pnpm | The `eventius-app` plus private Eventius runtime and UI libraries |
| [`backend/`](backend) | Go 1.26 | Eventius domain/application facade and legacy compatibility handlers |

## Packages

- **[`@sneat/extension-eventius-contract`](https://www.npmjs.com/package/@sneat/extension-eventius-contract)** — public, versioned DTOs, API tokens, and service interfaces, maintained in [`sneat-co/ext-eventius`](https://github.com/sneat-co/ext-eventius).
- **`@sneat/extension-eventius`** and **`@sneat/extension-eventius-ui`** — private runtime and UI implementation libraries used only by this repository.

## Running locally

### Frontend (`eventius-app`)

```bash
cd frontend
pnpm install
pnpm exec nx serve eventius-app        # standalone app (Vite dev server)
pnpm exec nx run-many -t lint test build
pnpm exec nx e2e eventius-app-e2e      # Playwright smoke
```

### Backend

```bash
cd backend
go run ./cmd/eventiusd                 # :8080  (override with EVENTIUS_ADDR), GET /health -> 200
go test ./...
```

See [`frontend/README.md`](frontend/README.md) and
[`backend/README.md`](backend/README.md) for more per-stack detail.

## Firebase

Like listus, eventius is part of the shared Sneat ecosystem and is configured
against the shared Firebase project `sneat-eur3-1`, deploying to the Firebase
Hosting site `eventius-app`. (The `eventius-app` Hosting site and any
Eventius-specific Firebase wiring still need to be provisioned; the project id is
the shared Sneat project, not a placeholder.)

## Standards

This is a **Sneat extension** — build it against the shared platform standards:

- **[Sneat extension standards](https://github.com/sneat-co/sneat-libs/blob/main/docs/extension-standards/README.md)** — backend wiring, frontend apps, and UX conventions.
- **[Frontend UX standards](https://github.com/sneat-co/sneat-specs/blob/main/standards/frontend-ux/README.md)** — cards, buttons, lists, page layout, forms, modals, and loading/empty/error states.
- **[Screen flows & the UI component checklist](https://github.com/sneat-co/sneat-specs/blob/main/standards/frontend-ux/flows.md)** — read **before** building any form, page, or wizard: it covers how screens connect (entry → action → exit) so they don't end up orphaned.
