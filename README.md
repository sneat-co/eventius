# eventius

Eventius — a family-first event planner. A standalone full-stack product, part
of [Sneat](https://sneat.app), following the Listus / Docus / DebtUs `-us`
naming convention.

**License:** [AGPL-3.0](LICENSE)

Shared framework and dependency decisions are recorded in the Sneat Libraries
[`TECH-STACK.md`](https://github.com/sneat-co/sneat-libs/blob/main/TECH-STACK.md).
Read it before introducing a cross-cutting frontend dependency.

## What is Eventius

Eventius is a Tier 2 Sneat niche app (`eventius.app`): a relationship-graph-aware
event coordinator. A host creates an event (e.g. a child's birthday party),
invites families and individuals from Sneat Contacts, and collects RSVPs via a
hybrid path — a shareable link or QR code for anyone, and a richer, graph-linked
experience for Sneat account holders. Each invite and RSVP enriches Sneat's
family relationship graph. Event records live in OpenVaultDB; Sneat remains the
source of truth for Contacts, the graph, calendars, and auth.

> **Status: scaffold.** This repo is a clean starter generated from the
> [listus](https://github.com/sneat-co/listus) structure. The frontend boots a
> minimal placeholder app and the backend serves only a health endpoint — no
> Eventius domain logic is implemented yet.

## Repository layout

This repo hosts two independent toolchains in subdirectories — neither
`package.json` nor `go.mod` lives at the repo root:

| Directory | Stack | Description |
|-----------|-------|-------------|
| [`frontend/`](frontend) | Nx · Angular 21 · Ionic 8 · pnpm | The `eventius-app` plus private Eventius runtime and UI libraries |
| [`backend/`](backend) | Go 1.26 | Backend service (scaffold — health endpoint only for now) |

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

### Backend (scaffold)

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
