import { DatePipe } from '@angular/common';
import {
  Component,
  DestroyRef,
  OnInit,
  inject,
  input,
  signal,
} from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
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
import { IEventusEventListItem } from '../../models/eventus-event';
import { EventusEventService } from '../../services/eventus-event.service';

// Host screen listing the space's events. An eventus event IS a single
// Calendarius happening that has an eventus overlay; events are read
// Firestore-direct (host/member view). Each row links to the event view page; a
// header action opens the create page. (AC: host-creates-event)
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
  private readonly eventusEventService = inject(EventusEventService);
  private readonly destroyRef = inject(DestroyRef);

  readonly spaceType = input.required<string>();
  readonly spaceID = input.required<string>();

  protected readonly events = signal<IEventusEventListItem[] | undefined>(
    undefined,
  );
  protected readonly loading = signal(true);
  protected readonly error = signal<string | undefined>(undefined);

  ngOnInit(): void {
    this.load();
  }

  private load(): void {
    this.loading.set(true);
    this.error.set(undefined);
    this.eventusEventService
      .watchEvents(this.spaceID())
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: (events) => {
          this.events.set(events);
          this.loading.set(false);
        },
        error: () => {
          this.loading.set(false);
          this.error.set('Failed to load events.');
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
