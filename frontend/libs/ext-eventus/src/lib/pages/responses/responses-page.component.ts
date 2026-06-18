import { DatePipe } from '@angular/common';
import { Component, OnInit, computed, inject, input, signal } from '@angular/core';
import { forkJoin } from 'rxjs';
import {
  IonBackButton,
  IonButtons,
  IonContent,
  IonHeader,
  IonItem,
  IonLabel,
  IonList,
  IonListHeader,
  IonNote,
  IonSpinner,
  IonText,
  IonTitle,
  IonToolbar,
} from '@ionic/angular/standalone';
import { IInvitation } from '../../models/invitation';
import { IRsvp } from '../../models/rsvp';
import { extractErrorMessage } from '../../services/api-error';
import { InvitationService } from '../../services/invitation.service';
import { RsvpService } from '../../services/rsvp.service';

/** An invitation row annotated with the invitee's current response (if any). */
interface IInviteeResponse {
  readonly invitation: IInvitation;
  readonly rsvp?: IRsvp;
}

// Host "responses" view for an event. Correlates the event's invitations
// (listInvitations) with its RSVPs (listRsvps) by `invitationID` to show which
// invitees responded and their current response; open-link responses (no
// invitationID) are listed separately by `selfIdentifiedName`. Because the host
// always sees the latest stored RSVP, a changed response is reflected here on
// reload. (AC: attribution-by-link-type, rsvp-can-be-changed)
@Component({
  selector: 'eventus-responses-page',
  templateUrl: './responses-page.component.html',
  imports: [
    DatePipe,
    IonHeader,
    IonToolbar,
    IonTitle,
    IonButtons,
    IonBackButton,
    IonContent,
    IonList,
    IonListHeader,
    IonItem,
    IonLabel,
    IonNote,
    IonText,
    IonSpinner,
  ],
})
export class ResponsesPageComponent implements OnInit {
  private readonly invitationService = inject(InvitationService);
  private readonly rsvpService = inject(RsvpService);

  readonly spaceID = input.required<string>();
  readonly eventID = input.required<string>();

  protected readonly invitations = signal<IInvitation[]>([]);
  protected readonly rsvps = signal<IRsvp[]>([]);
  protected readonly loading = signal(true);
  protected readonly error = signal<string | undefined>(undefined);

  /** Each invitation paired with the RSVP that attributes to it, if any. */
  protected readonly inviteeResponses = computed<IInviteeResponse[]>(() => {
    const byInvitation = new Map<string, IRsvp>();
    for (const rsvp of this.rsvps()) {
      if (rsvp.invitationID) {
        byInvitation.set(rsvp.invitationID, rsvp);
      }
    }
    return this.invitations().map((invitation) => ({
      invitation,
      rsvp: byInvitation.get(invitation.id),
    }));
  });

  /** Open-link responses (self-identified, no invitation attribution). */
  protected readonly openResponses = computed<IRsvp[]>(() =>
    this.rsvps().filter((rsvp) => !rsvp.invitationID),
  );

  ngOnInit(): void {
    forkJoin({
      invitations: this.invitationService.listInvitations(
        this.spaceID(),
        this.eventID(),
      ),
      rsvps: this.rsvpService.listRsvps(this.spaceID(), this.eventID()),
    }).subscribe({
      next: ({ invitations, rsvps }) => {
        this.invitations.set(invitations);
        this.rsvps.set(rsvps);
        this.loading.set(false);
      },
      error: (err: unknown) => {
        this.loading.set(false);
        this.error.set(extractErrorMessage(err, 'Failed to load responses.'));
      },
    });
  }
}
