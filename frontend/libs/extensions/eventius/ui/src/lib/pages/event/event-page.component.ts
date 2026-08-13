import { DatePipe } from '@angular/common';
import { ERROR_LOGGER } from '../error-logger.token';
import { Component, OnInit, inject, input, signal } from '@angular/core';
import { Router } from '@angular/router';
import {
  AlertController,
  IonBackButton,
  IonButton,
  IonButtons,
  IonContent,
  IonHeader,
  IonItem,
  IonLabel,
  IonList,
  IonNote,
  IonSpinner,
  IonText,
  IonTitle,
  IonToolbar,
} from '@ionic/angular/standalone';
import {
  EVENT_SERVICE,
  extractErrorMessage,
  IEvent,
  IEventService,
} from '@sneat/extension-eventius-contract';
import { Observable } from 'rxjs';

/**
 * IEvent extended with capacity fields (omitempty from backend when cap is set).
 * The published contract package pre-dates the capacity feature.
 * (AC: cap-visible)
 */
interface IEventWithCapacity extends IEvent {
  readonly capacity?: number;
  readonly confirmedHeadcount?: number;
}

/** Shape returned by the duplicate endpoint. */
interface IDuplicateEventResponse {
  readonly id: string;
}

/**
 * Locally-extended service interface that adds the duplicate operation.
 * The base IEventService (contract 0.0.1) pre-dates this feature.
 */
interface IEventServiceWithDuplicate extends IEventService {
  duplicateEvent(
    spaceID: string,
    eventID: string,
  ): Observable<IDuplicateEventResponse>;
}

// Host screen showing a single event (GET) with host actions: edit (-> edit
// page, PUT), cancel (POST .../cancel), and duplicate for next week (POST
// .../duplicate). (AC: host-creates-event, only-host-edits, one-action, cap-visible)
@Component({
  selector: 'eventius-event-page',
  templateUrl: './event-page.component.html',
  imports: [
    DatePipe,
    IonHeader,
    IonToolbar,
    IonTitle,
    IonButtons,
    IonBackButton,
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
export class EventPageComponent implements OnInit {
  private readonly eventService = inject(
    EVENT_SERVICE,
  ) as IEventServiceWithDuplicate;
  private readonly router = inject(Router);
  private readonly errorLogger = inject(ERROR_LOGGER);
  private readonly alertCtrl = inject(AlertController);

  readonly spaceType = input.required<string>();
  readonly spaceID = input.required<string>();
  readonly eventID = input.required<string>();

  protected readonly event = signal<IEventWithCapacity | undefined>(undefined);
  protected readonly loading = signal(true);
  protected readonly error = signal<string | undefined>(undefined);
  protected readonly cancelling = signal(false);
  protected readonly duplicating = signal(false);

  ngOnInit(): void {
    this.load();
  }

  private load(): void {
    this.loading.set(true);
    this.error.set(undefined);
    this.eventService.getEvent(this.spaceID(), this.eventID()).subscribe({
      next: (event) => {
        this.event.set(event as IEventWithCapacity);
        this.loading.set(false);
      },
      error: (err: unknown) => {
        this.loading.set(false);
        this.errorLogger.logError(err, 'Failed to load event.');
        this.error.set(extractErrorMessage(err, 'Failed to load event.'));
      },
    });
  }

  protected edit(): void {
    void this.router.navigate([
      '/space',
      this.spaceType(),
      this.spaceID(),
      'events',
      this.eventID(),
      'edit',
    ]);
  }

  protected manageInvitees(): void {
    void this.router.navigate([
      '/space',
      this.spaceType(),
      this.spaceID(),
      'events',
      this.eventID(),
      'invitees',
    ]);
  }

  protected shareLinks(): void {
    void this.router.navigate([
      '/space',
      this.spaceType(),
      this.spaceID(),
      'events',
      this.eventID(),
      'share-links',
    ]);
  }

  protected responses(): void {
    void this.router.navigate([
      '/space',
      this.spaceType(),
      this.spaceID(),
      'events',
      this.eventID(),
      'responses',
    ]);
  }

  protected bringAlong(): void {
    void this.router.navigate([
      '/space',
      this.spaceType(),
      this.spaceID(),
      'events',
      this.eventID(),
      'bring-along',
    ]);
  }

  protected async confirmCancel(): Promise<void> {
    const alert = await this.alertCtrl.create({
      header: 'Cancel event?',
      message: 'This marks the event as cancelled.',
      buttons: [
        { text: 'Keep', role: 'cancel' },
        {
          text: 'Cancel event',
          role: 'destructive',
          handler: () => {
            this.cancelEvent();
          },
        },
      ],
    });
    await alert.present();
  }

  private cancelEvent(): void {
    this.cancelling.set(true);
    this.error.set(undefined);
    this.eventService.cancelEvent(this.spaceID(), this.eventID()).subscribe({
      next: (event) => {
        this.event.set(event as IEventWithCapacity);
        this.cancelling.set(false);
      },
      error: (err: unknown) => {
        this.cancelling.set(false);
        this.errorLogger.logError(err, 'Failed to cancel event.');
        this.error.set(extractErrorMessage(err, 'Failed to cancel event.'));
      },
    });
  }

  /**
   * Confirm then duplicate the event forward one week. On success navigate to
   * the new event's host view with replaceUrl so the back-button skips this
   * page. (AC: one-action, clone-forward)
   */
  protected async confirmDuplicate(): Promise<void> {
    const alert = await this.alertCtrl.create({
      header: 'Duplicate for next week?',
      message:
        'Creates a new event one week ahead with the same details but no RSVPs or share links.',
      buttons: [
        { text: 'Cancel', role: 'cancel' },
        {
          text: 'Duplicate',
          handler: () => {
            this.duplicateEvent();
          },
        },
      ],
    });
    await alert.present();
  }

  private duplicateEvent(): void {
    this.duplicating.set(true);
    this.error.set(undefined);
    this.eventService.duplicateEvent(this.spaceID(), this.eventID()).subscribe({
      next: (created) => {
        this.duplicating.set(false);
        void this.router.navigate(
          ['/space', this.spaceType(), this.spaceID(), 'events', created.id],
          { replaceUrl: true },
        );
      },
      error: (err: unknown) => {
        this.duplicating.set(false);
        this.errorLogger.logError(err, 'Failed to duplicate event.');
        this.error.set(extractErrorMessage(err, 'Failed to duplicate event.'));
      },
    });
  }
}
