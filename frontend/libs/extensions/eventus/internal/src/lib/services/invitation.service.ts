import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import {
  EVENTUS_API_BASE_URL,
  IAddInviteeRequest,
  IInvitation,
  IInvitationService,
} from '@sneat/extension-eventus-contract';
import { Observable } from 'rxjs';

/**
 * Typed client for the Eventus invitations API
 * (`typespec/api4eventus-invitations.tsp`).
 *
 * One method per contract operation, each returning an Observable — mirroring
 * the EventService idiom (shared `EVENTUS_API_BASE_URL`). Errors surface as the
 * raw `HttpErrorResponse` whose `error` is an `IApiError` body.
 */
@Injectable({ providedIn: 'root' })
export class InvitationService implements IInvitationService {
  private readonly http = inject(HttpClient);
  private readonly baseUrl = inject(EVENTUS_API_BASE_URL);

  private invitationsUrl(spaceID: string, eventID: string): string {
    return (
      `${this.baseUrl}/api4eventus/spaces/${encodeURIComponent(spaceID)}` +
      `/events/${encodeURIComponent(eventID)}/invitations`
    );
  }

  /** Add an invitee (family or person) by reference. (AC: invite-family-from-contacts) */
  addInvitee(
    spaceID: string,
    eventID: string,
    request: IAddInviteeRequest,
  ): Observable<IInvitation> {
    return this.http.post<IInvitation>(
      this.invitationsUrl(spaceID, eventID),
      request,
    );
  }

  /** List the event's invitations. (AC: invite-family-from-contacts — recorded) */
  listInvitations(
    spaceID: string,
    eventID: string,
  ): Observable<IInvitation[]> {
    return this.http.get<IInvitation[]>(this.invitationsUrl(spaceID, eventID));
  }
}
