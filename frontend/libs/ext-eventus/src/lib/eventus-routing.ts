import { Route } from '@angular/router';

// Host-facing Eventus routes, scoped under a space. Route params (spaceID,
// eventID) bind to each page's `input()` via router component-input-binding.
// (AC: host-creates-event, only-host-edits)
export const eventusRoutes: Route[] = [
  {
    // PUBLIC responder RSVP page, routed by opaque link token. No auth/join.
    // (AC: rsvp-full-fields-captured, no-rsvp-zeroes-headcount, rsvp-does-not-join-space)
    path: 'r/:token',
    loadComponent: () =>
      import('./pages/rsvp/rsvp-page.component').then(
        (m) => m.RsvpPageComponent,
      ),
  },
  {
    path: 'space/:spaceID/events/new',
    loadComponent: () =>
      import('./pages/create-event/create-event-page.component').then(
        (m) => m.CreateEventPageComponent,
      ),
  },
  {
    path: 'space/:spaceID/events/:eventID/edit',
    loadComponent: () =>
      import('./pages/edit-event/edit-event-page.component').then(
        (m) => m.EditEventPageComponent,
      ),
  },
  {
    path: 'space/:spaceID/events/:eventID/invitees',
    loadComponent: () =>
      import('./pages/invitees/invitees-page.component').then(
        (m) => m.InviteesPageComponent,
      ),
  },
  {
    path: 'space/:spaceID/events/:eventID/share-links',
    loadComponent: () =>
      import('./pages/share-links/share-links-page.component').then(
        (m) => m.ShareLinksPageComponent,
      ),
  },
  {
    path: 'space/:spaceID/events/:eventID/responses',
    loadComponent: () =>
      import('./pages/responses/responses-page.component').then(
        (m) => m.ResponsesPageComponent,
      ),
  },
  {
    path: 'space/:spaceID/events/:eventID/bring-along',
    loadComponent: () =>
      import('./pages/bring-along/bring-along-page.component').then(
        (m) => m.BringAlongPageComponent,
      ),
  },
  {
    path: 'space/:spaceID/events/:eventID',
    loadComponent: () =>
      import('./pages/event/event-page.component').then(
        (m) => m.EventPageComponent,
      ),
  },
];
