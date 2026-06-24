import { InjectionToken } from '@angular/core';
import { IIdAndBriefAndDbo } from '@sneat/core';
import { Observable } from 'rxjs';
import {
  IBringAlongSlot,
  IClaimSlotRequest,
  IDefineSlotRequest,
  IReleaseSlotRequest,
} from '../models/bring-along';
import {
  ICreateEventResponse,
  ICreateEventRequest,
  IEvent,
  IUpdateEventRequest,
} from '../models/event';
import {
  IEventusEventBrief,
  IEventusEventDbo,
  IEventusEventListItem,
} from '../models/eventus-event';
import { IAddInviteeRequest, IInvitation } from '../models/invitation';
import { IRsvp, IRsvpContext, ISubmitRsvpRequest } from '../models/rsvp';
import { IRsvpLink } from '../models/rsvp-link';

// Runtime-light service contracts the eventus pages/space-menu depend on. Each
// interface mirrors the public surface of the concrete service in the internal
// lib; the implementation is bound to the matching token below via
// provideEventusInternal(). Contract must never import from internal.

/** Bespoke HTTP client for the Eventus event API (read/edit). */
export interface IEventService {
  listEvents(spaceID: string): Observable<IEvent[]>;
  getEvent(spaceID: string, eventID: string): Observable<IEvent>;
  updateEvent(
    spaceID: string,
    eventID: string,
    request: IUpdateEventRequest,
  ): Observable<IEvent>;
  cancelEvent(spaceID: string, eventID: string): Observable<IEvent>;
}

export const EVENT_SERVICE = new InjectionToken<IEventService>('EventService');

/** Firestore-direct access to the eventus hosting overlays + event creation. */
export interface IEventusEventService {
  watchEvents(spaceID: string): Observable<IEventusEventListItem[]>;
  createEvent(
    spaceID: string,
    request: ICreateEventRequest,
  ): Observable<ICreateEventResponse>;
  watchEventOverlays(
    spaceID: string,
  ): Observable<IIdAndBriefAndDbo<IEventusEventBrief, IEventusEventDbo>[]>;
}

export const EVENTUS_EVENT_SERVICE = new InjectionToken<IEventusEventService>(
  'EventusEventService',
);

/** Token-gated, public RSVP API client. */
export interface IRsvpService {
  resolveToken(token: string): Observable<IRsvpContext>;
  submitRsvp(token: string, request: ISubmitRsvpRequest): Observable<IRsvp>;
  updateRsvp(
    token: string,
    rsvpID: string,
    request: ISubmitRsvpRequest,
  ): Observable<IRsvp>;
  listRsvps(spaceID: string, eventID: string): Observable<IRsvp[]>;
}

export const RSVP_SERVICE = new InjectionToken<IRsvpService>('RsvpService');

/** Eventus invitations API client. */
export interface IInvitationService {
  addInvitee(
    spaceID: string,
    eventID: string,
    request: IAddInviteeRequest,
  ): Observable<IInvitation>;
  listInvitations(
    spaceID: string,
    eventID: string,
  ): Observable<IInvitation[]>;
}

export const INVITATION_SERVICE = new InjectionToken<IInvitationService>(
  'InvitationService',
);

/** Eventus links API client (host-only). */
export interface ILinkService {
  issueInviteeLink(
    spaceID: string,
    eventID: string,
    invitationID: string,
  ): Observable<IRsvpLink>;
  issueOpenLink(spaceID: string, eventID: string): Observable<IRsvpLink>;
}

export const LINK_SERVICE = new InjectionToken<ILinkService>('LinkService');

/** Eventus bring-along (slots) API client. */
export interface IBringAlongService {
  defineSlot(
    spaceID: string,
    eventID: string,
    request: IDefineSlotRequest,
  ): Observable<IBringAlongSlot>;
  listSlots(spaceID: string, eventID: string): Observable<IBringAlongSlot[]>;
  claimSlot(
    spaceID: string,
    eventID: string,
    slotID: string,
    request: IClaimSlotRequest,
  ): Observable<IBringAlongSlot>;
  releaseSlot(
    spaceID: string,
    eventID: string,
    slotID: string,
    request: IReleaseSlotRequest,
  ): Observable<IBringAlongSlot>;
}

export const BRING_ALONG_SERVICE = new InjectionToken<IBringAlongService>(
  'BringAlongService',
);
