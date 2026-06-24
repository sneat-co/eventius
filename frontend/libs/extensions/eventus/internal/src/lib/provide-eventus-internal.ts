import { Provider } from '@angular/core';
import {
  BRING_ALONG_SERVICE,
  EVENT_SERVICE,
  EVENTUS_EVENT_SERVICE,
  INVITATION_SERVICE,
  LINK_SERVICE,
  RSVP_SERVICE,
} from '@sneat/extension-eventus-contract';
import {
  BringAlongService,
  EventService,
  EventusEventService,
  InvitationService,
  LinkService,
  RsvpService,
} from './services';

// Registers the concrete eventus services and binds each to its contract token
// so consumers (pages/space-menu) depend only on the I*Service contracts. Wired
// in at app bootstrap; consumers do not import this factory directly.
export function provideEventusInternal(): Provider[] {
  return [
    EventService,
    { provide: EVENT_SERVICE, useExisting: EventService },
    EventusEventService,
    { provide: EVENTUS_EVENT_SERVICE, useExisting: EventusEventService },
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
