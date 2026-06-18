import { Component } from '@angular/core';
import { IonApp, IonRouterOutlet } from '@ionic/angular/standalone';

// Scaffold root component: a bare Ionic app shell hosting the router outlet.
// As the Eventus domain grows this will gain the shared Sneat side menu and
// app lifecycle (mirroring sneat-app), but the starter keeps it minimal.
@Component({
  selector: 'eventus-root',
  template: `
    <ion-app>
      <ion-router-outlet />
    </ion-app>
  `,
  imports: [IonApp, IonRouterOutlet],
})
export class App {}
