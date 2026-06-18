import { DatePipe } from '@angular/common';
import { Component, OnInit, inject, input, signal } from '@angular/core';
import {
  IonBackButton,
  IonButton,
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
import { IInvitation, InviteeType } from '../../models/invitation';
import { extractErrorMessage } from '../../services/api-error';
import { InvitationService } from '../../services/invitation.service';
import {
  EVENTUS_INVITEE_SOURCE,
  IInviteeFamily,
  IInviteePerson,
} from '../../services/invitee-source';

// Host screen to manage an event's invitees: pick an existing family or person
// (from the injected source) and record the invitation by id only — the host
// never types a name or contact detail. Also lists current invitations.
// (AC: invite-family-from-contacts)
@Component({
  selector: 'eventus-invitees-page',
  templateUrl: './invitees-page.component.html',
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
    IonListHeader,
    IonItem,
    IonLabel,
    IonNote,
    IonText,
    IonSpinner,
  ],
})
export class InviteesPageComponent implements OnInit {
  private readonly invitationService = inject(InvitationService);
  private readonly inviteeSource = inject(EVENTUS_INVITEE_SOURCE);

  readonly spaceID = input.required<string>();
  readonly eventID = input.required<string>();

  protected readonly families = signal<IInviteeFamily[]>([]);
  protected readonly persons = signal<IInviteePerson[]>([]);
  protected readonly invitations = signal<IInvitation[]>([]);

  protected readonly loading = signal(true);
  protected readonly submitting = signal(false);
  protected readonly error = signal<string | undefined>(undefined);

  ngOnInit(): void {
    this.inviteeSource.families(this.spaceID()).subscribe((f) => this.families.set(f));
    this.inviteeSource.persons(this.spaceID()).subscribe((p) => this.persons.set(p));
    this.loadInvitations();
  }

  private loadInvitations(): void {
    this.loading.set(true);
    this.invitationService
      .listInvitations(this.spaceID(), this.eventID())
      .subscribe({
        next: (invitations) => {
          this.invitations.set(invitations);
          this.loading.set(false);
        },
        error: (err: unknown) => {
          this.loading.set(false);
          this.error.set(extractErrorMessage(err, 'Failed to load invitations.'));
        },
      });
  }

  /** Invite a family by its space id — no name/detail is sent. */
  protected inviteFamily(family: IInviteeFamily): void {
    this.add({ inviteeType: 'family', familySpaceID: family.id });
  }

  /** Invite a person by their contact id — no name/detail is sent. */
  protected invitePerson(person: IInviteePerson): void {
    this.add({ inviteeType: 'person', contactID: person.id });
  }

  private add(request: {
    inviteeType: InviteeType;
    familySpaceID?: string;
    contactID?: string;
  }): void {
    if (this.submitting()) {
      return;
    }
    this.submitting.set(true);
    this.error.set(undefined);
    this.invitationService
      .addInvitee(this.spaceID(), this.eventID(), request)
      .subscribe({
        next: (invitation) => {
          this.invitations.update((list) => [...list, invitation]);
          this.submitting.set(false);
        },
        error: (err: unknown) => {
          this.submitting.set(false);
          this.error.set(extractErrorMessage(err, 'Failed to add invitee.'));
        },
      });
  }
}
