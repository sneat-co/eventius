import { Component, inject, input, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { Router } from '@angular/router';
import {
  IonButton,
  IonButtons,
  IonBackButton,
  IonContent,
  IonHeader,
  IonInput,
  IonItem,
  IonList,
  IonDatetime,
  IonNote,
  IonTextarea,
  IonTitle,
  IonToolbar,
} from '@ionic/angular/standalone';
import { extractErrorMessage } from '../../services/api-error';
import { ICreateEventRequest } from '../../models/event';
import { EventusEventService } from '../../services/eventus-event.service';

// Host screen to create an event (title, date/time, location, description).
// On success it navigates to the created event's view page.
// (AC: host-creates-event)
@Component({
  selector: 'eventus-create-event-page',
  templateUrl: './create-event-page.component.html',
  imports: [
    FormsModule,
    IonHeader,
    IonToolbar,
    IonTitle,
    IonButtons,
    IonBackButton,
    IonContent,
    IonList,
    IonItem,
    IonInput,
    IonDatetime,
    IonTextarea,
    IonNote,
    IonButton,
  ],
})
export class CreateEventPageComponent {
  private readonly eventService = inject(EventusEventService);
  private readonly router = inject(Router);

  /** Host space the event is created in (from the route). */
  readonly spaceType = input.required<string>();
  readonly spaceID = input.required<string>();

  protected title = '';
  protected start = '';
  protected location = '';
  protected description = '';
  /** Event length in minutes (default 60); reuses Calendarius's duration model. */
  protected durationMinutes = 60;

  protected readonly submitting = signal(false);
  protected readonly error = signal<string | undefined>(undefined);

  protected get canSubmit(): boolean {
    return (
      !this.submitting() &&
      this.title.trim().length > 0 &&
      this.start.trim().length > 0 &&
      this.location.trim().length > 0
    );
  }

  protected submit(): void {
    if (!this.canSubmit) {
      return;
    }
    const request: ICreateEventRequest = {
      title: this.title.trim(),
      start: this.start,
      location: this.location.trim(),
    };
    const description = this.description.trim();
    if (description) {
      request.description = description;
    }
    if (this.durationMinutes > 0) {
      request.durationMinutes = this.durationMinutes;
    }

    this.submitting.set(true);
    this.error.set(undefined);
    this.eventService.createEvent(this.spaceID(), request).subscribe({
      next: (created) => {
        void this.router.navigate([
          '/space',
          this.spaceType(),
          this.spaceID(),
          'events',
          created.id,
        ]);
      },
      error: (err: unknown) => {
        this.submitting.set(false);
        this.error.set(extractErrorMessage(err, 'Failed to create event.'));
      },
    });
  }
}
