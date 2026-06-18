import { Route } from '@angular/router';
import { eventusRoutes } from '@sneat/extension-eventus';

export const appRoutes: Route[] = [
  {
    // Landing page. Space-scoped Eventus routes (events, and later invitations,
    // RSVP) are contributed by the ext-eventus library below.
    path: '',
    pathMatch: 'full',
    loadComponent: () =>
      import('./home/eventus-home-page.component').then(
        (m) => m.EventusHomePageComponent,
      ),
  },
  ...eventusRoutes,
];
