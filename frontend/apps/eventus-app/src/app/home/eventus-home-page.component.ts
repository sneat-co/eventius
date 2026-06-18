import { Component } from '@angular/core';
import {
  IonContent,
  IonHeader,
  IonTitle,
  IonToolbar,
} from '@ionic/angular/standalone';

// Placeholder home page for the eventus scaffold.
@Component({
  selector: 'eventus-home-page',
  template: `
    <ion-header>
      <ion-toolbar>
        <ion-title>Eventus</ion-title>
      </ion-toolbar>
    </ion-header>
    <ion-content class="ion-padding">
      <h1>Eventus</h1>
      <p>Family-first event planner — part of Sneat.</p>
      <p>This is a scaffold; the event planning experience is coming soon.</p>
    </ion-content>
  `,
  imports: [IonHeader, IonToolbar, IonTitle, IonContent],
})
export class EventusHomePageComponent {}
