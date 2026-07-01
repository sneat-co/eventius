import { Route } from '@angular/router';
import { AuthGuard } from '@angular/fire/auth-guard';
import { redirectToLoginIfNotSignedIn } from '@sneat/auth-core';

export const appRoutes: Route[] = [
  {
    // Authenticated landing: lists the user's spaces. Unauthenticated visitors
    // are redirected to /login by the auth guard.
    path: '',
    pathMatch: 'full',
    loadComponent: () =>
      import('./home/eventius-home-page.component').then(
        (m) => m.EventiusHomePageComponent,
      ),
    canActivate: [AuthGuard],
    data: { authGuardPipe: () => redirectToLoginIfNotSignedIn },
  },
  {
    // PUBLIC responder RSVP page, routed by opaque link token. No auth/join and
    // intentionally NOT under /space — an invitee follows this link without an
    // account. (AC: rsvp-does-not-join-space). Keep it un-gated and top-level.
    path: 'r/:token',
    loadComponent: () =>
      import('@sneat/extension-eventius-shared').then(
        (m) => m.RsvpPageComponent,
      ),
    data: { title: 'RSVP' },
  },
  {
    // Space-scoped routes host the eventius pages (the calendar lives in Calendarius),
    // mirroring sneat-app's space/:spaceType/:spaceID mount point.
    path: 'space/:spaceType/:spaceID',
    loadChildren: () =>
      import('./space/eventius-space.routes').then((m) => m.eventiusSpaceRoutes),
  },
  {
    // sneat-auth-menu-item navigates here on sign-out; mirror sneat-app and
    // redirect to the login page (where the sign-in form is shown).
    path: 'signed-out',
    pathMatch: 'full',
    redirectTo: 'login',
  },
  {
    // User profile (linked auth accounts, country). Linked from the side menu's
    // sneat-auth-menu-item "signed in as" row. Guarded like the home page.
    path: 'my',
    loadComponent: () =>
      import('./my/my-profile-page.component').then(
        (m) => m.MyProfilePageComponent,
      ),
    canActivate: [AuthGuard],
    data: {
      title: 'My profile',
      authGuardPipe: () => redirectToLoginIfNotSignedIn,
    },
  },
];
