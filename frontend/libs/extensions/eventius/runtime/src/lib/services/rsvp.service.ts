import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import {
  EVENTIUS_API_BASE_URL,
  IRsvp,
  IRsvpContext,
  IRsvpService,
  ISubmitRsvpRequest,
} from '@sneat/extension-eventius-contract';
import { Observable } from 'rxjs';

/**
 * Typed client for the Eventius RSVP API (`typespec/api4eventius-rsvp.tsp`).
 *
 * Both operations are token-gated and PUBLIC (no auth required) — mirroring the
 * EventService idiom (shared `EVENTIUS_API_BASE_URL`). Resolving a token returns
 * only the event display context; submitting records the response and NEVER
 * joins the responder to the host's space.
 */
@Injectable({ providedIn: 'root' })
export class RsvpService implements IRsvpService {
  private readonly http = inject(HttpClient);
  private readonly baseUrl = inject(EVENTIUS_API_BASE_URL);

  private rsvpUrl(token: string): string {
    return `${this.baseUrl}/api4eventius/rsvp/${encodeURIComponent(token)}`;
  }

  private rsvpsUrl(spaceID: string, eventID: string): string {
    return (
      `${this.baseUrl}/api4eventius/spaces/${encodeURIComponent(spaceID)}` +
      `/events/${encodeURIComponent(eventID)}/rsvps`
    );
  }

  /** Resolve a token to its public RSVP context (event display info + kind). */
  resolveToken(token: string): Observable<IRsvpContext> {
    return this.http.get<IRsvpContext>(this.rsvpUrl(token));
  }

  /**
   * Submit an RSVP against a link token. No auth required (anonymous).
   * (AC: rsvp-full-fields-captured, no-rsvp-zeroes-headcount, rsvp-does-not-join-space)
   */
  submitRsvp(token: string, request: ISubmitRsvpRequest): Observable<IRsvp> {
    return this.http.post<IRsvp>(this.rsvpUrl(token), request);
  }

  /**
   * Change a previously-submitted RSVP while the event is open (keyed by its
   * `rsvpID`). The latest submission replaces the previous one; rejected once
   * the event is cancelled. (AC: rsvp-can-be-changed)
   */
  updateRsvp(
    token: string,
    rsvpID: string,
    request: ISubmitRsvpRequest,
  ): Observable<IRsvp> {
    return this.http.put<IRsvp>(
      `${this.rsvpUrl(token)}/${encodeURIComponent(rsvpID)}`,
      request,
    );
  }

  /**
   * List the event's RSVPs for the host view. Requires space membership (the
   * caller's bearer token is attached by the app's HTTP interceptor).
   * (AC: attribution-by-link-type, rsvp-can-be-changed — host sees the latest)
   */
  listRsvps(spaceID: string, eventID: string): Observable<IRsvp[]> {
    return this.http.get<IRsvp[]>(this.rsvpsUrl(spaceID, eventID));
  }
}
