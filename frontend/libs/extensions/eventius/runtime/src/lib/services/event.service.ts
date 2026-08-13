import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import {
  EVENTIUS_API_BASE_URL,
  IEvent,
  IEventService,
  IUpdateEventRequest,
} from '@sneat/extension-eventius-contract';
import { Observable } from 'rxjs';

/** Response body returned by the duplicate endpoint. */
export interface IDuplicateEventResponse {
  readonly id: string;
}

/**
 * Typed client for the Eventius event API (`typespec/api4eventius.tsp`).
 *
 * One method per contract operation, each returning an Observable — mirroring
 * the listus service idiom. Errors surface as the raw `HttpErrorResponse`
 * whose `error` is an `IApiError` body; callers handle them.
 */
@Injectable({ providedIn: 'root' })
export class EventService implements IEventService {
  private readonly http = inject(HttpClient);
  private readonly baseUrl = inject(EVENTIUS_API_BASE_URL);

  private eventsUrl(spaceID: string): string {
    return `${this.baseUrl}/api4eventius/spaces/${encodeURIComponent(spaceID)}/events`;
  }

  private eventUrl(spaceID: string, eventID: string): string {
    return `${this.eventsUrl(spaceID)}/${encodeURIComponent(eventID)}`;
  }

  // Create now goes through EventiusEventService.createEvent (authenticated
  // SneatApiService, /v0/api4eventius). This bespoke client retains only the
  // read/edit methods still used by the (legacy) event/edit pages.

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

  /**
   * Duplicate an event forward one week. Host-only. Returns the new event id.
   * (AC: one-action, clone-forward)
   */
  duplicateEvent(
    spaceID: string,
    eventID: string,
  ): Observable<IDuplicateEventResponse> {
    return this.http.post<IDuplicateEventResponse>(
      `${this.eventUrl(spaceID, eventID)}/duplicate`,
      {},
    );
  }
}
