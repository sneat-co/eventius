import { Route } from '@angular/router';
import { provideEventius } from '@sneat/extension-eventius';

export const rsvpRoutes: Route[] = [{
  path:'', providers:[...provideEventius()],
  loadComponent:() => import('@sneat/extension-eventius-ui').then((m) => m.RsvpPageComponent),
  data:{ title:'RSVP' },
}];
