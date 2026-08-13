import { Route } from '@angular/router';
import { AuthGuard } from '@angular/fire/auth-guard';
import { redirectToLoginIfNotSignedIn } from '@sneat/auth-core';

// Authenticated home: lists the user's spaces. Unauthenticated visitors are
// redirected to /login by the auth guard. Served under TWO paths: '' for
// client-side navigation inside the SPA, and 'app' — the PUBLISHED entry URL
// the Astro landing's CTAs link to (the edge worker owns '/' for the landing
// and serves the SPA shell for /app, so 'app' must be a real route here, not
// a redirect to '': a redirect would rewrite the URL to '/', which a refresh
// hands back to the landing).
const homePage = () =>
  import('./home/eventius-home-page.component').then(
    (m) => m.EventiusHomePageComponent,
  );
const homeGuard = {
  canActivate: [AuthGuard],
  data: { authGuardPipe: () => redirectToLoginIfNotSignedIn },
};

export const appRoutes: Route[] = [
  {
    path: '',
    pathMatch: 'full',
    loadComponent: homePage,
    ...homeGuard,
  },
  {
    // The landing's "Start an event" CTAs target /app (see landings/src/pages
    // and landings/worker.js). Regression: this path missing threw NG04002 on
    // every landing→app click by a signed-in user.
    path: 'app',
    pathMatch: 'full',
    loadComponent: homePage,
    ...homeGuard,
  },
  {
    // PUBLIC responder RSVP page, routed by opaque link token. No auth/join and
    // intentionally NOT under /space — an invitee follows this link without an
    // account. (AC: rsvp-does-not-join-space). Keep it un-gated and top-level.
    path: 'r/:token',
    loadComponent: () =>
      import('@sneat/extension-eventius-ui').then(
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
  {
    // Unknown paths land on the app home instead of throwing NG04002 (the
    // edge worker serves the SPA shell for ANY non-landing path, so the
    // router must resolve every URL it can be handed). 'app' (not '') keeps
    // the URL on a path the worker also serves as SPA on refresh.
    path: '**',
    redirectTo: 'app',
  },
];
