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
} from '@ionic/angular';
import {
  extractErrorMessage,
  IInvitation,
  INVITATION_SERVICE,
  IRsvpLink,
  LINK_SERVICE,
} from '@sneat/extension-eventius-contract';
import { toSvg } from 'better-qr';

/** A resolved link plus its server-renderable SVG QR data URL. */
interface IRenderedLink {
  link: IRsvpLink;
  qr: string;
}

// Host screen to distribute RSVP links: a unique tokenized link + QR per
// invitation, and one open (shared) event link + QR. Links are copied via the
// Clipboard API; SVG QR images are safe to render in browsers and SSR.
@Component({
  selector: 'eventius-share-links-page',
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
  private readonly invitationService = inject(INVITATION_SERVICE);
  private readonly linkService = inject(LINK_SERVICE);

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
          this.inviteeLinks.update((map) => ({
            ...map,
            [invitationID]: this.render(link),
          }));
        },
        error: (err: unknown) =>
          this.error.set(extractErrorMessage(err, 'Failed to issue link.')),
      });
  }

  protected getOpenLink(): void {
    this.error.set(undefined);
    this.linkService.issueOpenLink(this.spaceID(), this.eventID()).subscribe({
      next: (link) => {
        this.openLink.set(this.render(link));
      },
      error: (err: unknown) =>
        this.error.set(extractErrorMessage(err, 'Failed to issue open link.')),
    });
  }

  protected copy(url: string): void {
    void navigator.clipboard.writeText(url);
  }

  private render(link: IRsvpLink): IRenderedLink {
    const svg = toSvg(link.url, {
      errorCorrectionLevel: 'M',
      margin: 2,
      moduleSize: 4,
    });
    return {
      link,
      qr: `data:image/svg+xml;charset=utf-8,${encodeURIComponent(svg)}`,
    };
  }
}
