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
import * as QRCode from 'qrcode';
import { IInvitation } from '../../models/invitation';
import { IRsvpLink } from '../../models/rsvp-link';
import { extractErrorMessage } from '../../services/api-error';
import { InvitationService } from '../../services/invitation.service';
import { LinkService } from '../../services/link.service';

/** A resolved link plus its rendered QR data URL, shown in the UI. */
interface IRenderedLink {
  link: IRsvpLink;
  qr: string;
}

// Host screen to distribute RSVP links: a unique tokenized link + QR per
// invitation, and one open (shared) event link + QR. QR images are rendered
// client-side from each link's `url`; links are copied via the Clipboard API.
// (AC: per-invitee-link-and-qr-issued, open-link-issued-and-anonymous)
@Component({
  selector: 'eventus-share-links-page',
  templateUrl: './share-links-page.component.html',
  imports: [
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
export class ShareLinksPageComponent implements OnInit {
  private readonly invitationService = inject(InvitationService);
  private readonly linkService = inject(LinkService);

  readonly spaceID = input.required<string>();
  readonly eventID = input.required<string>();

  protected readonly invitations = signal<IInvitation[]>([]);
  protected readonly loading = signal(true);
  protected readonly error = signal<string | undefined>(undefined);

  /** Resolved invitee links keyed by invitation id. */
  protected readonly inviteeLinks = signal<Record<string, IRenderedLink>>({});
  /** The open event link, once issued. */
  protected readonly openLink = signal<IRenderedLink | undefined>(undefined);

  ngOnInit(): void {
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

  protected getInviteeLink(invitationID: string): void {
    this.error.set(undefined);
    this.linkService
      .issueInviteeLink(this.spaceID(), this.eventID(), invitationID)
      .subscribe({
        next: (link) => {
          void this.render(link).then((rendered) =>
            this.inviteeLinks.update((map) => ({
              ...map,
              [invitationID]: rendered,
            })),
          );
        },
        error: (err: unknown) =>
          this.error.set(extractErrorMessage(err, 'Failed to issue link.')),
      });
  }

  protected getOpenLink(): void {
    this.error.set(undefined);
    this.linkService.issueOpenLink(this.spaceID(), this.eventID()).subscribe({
      next: (link) => {
        void this.render(link).then((rendered) => this.openLink.set(rendered));
      },
      error: (err: unknown) =>
        this.error.set(extractErrorMessage(err, 'Failed to issue open link.')),
    });
  }

  protected copy(url: string): void {
    void navigator.clipboard.writeText(url);
  }

  /** Render a QR data URL for the link's `url`. */
  private async render(link: IRsvpLink): Promise<IRenderedLink> {
    const qr = await QRCode.toDataURL(link.url);
    return { link, qr };
  }
}
