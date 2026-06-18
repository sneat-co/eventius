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
//
// Attribution by link type (Task 5): when the resolved context is an OPEN link
// (`kind === 'open'`) the form REQUIRES a free-text "Your name" (no guest-list
// selection) and blocks submit until it is filled; a per-invitee link
// (`kind === 'invitee'`) hides that field (attribution comes from the
// invitation). After a successful submit the responder can re-open the form to
// change their response while the event is open — re-`submitRsvp` for a
// per-invitee link, or `updateRsvp` keyed by the saved rsvp id for an open link.
// (AC: rsvp-full-fields-captured, no-rsvp-zeroes-headcount, rsvp-does-not-join-space,
//  attribution-by-link-type, rsvp-can-be-changed)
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

  /** True while the responder is editing a previously-submitted response. */
  protected readonly editing = signal(false);

  // Form fields.
  protected status: RsvpStatus = 'yes';
  protected adults = 1;
  protected children = 0;
  protected dietary = '';
  protected comment = '';
  protected selfIdentifiedName = '';
  protected selfIdentifiedFamilyName = '';

  /** True for an open link — the responder must self-identify. */
  protected isOpenLink(): boolean {
    return this.context()?.kind === 'open';
  }

  /** Block submit until an open-link responder has typed their name. */
  protected canSubmit(): boolean {
    if (this.submitting()) {
      return false;
    }
    if (this.isOpenLink() && !this.selfIdentifiedName.trim()) {
      return false;
    }
    return true;
  }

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

  /**
   * Submit (or re-submit) the RSVP. On status "no" the backend zeroes the
   * headcounts. For an open link an already-saved response is updated by its id
   * (AC: rsvp-can-be-changed); otherwise a new submission is posted (a
   * per-invitee re-submit is keyed by the invitation server-side).
   */
  protected submit(): void {
    if (!this.canSubmit()) {
      return;
    }
    this.submitting.set(true);
    this.error.set(undefined);

    const request = buildRsvpRequest({
      status: this.status,
      adults: this.adults,
      children: this.children,
      dietary: this.dietary,
      comment: this.comment,
      selfIdentifiedName: this.isOpenLink() ? this.selfIdentifiedName : '',
      selfIdentifiedFamilyName: this.isOpenLink()
        ? this.selfIdentifiedFamilyName
        : '',
    });

    const existing = this.submitted();
    const save$ =
      existing && this.isOpenLink()
        ? this.rsvpService.updateRsvp(this.token(), existing.id, request)
        : this.rsvpService.submitRsvp(this.token(), request);

    save$.subscribe({
      next: (rsvp) => {
        this.submitted.set(rsvp);
        this.editing.set(false);
        this.submitting.set(false);
      },
      error: (err: unknown) => {
        this.submitting.set(false);
        this.error.set(extractErrorMessage(err, 'Failed to submit RSVP.'));
      },
    });
  }

  /** Re-open the form to change an already-submitted response (event still open). */
  protected changeResponse(): void {
    this.error.set(undefined);
    this.editing.set(true);
  }
}
