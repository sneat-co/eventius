import { IWithCreated, IWithSpaceIDs } from '@sneat/dto';

// Eventus hosting overlay on a Calendarius happening.
//
// The overlay document id EQUALS the happeningID, so the overlay both (a) marks
// a happening as an eventus-hosted event — the interim "is this an event?"
// marker until the shared `'event'` HappeningKind lands (deferred with the
// sneat-libs batch) — and (b) carries eventus-only extras. Display fields
// (title, start, location, status) live on the happening, NOT here, so there is
// no duplication of the calendar entity.
//
// Stored at `spaces/{spaceID}/ext/eventus/events/{happeningID}`.

export interface IEventusEventBrief {
  /** listus list id holding the bring-along / give-away items, when attached. */
  readonly bringAlongListID?: string;
}

export type IEventusEventDbo = IEventusEventBrief & IWithSpaceIDs & IWithCreated;
