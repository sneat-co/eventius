import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import {
  EVENTIUS_API_BASE_URL,
  ILinkService,
  IRsvpLink,
} from '@sneat/extension-eventius-contract';
import { Observable } from 'rxjs';

/**
 * Typed client for the Eventius links API (`typespec/api4eventius-links.tsp`).
 *
 * One method per host-only contract operation, each returning an Observable —
 * mirroring the EventService idiom (shared `EVENTIUS_API_BASE_URL`). The caller
 * renders the QR from the returned `url`.
 */
@Injectable({ providedIn: 'root' })
export class LinkService implements ILinkService {
  private readonly http = inject(HttpClient);
  private readonly baseUrl = inject(EVENTIUS_API_BASE_URL);

  private eventUrl(spaceID: string, eventID: string): string {
    return (
      `${this.baseUrl}/api4eventius/spaces/${encodeURIComponent(spaceID)}` +
      `/events/${encodeURIComponent(eventID)}`
    );
  }

  /** Get-or-create the unique RSVP link for one invitation. (AC: per-invitee-link-and-qr-issued) */
  issueInviteeLink(
    spaceID: string,
    eventID: string,
    invitationID: string,
  ): Observable<IRsvpLink> {
    return this.http.post<IRsvpLink>(
      `${this.eventUrl(spaceID, eventID)}/invitations/${encodeURIComponent(invitationID)}/link`,
      {},
    );
  }

  /** Get-or-create the single open (shared) event link. (AC: open-link-issued-and-anonymous) */
  issueOpenLink(spaceID: string, eventID: string): Observable<IRsvpLink> {
    return this.http.post<IRsvpLink>(
      `${this.eventUrl(spaceID, eventID)}/open-link`,
      {},
    );
  }
}
