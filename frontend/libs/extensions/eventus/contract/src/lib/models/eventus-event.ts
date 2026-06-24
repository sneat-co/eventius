import { IIdAndBriefAndDbo } from '@sneat/core';
import { IWithCreated, IWithSpaceIDs } from '@sneat/dto';
import {
  IHappeningBrief,
  IHappeningDbo,
  ISingleHappeningDbo,
} from '@sneat/extension-calendarius-contract';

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

type EventOverlay = IIdAndBriefAndDbo<IEventusEventBrief, IEventusEventDbo>;
type Happening = IIdAndBriefAndDbo<IHappeningBrief, IHappeningDbo>;

/** A row for the eventus events list: a happening that is an eventus event. */
export interface IEventusEventListItem {
  /** happeningID (overlay and happening share this id). */
  readonly id: string;
  readonly title: string;
  /** Display start: ISO from the single happening, or `date[ time]` from its slot. */
  readonly start?: string;
  readonly happening: Happening;
  readonly overlay?: EventOverlay;
}

/**
 * Pure join: the events list is the set of happenings that have an eventus
 * overlay (interim "is-event" marker), projected to list rows. Kept pure so the
 * join — the bug-prone part — is unit-testable without Firestore.
 */
export function selectEventListItems(
  overlays: readonly EventOverlay[],
  happenings: readonly Happening[],
): IEventusEventListItem[] {
  const overlayById = new Map(overlays.map((o) => [o.id, o]));
  return happenings
    .filter((h) => overlayById.has(h.id))
    .map((h) => ({
      id: h.id,
      title: h.dbo?.title ?? h.brief?.title ?? '',
      start: eventStart(h.dbo),
      happening: h,
      overlay: overlayById.get(h.id),
    }));
}

function eventStart(dbo?: IHappeningDbo | null): string | undefined {
  if (!dbo) {
    return undefined;
  }
  const dtStarts = (dbo as ISingleHappeningDbo).dtStarts;
  if (dtStarts) {
    return new Date(dtStarts).toISOString();
  }
  const slot = Object.values(dbo.slots ?? {})[0];
  if (slot?.start?.date) {
    return slot.start.time
      ? `${slot.start.date} ${slot.start.time}`
      : slot.start.date;
  }
  return undefined;
}
