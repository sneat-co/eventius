import { DatePipe } from '@angular/common';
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
import { IEvent } from '../../models/event';
import { EventService } from '../../services/event.service';
import { extractErrorMessage } from '../../services/api-error';

// Host screen showing a single event (GET) with host actions: edit (-> edit
// page, PUT) and cancel (POST .../cancel). (AC: host-creates-event, only-host-edits)
@Component({
  selector: 'eventus-event-page',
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
  private readonly eventService = inject(EventService);
  private readonly router = inject(Router);
  private readonly alertCtrl = inject(AlertController);

  readonly spaceType = input.required<string>();
  readonly spaceID = input.required<string>();
  readonly eventID = input.required<string>();

  protected readonly event = signal<IEvent | undefined>(undefined);
  protected readonly loading = signal(true);
  protected readonly error = signal<string | undefined>(undefined);
  protected readonly cancelling = signal(false);

  ngOnInit(): void {
    this.load();
  }

  private load(): void {
    this.loading.set(true);
    this.error.set(undefined);
    this.eventService.getEvent(this.spaceID(), this.eventID()).subscribe({
      next: (event) => {
        this.event.set(event);
        this.loading.set(false);
      },
      error: (err: unknown) => {
        this.loading.set(false);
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
        this.event.set(event);
        this.cancelling.set(false);
      },
      error: (err: unknown) => {
        this.cancelling.set(false);
        this.error.set(extractErrorMessage(err, 'Failed to cancel event.'));
      },
    });
  }
}
