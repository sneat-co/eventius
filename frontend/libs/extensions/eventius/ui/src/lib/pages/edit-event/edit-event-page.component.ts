import { ERROR_LOGGER } from '../error-logger.token';
import { Component, OnInit, inject, input, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { Router } from '@angular/router';
import { CapacityInput, isCapacityCleared, parseCapacity } from '../parse-capacity';
import {
  IonBackButton,
  IonButton,
  IonButtons,
  IonContent,
  IonDatetime,
  IonHeader,
  IonInput,
  IonItem,
  IonList,
  IonNote,
  IonSpinner,
  IonTextarea,
  IonText,
  IonTitle,
  IonToolbar,
} from '@ionic/angular/standalone';
import {
  EVENT_SERVICE,
  extractErrorMessage,
  IUpdateEventRequest,
} from '@sneat/extension-eventius-contract';

// Host screen to edit an event's title/date-time/location/description (PUT).
// Loads the current event to prefill the form. (AC: only-host-edits)
@Component({
  selector: 'eventius-edit-event-page',
  templateUrl: './edit-event-page.component.html',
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
    IonText,
    IonSpinner,
    IonButton,
  ],
})
export class EditEventPageComponent implements OnInit {
  private readonly eventService = inject(EVENT_SERVICE);
  private readonly router = inject(Router);
  private readonly errorLogger = inject(ERROR_LOGGER);

  readonly spaceType = input.required<string>();
  readonly spaceID = input.required<string>();
  readonly eventID = input.required<string>();

  protected title = '';
  protected start = '';
  protected location = '';
  protected description = '';
  /**
   * Optional capacity cap — pre-filled from the event when set, empty means
   * uncapped. Only sent in the update body when the user has a value or clears
   * an existing cap (sent as null via the backend's *int). For simplicity we
   * track it as a string and parse on save.
   */
  protected capacityInput: CapacityInput = '';

  protected readonly loading = signal(true);
  protected readonly loadFailed = signal(false);
  protected readonly saving = signal(false);
  protected readonly error = signal<string | undefined>(undefined);

  ngOnInit(): void {
    this.eventService.getEvent(this.spaceID(), this.eventID()).subscribe({
      next: (event) => {
        this.title = event.title;
        this.start = event.start;
        this.location = event.location;
        this.description = event.description ?? '';
        // Pre-fill capacity when set (capacity field may be absent for uncapped events).
        const evWithCap = event as { capacity?: number };
        this.capacityInput =
          evWithCap.capacity ? String(evWithCap.capacity) : '';
        this.loading.set(false);
      },
      error: (err: unknown) => {
        this.loading.set(false);
        this.loadFailed.set(true);
        this.errorLogger.logError(err, 'Failed to load event.');
        this.error.set(extractErrorMessage(err, 'Failed to load event.'));
      },
    });
  }

  protected get canSave(): boolean {
    return (
      !this.saving() &&
      this.title.trim().length > 0 &&
      this.start.trim().length > 0 &&
      this.location.trim().length > 0
    );
  }

  protected save(): void {
    if (!this.canSave) {
      return;
    }
    const request: IUpdateEventRequest & { capacity?: number | null } = {
      title: this.title.trim(),
      start: this.start,
      location: this.location.trim(),
      description: this.description.trim(),
    };
    // Send capacity only when the field has a positive integer value.
    // Clearing the field sends null to remove the cap (backend accepts *int).
    const capacity = parseCapacity(this.capacityInput);
    if (capacity) {
      request.capacity = capacity;
    } else if (isCapacityCleared(this.capacityInput)) {
      // Explicitly cleared — send null to signal "remove cap".
      request.capacity = null;
    }

    this.saving.set(true);
    this.error.set(undefined);
    this.eventService
      .updateEvent(this.spaceID(), this.eventID(), request)
      .subscribe({
        next: (event) => {
          void this.router.navigate([
            '/space',
            this.spaceType(),
            this.spaceID(),
            'events',
            event.id,
          ]);
        },
        error: (err: unknown) => {
          this.saving.set(false);
          this.errorLogger.logError(err, 'Failed to save event.');
          this.error.set(extractErrorMessage(err, 'Failed to save event.'));
        },
      });
  }
}
