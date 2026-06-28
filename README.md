# eventus

Eventus — a family-first event planner. A standalone full-stack product, part
of [Sneat](https://sneat.app), following the Listus / Docus / DebtUs `-us`
naming convention.

**License:** [AGPL-3.0](LICENSE)

## What is Eventus

Eventus is a Tier 2 Sneat niche app (`eventus.app`): a relationship-graph-aware
event coordinator. A host creates an event (e.g. a child's birthday party),
invites families and individuals from Sneat Contacts, and collects RSVPs via a
hybrid path — a shareable link or QR code for anyone, and a richer, graph-linked
experience for Sneat account holders. Each invite and RSVP enriches Sneat's
family relationship graph. Event records live in OpenVaultDB; Sneat remains the
source of truth for Contacts, the graph, calendars, and auth.

> **Status: scaffold.** This repo is a clean starter generated from the
> [listus](https://github.com/sneat-co/listus) structure. The frontend boots a
> minimal placeholder app and the backend serves only a health endpoint — no
> Eventus domain logic is implemented yet.

## Repository layout

This repo hosts two independent toolchains in subdirectories — neither
`package.json` nor `go.mod` lives at the repo root:

| Directory | Stack | Description |
|-----------|-------|-------------|
| [`frontend/`](frontend) | Nx · Angular 21 · Ionic 8 · pnpm | The `eventus-app` standalone app and the `@sneat/extension-eventus` library |
| [`backend/`](backend) | Go 1.26 | Backend service (scaffold — health endpoint only for now) |

## Packages

- **`@sneat/extension-eventus`** — the eventus Angular extension library
  (`frontend/libs/ext-eventus`), intended to be consumed both by `eventus-app`
  and by `sneat-apps`.

## Running locally

### Frontend (`eventus-app`)

```bash
cd frontend
pnpm install
pnpm exec nx serve eventus-app        # standalone app (Vite dev server)
pnpm exec nx run-many -t lint test build
pnpm exec nx e2e eventus-app-e2e      # Playwright smoke
```

### Backend (scaffold)

```bash
cd backend
go run ./cmd/eventusd                 # :8080  (override with EVENTUS_ADDR), GET /health -> 200
go test ./...
```

See [`frontend/README.md`](frontend/README.md) and
[`backend/README.md`](backend/README.md) for more per-stack detail.

## Firebase

Like listus, eventus is part of the shared Sneat ecosystem and is configured
against the shared Firebase project `sneat-eur3-1`, deploying to the Firebase
Hosting site `eventus-app`. (The `eventus-app` Hosting site and any
Eventus-specific Firebase wiring still need to be provisioned; the project id is
the shared Sneat project, not a placeholder.)

## Standards

This is a **Sneat extension** — build it against the shared platform standards:

- **[Sneat extension standards](https://github.com/sneat-co/sneat-libs/blob/main/docs/extension-standards/README.md)** — backend wiring, frontend apps, and UX conventions.
- **[Frontend UX standards](https://github.com/sneat-co/sneat-specs/blob/main/standards/frontend-ux/README.md)** — cards, buttons, lists, page layout, forms, modals, and loading/empty/error states.
- **[Screen flows & the UI component checklist](https://github.com/sneat-co/sneat-specs/blob/main/standards/frontend-ux/flows.md)** — read **before** building any form, page, or wizard: it covers how screens connect (entry → action → exit) so they don't end up orphaned.
