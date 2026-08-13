import { IEvent, IRsvpContext } from '@sneat/extension-eventius-contract';

/**
 * Extension of IEvent with capacity fields returned by the backend when a cap
 * is set (omitempty — absent when uncapped). The published contract package
 * (0.0.1) pre-dates the capacity feature; these local extensions bridge the
 * gap until the next contract release.
 *
 * (AC: cap-visible)
 */
export interface IEventWithCapacity extends IEvent {
  /** Maximum confirmed yes-headcount; absent (or 0) means uncapped. */
  readonly capacity?: number;
  /** Current confirmed yes-headcount; populated when capacity > 0. */
  readonly confirmedHeadcount?: number;
}

/**
 * Extension of IRsvpContext with capacity fields returned by the
 * resolve-token endpoint when the event has a cap.
 *
 * (AC: cap-visible, cap-enforced)
 */
export interface IRsvpContextWithCapacity extends IRsvpContext {
  /** Maximum headcount for the event; absent means uncapped. */
  readonly capacity?: number;
  /** Current confirmed yes-headcount; populated when capacity > 0. */
  readonly confirmedHeadcount?: number;
}
