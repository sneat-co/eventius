import { ERROR_LOGGER } from '../error-logger.token';
import { Component, inject, input, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { Router } from '@angular/router';
import { CapacityInput, parseCapacity } from '../parse-capacity';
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
import {
  EVENTIUS_EVENT_SERVICE,
  extractErrorMessage,
  ICreateEventRequest,
} from '@sneat/extension-eventius-contract';

// Host screen to create an event (title, date/time, location, description).
// On success it navigates to the created event's view page.
// (AC: host-creates-event)
@Component({
  selector: 'eventius-create-event-page',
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
  private readonly eventService = inject(EVENTIUS_EVENT_SERVICE);
  private readonly router = inject(Router);
  private readonly errorLogger = inject(ERROR_LOGGER);

  /** Host space the event is created in (from the route). */
  readonly spaceType = input.required<string>();
  readonly spaceID = input.required<string>();

  protected title = '';
  protected start = '';
  protected location = '';
  protected description = '';
  /** Event length in minutes (default 60); reuses Calendarius's duration model. */
  protected durationMinutes = 60;
  /**
   * Optional capacity cap (positive integer). Absence means uncapped — the
   * field is NOT sent when empty. (AC: cap-visible)
   */
  protected capacityInput: CapacityInput = '';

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
    const request: ICreateEventRequest & { capacity?: number } = {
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
    // Only send capacity when the field is a positive integer (AC: cap-visible).
    const capacity = parseCapacity(this.capacityInput);
    if (capacity) {
      request.capacity = capacity;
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
        this.errorLogger.logError(err, 'Failed to create event.');
        this.error.set(extractErrorMessage(err, 'Failed to create event.'));
      },
    });
  }
}
