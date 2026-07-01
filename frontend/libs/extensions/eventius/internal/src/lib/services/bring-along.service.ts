import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import {
  EVENTIUS_API_BASE_URL,
  IBringAlongService,
  IBringAlongSlot,
  IClaimSlotRequest,
  IDefineSlotRequest,
  IReleaseSlotRequest,
} from '@sneat/extension-eventius-contract';
import { Observable } from 'rxjs';

/**
 * Typed client for the Eventius bring-along API
 * (`typespec/api4eventius-bringalong.tsp`).
 *
 * One method per contract operation, each returning an Observable — mirroring
 * the EventService idiom (shared `EVENTIUS_API_BASE_URL`). Errors surface as the
 * raw `HttpErrorResponse` whose `error` is an `IApiError` body; a claim on an
 * already-claimed slot surfaces as a 409.
 */
@Injectable({ providedIn: 'root' })
export class BringAlongService implements IBringAlongService {
  private readonly http = inject(HttpClient);
  private readonly baseUrl = inject(EVENTIUS_API_BASE_URL);

  private slotsUrl(spaceID: string, eventID: string): string {
    return (
      `${this.baseUrl}/api4eventius/spaces/${encodeURIComponent(spaceID)}` +
      `/events/${encodeURIComponent(eventID)}/slots`
    );
  }

  private slotUrl(spaceID: string, eventID: string, slotID: string): string {
    return `${this.slotsUrl(spaceID, eventID)}/${encodeURIComponent(slotID)}`;
  }

  /** Define a bring-along slot on the event. Host-only. (AC: host-defines-slots) */
  defineSlot(
    spaceID: string,
    eventID: string,
    request: IDefineSlotRequest,
  ): Observable<IBringAlongSlot> {
    return this.http.post<IBringAlongSlot>(
      this.slotsUrl(spaceID, eventID),
      request,
    );
  }

  /** List the event's slots (open and claimed). (AC: host-defines-slots) */
  listSlots(spaceID: string, eventID: string): Observable<IBringAlongSlot[]> {
    return this.http.get<IBringAlongSlot[]>(this.slotsUrl(spaceID, eventID));
  }

  /** Claim an open slot. 409 if already claimed. (AC: claim-prevents-duplicates) */
  claimSlot(
    spaceID: string,
    eventID: string,
    slotID: string,
    request: IClaimSlotRequest,
  ): Observable<IBringAlongSlot> {
    return this.http.post<IBringAlongSlot>(
      `${this.slotUrl(spaceID, eventID, slotID)}/claim`,
      request,
    );
  }

  /** Release a claimed slot back to open. (AC: claim-prevents-duplicates) */
  releaseSlot(
    spaceID: string,
    eventID: string,
    slotID: string,
    request: IReleaseSlotRequest,
  ): Observable<IBringAlongSlot> {
    return this.http.post<IBringAlongSlot>(
      `${this.slotUrl(spaceID, eventID, slotID)}/release`,
      request,
    );
  }
}
