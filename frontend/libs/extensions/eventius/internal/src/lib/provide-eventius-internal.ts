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

// Registers the concrete eventius services and binds each to its contract token
// so consumers (pages/space-menu) depend only on the I*Service contracts. Wired
// in at app bootstrap; consumers do not import this factory directly.
export function provideEventiusInternal(): Provider[] {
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
