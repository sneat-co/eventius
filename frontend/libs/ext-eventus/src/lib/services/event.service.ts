import { HttpClient } from '@angular/common/http';
import { InjectionToken, Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import {
  ICreateEventRequest,
  IEvent,
  IUpdateEventRequest,
} from '../models/event';

/**
 * Base URL the Eventus API is served from (without a trailing slash), e.g.
 * `https://api.sneat.app`. Defaults to '' so requests are relative to the
 * app origin (`/api4eventus/...`). The app shell can override it.
 */
export const EVENTUS_API_BASE_URL = new InjectionToken<string>(
  'EVENTUS_API_BASE_URL',
  { providedIn: 'root', factory: () => '' },
);

/**
 * Typed client for the Eventus event API (`typespec/api4eventus.tsp`).
 *
 * One method per contract operation, each returning an Observable — mirroring
 * the listus service idiom. Errors surface as the raw `HttpErrorResponse`
 * whose `error` is an `IApiError` body; callers handle them.
 */
@Injectable({ providedIn: 'root' })
export class EventService {
  private readonly http = inject(HttpClient);
  private readonly baseUrl = inject(EVENTUS_API_BASE_URL);

  private eventsUrl(spaceID: string): string {
    return `${this.baseUrl}/api4eventus/spaces/${encodeURIComponent(spaceID)}/events`;
  }

  private eventUrl(spaceID: string, eventID: string): string {
    return `${this.eventsUrl(spaceID)}/${encodeURIComponent(eventID)}`;
  }

  /** Create an event within the space. (AC: host-creates-event) */
  createEvent(
    spaceID: string,
    request: ICreateEventRequest,
  ): Observable<IEvent> {
    return this.http.post<IEvent>(this.eventsUrl(spaceID), request);
  }

  /** List the space's events. (AC: host-creates-event — listable) */
  listEvents(spaceID: string): Observable<IEvent[]> {
    return this.http.get<IEvent[]>(this.eventsUrl(spaceID));
  }

  /** Fetch a single event by id. (AC: host-creates-event — retrievable) */
  getEvent(spaceID: string, eventID: string): Observable<IEvent> {
    return this.http.get<IEvent>(this.eventUrl(spaceID, eventID));
  }

  /** Edit an event's fields. Host-only (enforced by backend). (AC: only-host-edits) */
  updateEvent(
    spaceID: string,
    eventID: string,
    request: IUpdateEventRequest,
  ): Observable<IEvent> {
    return this.http.put<IEvent>(this.eventUrl(spaceID, eventID), request);
  }

  /** Cancel an event (sets status: cancelled). Host-only. (AC: only-host-edits) */
  cancelEvent(spaceID: string, eventID: string): Observable<IEvent> {
    return this.http.post<IEvent>(
      `${this.eventUrl(spaceID, eventID)}/cancel`,
      {},
    );
  }
}
