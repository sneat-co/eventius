import { AuthGuard } from '@angular/fire/auth-guard';
import { Route } from '@angular/router';
import { redirectToLoginIfNotSignedIn } from '@sneat/auth-core';

const homePage = () => import('./home/eventius-home-page.component').then((m) => m.EventiusHomePageComponent);
const homeGuard = { canActivate: [AuthGuard], data: { authGuardPipe: () => redirectToLoginIfNotSignedIn } };

export const authenticatedRoutes: Route[] = [
  { path:'', pathMatch:'full', loadComponent:homePage, ...homeGuard },
  { path:'app', pathMatch:'full', loadComponent:homePage, ...homeGuard },
  { path:'space/:spaceType/:spaceID', loadChildren:() => import('./space/eventius-space.routes').then((m) => m.eventiusSpaceRoutes) },
  { path:'my', loadComponent:() => import('./my/my-profile-page.component').then((m) => m.MyProfilePageComponent), canActivate:[AuthGuard], data:{ title:'My profile', authGuardPipe:() => redirectToLoginIfNotSignedIn } },
];
