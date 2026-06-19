import { DatePipe } from '@angular/common';
import { Component, OnInit, inject, input, signal } from '@angular/core';
import { RouterLink } from '@angular/router';
import {
  IonButton,
  IonButtons,
  IonContent,
  IonHeader,
  IonItem,
  IonLabel,
  IonList,
  IonMenuButton,
  IonNote,
  IonSpinner,
  IonText,
  IonTitle,
  IonToolbar,
} from '@ionic/angular/standalone';
import { IEvent } from '../../models/event';
import { EventService } from '../../services/event.service';
import { extractErrorMessage } from '../../services/api-error';

// Host screen listing the space's events (GET). Each row links to the event
// view page; a header action opens the create page. (AC: host-creates-event)
@Component({
  selector: 'eventus-events-list-page',
  templateUrl: './events-list-page.component.html',
  imports: [
    DatePipe,
    RouterLink,
    IonHeader,
    IonToolbar,
    IonTitle,
    IonButtons,
    IonMenuButton,
    IonButton,
    IonContent,
    IonList,
    IonItem,
    IonLabel,
    IonNote,
    IonText,
    IonSpinner,
  ],
})
export class EventsListPageComponent implements OnInit {
  private readonly eventService = inject(EventService);

  readonly spaceType = input.required<string>();
  readonly spaceID = input.required<string>();

  protected readonly events = signal<IEvent[] | undefined>(undefined);
  protected readonly loading = signal(true);
  protected readonly error = signal<string | undefined>(undefined);

  ngOnInit(): void {
    this.load();
  }

  private load(): void {
    this.loading.set(true);
    this.error.set(undefined);
    this.eventService.listEvents(this.spaceID()).subscribe({
      next: (events) => {
        this.events.set(events);
        this.loading.set(false);
      },
      error: (err: unknown) => {
        this.loading.set(false);
        this.error.set(extractErrorMessage(err, 'Failed to load events.'));
      },
    });
  }

  protected eventLink(eventID: string): unknown[] {
    return ['/space', this.spaceType(), this.spaceID(), 'events', eventID];
  }

  protected newEventLink(): unknown[] {
    return ['/space', this.spaceType(), this.spaceID(), 'events', 'new'];
  }
}
