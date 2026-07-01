import { Route } from '@angular/router';
import { SpaceComponentBaseParams } from '@sneat/space-components';

// Thin, eventius-only space shell. It provides SpaceComponentBaseParams (which
// resolves the active space from the :spaceType/:spaceID route params) to all
// children, then mounts the eventius host pages. The calendar is intentionally
// NOT mounted here — it belongs to the Calendarius extension (and sneat-app),
// not to eventius.
//
// @sneat/extension-eventius is referenced ONLY via dynamic import() here: the
// public RSVP route in app.routes lazy-loads RsvpPageComponent from the same
// lib, so nx's enforce-module-boundaries rule requires every reference to it to
// stay lazy (a mix of static + lazy imports of one lib is forbidden).
export const eventiusSpaceRoutes: Route[] = [
  {
    path: '',
    providers: [SpaceComponentBaseParams],
    children: [
      {
        // eventius-specific side menu (space selector + Events nav) instead of
        // the generic SpaceMenuComponent, which hardcodes every sneat-app
        // extension (Assets, Budget, Contacts, …) — none of which exist here.
        path: '',
        outlet: 'menu',
        loadComponent: () =>
          import('@sneat/extension-eventius-shared').then(
            (m) => m.EventiusSpaceMenuComponent,
          ),
      },
      {
        // The events list is the space's main page for eventius.
        path: '',
        pathMatch: 'full',
        redirectTo: 'events',
      },
      {
        // eventius host pages (events, invitees, share-links, responses,
        // bring-along), mounted at this same space level via their relative
        // paths.
        path: '',
        loadChildren: () =>
          import('@sneat/extension-eventius-shared').then(
            (m) => m.eventiusRoutes,
          ),
      },
    ],
  },
];
