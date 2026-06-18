import { Route } from '@angular/router';

export const appRoutes: Route[] = [
  {
    // Placeholder landing page. Real Eventus routes (events, invitations,
    // RSVP) will be added — likely under space-scoped paths, mirroring
    // sneat-app — once the domain is built.
    path: '',
    pathMatch: 'full',
    loadComponent: () =>
      import('./home/eventus-home-page.component').then(
        (m) => m.EventusHomePageComponent,
      ),
  },
];
