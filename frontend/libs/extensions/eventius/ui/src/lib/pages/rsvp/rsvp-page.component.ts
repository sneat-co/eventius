import { DatePipe } from '@angular/common';
import { HttpErrorResponse } from '@angular/common/http';
import { ERROR_LOGGER } from '../error-logger.token';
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
} from '@ionic/angular';
import {
  buildRsvpRequest,
  extractErrorMessage,
  IRsvp,
  IRsvpContext,
  RSVP_SERVICE,
  RsvpStatus,
} from '@sneat/extension-eventius-contract';

/**
 * IRsvpContext extended with capacity fields returned by the resolve-token
 * endpoint when the event has a cap. The contract package pre-dates this
 * feature. (AC: cap-visible)
 */
interface IRsvpContextWithCapacity extends IRsvpContext {
  readonly capacity?: number;
  readonly confirmedHeadcount?: number;
}

const INVALID_RSVP_LINK_MESSAGE = 'This RSVP link is invalid.';

/** Keep missing RSVP tokens on the public invalid-link UX. */
export function getRsvpResolveErrorMessage(err: unknown): string {
  if (
    err instanceof HttpErrorResponse &&
    err.status === 404 &&
    (err.error as { code?: string } | null)?.code === 'not_found'
  ) {
    return INVALID_RSVP_LINK_MESSAGE;
  }

  return extractErrorMessage(err, INVALID_RSVP_LINK_MESSAGE);
}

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
//
// Capacity (AC: cap-visible, cap-enforced): when the context carries a cap, the
// page shows "N of C confirmed". When the event is full a 409 / event_full from
// the submit endpoint sets `eventFull` — yes is disabled with a clear message;
// maybe/no remain selectable.
// (AC: rsvp-full-fields-captured, no-rsvp-zeroes-headcount, rsvp-does-not-join-space,
//  attribution-by-link-type, rsvp-can-be-changed, cap-visible, cap-enforced)
@Component({
  selector: 'eventius-rsvp-page',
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
  private readonly rsvpService = inject(RSVP_SERVICE);
  private readonly errorLogger = inject(ERROR_LOGGER);

  /** Opaque link token from the route, bound via component-input-binding. */
  readonly token = input.required<string>();

  protected readonly context = signal<IRsvpContextWithCapacity | undefined>(
    undefined,
  );
  protected readonly loading = signal(true);
  protected readonly submitting = signal(false);
  protected readonly error = signal<string | undefined>(undefined);
  protected readonly submitted = signal<IRsvp | undefined>(undefined);

  /** True while the responder is editing a previously-submitted response. */
  protected readonly editing = signal(false);

  /**
   * Set to true after a 409 event_full rejection. Disables yes but leaves
   * maybe/no selectable. (AC: cap-enforced)
   */
  protected readonly eventFull = signal(false);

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

  /** True when the event is at or over its cap. (AC: cap-enforced) */
  protected isEventFull(): boolean {
    return this.eventFull();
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

  /** Disable the yes segment button when the event is full. (AC: cap-enforced) */
  protected isYesDisabled(): boolean {
    return this.eventFull() && this.status === 'yes';
  }

  ngOnInit(): void {
    this.rsvpService.resolveToken(this.token()).subscribe({
      next: (ctx) => {
        this.context.set(ctx as IRsvpContextWithCapacity);
        this.loading.set(false);
        // If the event is already known to be full from the context, set
        // eventFull so the yes button is pre-disabled.
        const capCtx = ctx as IRsvpContextWithCapacity;
        if (
          capCtx.capacity &&
          capCtx.confirmedHeadcount !== undefined &&
          capCtx.confirmedHeadcount >= capCtx.capacity
        ) {
          this.eventFull.set(true);
          if (this.status === 'yes') {
            this.status = 'maybe';
          }
        }
      },
      error: (err: unknown) => {
        this.loading.set(false);
        this.errorLogger.logError(err, INVALID_RSVP_LINK_MESSAGE);
        this.error.set(getRsvpResolveErrorMessage(err));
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
   *
   * A 409 with code `event_full` sets `eventFull` signal and shows a clear
   * "This event is full" message — yes is disabled, maybe/no remain allowed.
   * (AC: cap-enforced)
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
        if (
          err instanceof HttpErrorResponse &&
          err.status === 409 &&
          (err.error as { code?: string })?.code === 'event_full'
        ) {
          // Event is now full — show the full state, disable yes.
          this.eventFull.set(true);
          if (this.status === 'yes') {
            this.status = 'maybe';
          }
        } else {
          this.errorLogger.logError(err, 'Failed to submit RSVP.');
          this.error.set(extractErrorMessage(err, 'Failed to submit RSVP.'));
        }
      },
    });
  }

  /** Re-open the form to change an already-submitted response (event still open). */
  protected changeResponse(): void {
    this.error.set(undefined);
    this.editing.set(true);
  }
}
