import { IIdAndBriefAndDbo } from '@sneat/core';
import {
  IHappeningBrief,
  IHappeningDbo,
  ISingleHappeningDbo,
} from '@sneat/extension-calendarius-contract';

// An eventus event IS a Calendarius happening of kind `'event'`. There is no
// separate overlay document: the happening carries the `kind` marker (so events
// can be queried with `kind == 'event'`) and any eventus-only extras live under
// `happening.ext.eventus`. Display fields (title, start, location, status) are
// the happening's own fields.

/** Eventus-only extras embedded under `happening.ext.eventus`. */
export interface IEventusEventBrief {
  /** listus list id holding the bring-along / give-away items, when attached. */
  readonly bringAlongListID?: string;
}

type Happening = IIdAndBriefAndDbo<IHappeningBrief, IHappeningDbo>;

/** The Calendarius HappeningKind value that marks a happening as an eventus event. */
export const EVENT_HAPPENING_KIND = 'event';

/** A row for the eventus events list: a happening that is an eventus event. */
export interface IEventusEventListItem {
  /** happeningID. */
  readonly id: string;
  readonly title: string;
  /** Display start: ISO from the single happening, or `date[ time]` from its slot. */
  readonly start?: string;
  readonly happening: Happening;
}

/**
 * Pure projection: the events list is the set of happenings whose kind is
 * `'event'`, projected to list rows. Kept pure so it is unit-testable without
 * Firestore. The service already narrows the query to `kind == 'event'`; this
 * filters again defensively so the projection is correct for any input.
 */
export function selectEventListItems(
  happenings: readonly Happening[],
): IEventusEventListItem[] {
  return happenings
    .filter((h) => (h.dbo?.kind ?? h.brief?.kind) === EVENT_HAPPENING_KIND)
    .map((h) => ({
      id: h.id,
      title: h.dbo?.title ?? h.brief?.title ?? '',
      start: eventStart(h.dbo),
      happening: h,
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
