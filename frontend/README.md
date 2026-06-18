# eventus frontend

Nx workspace for the eventus frontend: the standalone `eventus-app` and the
publishable `@sneat/extension-eventus` library.

- **Nx** 22 · **Angular** 21 · **Ionic** 8 · **pnpm**

## Setup

```bash
pnpm install
```

## Common tasks

```bash
pnpm exec nx serve eventus-app          # run the app locally
pnpm exec nx build ext-eventus          # build the publishable library
pnpm exec nx run-many -t lint test build
pnpm exec nx e2e eventus-app-e2e        # end-to-end tests
```

## Layout

```
frontend/
├── apps/
│   └── eventus-app/        # standalone eventus.app (Ionic shell)
└── libs/
    └── ext-eventus/        # @sneat/extension-eventus (publishable)
```

> Scaffold: `eventus-app` boots a minimal placeholder home page; the Eventus
> domain (events, invitations, RSVP, bring-along) is not implemented yet.
