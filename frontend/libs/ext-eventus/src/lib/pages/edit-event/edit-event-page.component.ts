import { Component, OnInit, inject, input, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { Router } from '@angular/router';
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
import { IUpdateEventRequest } from '../../models/event';
import { EventService } from '../../services/event.service';
import { extractErrorMessage } from '../../services/api-error';

// Host screen to edit an event's title/date-time/location/description (PUT).
// Loads the current event to prefill the form. (AC: only-host-edits)
@Component({
  selector: 'eventus-edit-event-page',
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
  private readonly eventService = inject(EventService);
  private readonly router = inject(Router);

  readonly spaceType = input.required<string>();
  readonly spaceID = input.required<string>();
  readonly eventID = input.required<string>();

  protected title = '';
  protected start = '';
  protected location = '';
  protected description = '';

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
        this.loading.set(false);
      },
      error: (err: unknown) => {
        this.loading.set(false);
        this.loadFailed.set(true);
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
    const request: IUpdateEventRequest = {
      title: this.title.trim(),
      start: this.start,
      location: this.location.trim(),
      description: this.description.trim(),
    };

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
          this.error.set(extractErrorMessage(err, 'Failed to save event.'));
        },
      });
  }
}
