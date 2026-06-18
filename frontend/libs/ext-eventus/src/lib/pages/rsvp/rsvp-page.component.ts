import { DatePipe } from '@angular/common';
import { Component, OnInit, inject, input, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import {
  IonButton,
  IonContent,
  IonHeader,
  IonInput,
  IonItem,
  IonLabel,
  IonList,
  IonNote,
  IonSegment,
  IonSegmentButton,
  IonSpinner,
  IonText,
  IonTextarea,
  IonTitle,
  IonToolbar,
} from '@ionic/angular/standalone';
import {
  IRsvp,
  IRsvpContext,
  RsvpStatus,
  buildRsvpRequest,
} from '../../models/rsvp';
import { extractErrorMessage } from '../../services/api-error';
import { RsvpService } from '../../services/rsvp.service';

// Public responder RSVP page routed by token (`/r/:token`). On load it resolves
// the token to show the event title/date/location and whether it's still open.
// The form captures status (yes/no/maybe), adults & children counts, dietary
// notes and a comment. When status is "no", the headcount inputs are hidden
// (the backend zeroes them regardless). Works fully anonymously — there is NO
// login or join/account-creation step.
// (AC: rsvp-full-fields-captured, no-rsvp-zeroes-headcount, rsvp-does-not-join-space)
@Component({
  selector: 'eventus-rsvp-page',
  templateUrl: './rsvp-page.component.html',
  imports: [
    DatePipe,
    FormsModule,
    IonHeader,
    IonToolbar,
    IonTitle,
    IonContent,
    IonList,
    IonItem,
    IonLabel,
    IonInput,
    IonTextarea,
    IonNote,
    IonText,
    IonButton,
    IonSpinner,
    IonSegment,
    IonSegmentButton,
  ],
})
export class RsvpPageComponent implements OnInit {
  private readonly rsvpService = inject(RsvpService);

  /** Opaque link token from the route, bound via component-input-binding. */
  readonly token = input.required<string>();

  protected readonly context = signal<IRsvpContext | undefined>(undefined);
  protected readonly loading = signal(true);
  protected readonly submitting = signal(false);
  protected readonly error = signal<string | undefined>(undefined);
  protected readonly submitted = signal<IRsvp | undefined>(undefined);

  // Form fields.
  protected status: RsvpStatus = 'yes';
  protected adults = 1;
  protected children = 0;
  protected dietary = '';
  protected comment = '';

  ngOnInit(): void {
    this.rsvpService.resolveToken(this.token()).subscribe({
      next: (ctx) => {
        this.context.set(ctx);
        this.loading.set(false);
      },
      error: (err: unknown) => {
        this.loading.set(false);
        this.error.set(extractErrorMessage(err, 'This RSVP link is invalid.'));
      },
    });
  }

  /** Bump a headcount, never below zero. */
  protected adjust(field: 'adults' | 'children', delta: number): void {
    this[field] = Math.max(0, this[field] + delta);
  }

  /** Submit the RSVP. On status "no" the backend zeroes the headcounts. */
  protected submit(): void {
    if (this.submitting()) {
      return;
    }
    this.submitting.set(true);
    this.error.set(undefined);

    this.rsvpService
      .submitRsvp(
        this.token(),
        buildRsvpRequest({
          status: this.status,
          adults: this.adults,
          children: this.children,
          dietary: this.dietary,
          comment: this.comment,
        }),
      )
      .subscribe({
        next: (rsvp) => {
          this.submitted.set(rsvp);
          this.submitting.set(false);
        },
        error: (err: unknown) => {
          this.submitting.set(false);
          this.error.set(extractErrorMessage(err, 'Failed to submit RSVP.'));
        },
      });
  }
}
