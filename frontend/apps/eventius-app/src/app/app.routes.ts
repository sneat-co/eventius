import { Route } from '@angular/router';

export const appRoutes: Route[] = [
  { path:'r/:token', loadChildren:() => import('./rsvp/rsvp.routes').then((m) => m.rsvpRoutes) },
  { path:'signed-out', pathMatch:'full', redirectTo:'login' },
  { path:'', loadChildren:() => import('@sneat/auth-ui').then((m) => m.authRoutes) },
  { path:'', loadChildren:() => import('./authenticated.routes').then((m) => m.authenticatedRoutes) },
  { path:'**', redirectTo:'app' },
];
