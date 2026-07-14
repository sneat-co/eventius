import { Provider } from '@angular/core';
import {
  BRING_ALONG_SERVICE,
  EVENT_SERVICE,
  EVENTIUS_EVENT_SERVICE,
  INVITATION_SERVICE,
  LINK_SERVICE,
  RSVP_SERVICE,
} from '@sneat/extension-eventius-contract';
import {
  BringAlongService,
  EventService,
  EventiusEventService,
  InvitationService,
  LinkService,
  RsvpService,
} from './services';

// Registers concrete Eventius services against their public contract tokens.
// The application composition root wires this private runtime at bootstrap.
export function provideEventius(): Provider[] {
  return [
    EventService,
    { provide: EVENT_SERVICE, useExisting: EventService },
    EventiusEventService,
    { provide: EVENTIUS_EVENT_SERVICE, useExisting: EventiusEventService },
    RsvpService,
    { provide: RSVP_SERVICE, useExisting: RsvpService },
    InvitationService,
    { provide: INVITATION_SERVICE, useExisting: InvitationService },
    LinkService,
    { provide: LINK_SERVICE, useExisting: LinkService },
    BringAlongService,
    { provide: BRING_ALONG_SERVICE, useExisting: BringAlongService },
  ];
}
