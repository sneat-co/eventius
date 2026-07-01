# eventius frontend

Nx workspace for the eventius frontend: the standalone `eventius-app` and the
publishable `@sneat/extension-eventius` library.

- **Nx** 22 · **Angular** 21 · **Ionic** 8 · **pnpm**

## Setup

```bash
pnpm install
```

## Common tasks

```bash
pnpm exec nx serve eventius-app          # run the app locally
pnpm exec nx build ext-eventius          # build the publishable library
pnpm exec nx run-many -t lint test build
pnpm exec nx e2e eventius-app-e2e        # end-to-end tests
```

## Layout

```
frontend/
├── apps/
│   └── eventius-app/        # standalone eventius.app (Ionic shell)
└── libs/
    └── ext-eventius/        # @sneat/extension-eventius (publishable)
```

> Scaffold: `eventius-app` boots a minimal placeholder home page; the Eventius
> domain (events, invitations, RSVP, bring-along) is not implemented yet.
