import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { IRsvpLink } from '../models/rsvp-link';
import { EVENTUS_API_BASE_URL } from './event.service';

/**
 * Typed client for the Eventus links API (`typespec/api4eventus-links.tsp`).
 *
 * One method per host-only contract operation, each returning an Observable —
 * mirroring the EventService idiom (shared `EVENTUS_API_BASE_URL`). The caller
 * renders the QR from the returned `url`.
 */
@Injectable({ providedIn: 'root' })
export class LinkService {
  private readonly http = inject(HttpClient);
  private readonly baseUrl = inject(EVENTUS_API_BASE_URL);

  private eventUrl(spaceID: string, eventID: string): string {
    return (
      `${this.baseUrl}/api4eventus/spaces/${encodeURIComponent(spaceID)}` +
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
