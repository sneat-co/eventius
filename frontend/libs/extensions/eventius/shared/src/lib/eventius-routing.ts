import { Route } from '@angular/router';

// Host-facing Eventius routes, mounted as children of the app's
// space/:spaceType/:spaceID route. Paths are relative to that space context;
// the spaceID (and eventID) route params bind to each page's input() via router
// component-input-binding. (AC: host-creates-event, only-host-edits)
//
// The PUBLIC responder RSVP page (/r/:token) is intentionally NOT here — it is a
// top-level, un-gated route (see the app's appRoutes), because an invitee
// follows it anonymously, outside any space.
export const eventiusRoutes: Route[] = [
  {
    // The space menu links to spacePageUrl('eventius'); land that on the events
    // list (the section's home). Sub-flows live under 'events/...'.
    path: 'eventius',
    pathMatch: 'full',
    redirectTo: 'events',
  },
  {
    path: 'events',
    loadComponent: () =>
      import('./pages/events/events-list-page.component').then(
        (m) => m.EventsListPageComponent,
      ),
  },
  {
    path: 'events/new',
    loadComponent: () =>
      import('./pages/create-event/create-event-page.component').then(
        (m) => m.CreateEventPageComponent,
      ),
  },
  {
    path: 'events/:eventID/edit',
    loadComponent: () =>
      import('./pages/edit-event/edit-event-page.component').then(
        (m) => m.EditEventPageComponent,
      ),
  },
  {
    path: 'events/:eventID/invitees',
    loadComponent: () =>
      import('./pages/invitees/invitees-page.component').then(
        (m) => m.InviteesPageComponent,
      ),
  },
  {
    path: 'events/:eventID/share-links',
    loadComponent: () =>
      import('./pages/share-links/share-links-page.component').then(
        (m) => m.ShareLinksPageComponent,
      ),
  },
  {
    path: 'events/:eventID/responses',
    loadComponent: () =>
      import('./pages/responses/responses-page.component').then(
        (m) => m.ResponsesPageComponent,
      ),
  },
  {
    path: 'events/:eventID/bring-along',
    loadComponent: () =>
      import('./pages/bring-along/bring-along-page.component').then(
        (m) => m.BringAlongPageComponent,
      ),
  },
  {
    path: 'events/:eventID',
    loadComponent: () =>
      import('./pages/event/event-page.component').then(
        (m) => m.EventPageComponent,
      ),
  },
];
