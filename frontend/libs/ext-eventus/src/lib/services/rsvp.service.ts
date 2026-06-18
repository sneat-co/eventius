import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { IRsvp, IRsvpContext, ISubmitRsvpRequest } from '../models/rsvp';
import { EVENTUS_API_BASE_URL } from './event.service';

/**
 * Typed client for the Eventus RSVP API (`typespec/api4eventus-rsvp.tsp`).
 *
 * Both operations are token-gated and PUBLIC (no auth required) — mirroring the
 * EventService idiom (shared `EVENTUS_API_BASE_URL`). Resolving a token returns
 * only the event display context; submitting records the response and NEVER
 * joins the responder to the host's space.
 */
@Injectable({ providedIn: 'root' })
export class RsvpService {
  private readonly http = inject(HttpClient);
  private readonly baseUrl = inject(EVENTUS_API_BASE_URL);

  private rsvpUrl(token: string): string {
    return `${this.baseUrl}/api4eventus/rsvp/${encodeURIComponent(token)}`;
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
}
