import { inject } from '@angular/core';
import { CanActivateFn, Route, Router, UrlTree } from '@angular/router';
import { SNEAT_FIREBASE_AUTH } from '@sneat/core';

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
// AngularFire's class AuthGuard invokes user() after the router has left the
// provider injection context. Its Zone wrapper then re-enters the guard
// repeatedly in a zoneless app. Register the native Firebase callback while
// this functional guard still has an injection context instead.
export const requireSignedIn: CanActivateFn = () => {
  const auth = inject(SNEAT_FIREBASE_AUTH);
  const router = inject(Router);

  return new Promise<boolean | UrlTree>((resolve, reject) => {
    let unsubscribe: () => void = () => undefined;
    let resolved = false;
    unsubscribe = auth.onAuthStateChanged(
      (user) => {
        resolved = true;
        unsubscribe();
        resolve(user ? true : router.parseUrl('/login'));
      },
      reject,
    );
    // Firebase schedules the callback asynchronously, but preserving this
    // fallback makes the guard safe for synchronous test doubles as well.
    if (resolved) {
      unsubscribe();
    }
  });
};

const homeGuard = { canActivate: [requireSignedIn] };

// This must be the final route after the auth package's routes. The app config
// appends authRoutes, including /login, so putting ** in appRoutes would catch
// /login and repeatedly redirect an unauthenticated visitor back to /app.
export const fallbackRoute: Route = {
  path: '**',
  redirectTo: 'app',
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
    // and landings/wrangler.jsonc). Regression: this path missing threw NG04002 on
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
    canActivate: [requireSignedIn],
    data: { title: 'My profile' },
  },
];
