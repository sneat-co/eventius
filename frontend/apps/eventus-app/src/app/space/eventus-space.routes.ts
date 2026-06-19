import { Route } from '@angular/router';
import { calendariusRoutes } from '@sneat/extensions-calendarius-main';
import { SpaceComponentBaseParams } from '@sneat/space-components';

// Thin, eventus-only space shell. It provides SpaceComponentBaseParams (which
// resolves the active space from the :spaceType/:spaceID route params) to all
// children, then mounts the calendarius calendar (the space's main page) + the
// eventus host pages — unlike sneat-app's @sneat/space-pages, which bundles
// every extension. This keeps eventus.app decoupled while reusing the published
// @sneat context wiring.
//
// @sneat/extension-eventus is referenced ONLY via dynamic import() here: the
// public RSVP route in app.routes lazy-loads RsvpPageComponent from the same
// lib, so nx's enforce-module-boundaries rule requires every reference to it to
// stay lazy (a mix of static + lazy imports of one lib is forbidden).
export const eventusSpaceRoutes: Route[] = [
  {
    path: '',
    providers: [SpaceComponentBaseParams],
    children: [
      {
        // eventus-specific side menu (space selector + Calendar/Events nav)
        // instead of the generic SpaceMenuComponent, which hardcodes every
        // sneat-app extension (Assets, Budget, Contacts, …) — none of which
        // exist here.
        path: '',
        outlet: 'menu',
        loadComponent: () =>
          import('@sneat/extension-eventus').then(
            (m) => m.EventusSpaceMenuComponent,
          ),
      },
      {
        // The calendarius calendar is the space's main page.
        path: '',
        pathMatch: 'full',
        redirectTo: 'calendar',
      },
      ...calendariusRoutes,
      {
        // eventus host pages (events, invitees, share-links, responses,
        // bring-along), mounted at this same space level via their relative
        // paths.
        path: '',
        loadChildren: () =>
          import('@sneat/extension-eventus').then((m) => m.eventusRoutes),
      },
    ],
  },
];
