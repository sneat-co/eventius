import "@typespec/http";
import "./api4eventius.tsp";

using Http;

/**
 * Legacy compatibility API: Eventius host overview + attention (post-MVP addition, owner directive
 * 2026-07-16 — EventiusBot Stage 1 engine surface).
 *
 * This is retained for existing clients. New Events work uses canonical
 * Calendarius Happenings and Invitus responses via the Eventius facade rather
 * than Eventius-local RSVP state.
 *
 * These endpoints feed the EventiusBot's host-facing views:
 *   - a high-level overview of current/upcoming events with response status
 *     (server-computed `RsvpRollup` per event), and
 *   - the notifications/attention list (e.g. "birthday party requires 10 people
 *     minimum, refusals dropped us below minimum").
 *
 * Attention semantics (engine-side, see `eventius/attention.go`):
 *   - `below-minimum` is created when confirmed attendance (sum of
 *     adults+children over `status: yes` RSVPs) crosses from >= min to < min
 *     AFTER the minimum had been reached — refusals/downgrades trigger it.
 *     Recovery back to >= min auto-resolves the open item; a later re-crossing
 *     creates a NEW item (idempotent per crossing).
 *   - `minimum-not-met-approaching` is time-based: the engine exposes the pure
 *     helper `StartingNearAt(event, horizon)`; the HOST owns the scheduler
 *     (mirrors GameBoard's `StartingSoonAt` pattern). It is defined here so
 *     downstream systems share one vocabulary.
 *
 * Emission: attention items are additionally emitted through the additive
 * `AttentionEmitter` port (best-effort — a failed emit never fails the RSVP).
 *
 * Auth: both operations require `Authorization: Bearer <token>` and the caller
 * MUST be a member of `{spaceID}`.
 */
@route("/v0/api4eventius")
namespace Eventius.Api4Eventius;

/**
 * Server-computed attendance summary for one event. Confirmed attendance is
 * sum(adults+children) over `status: yes` RSVPs only.
 */
model RsvpRollup {
  /** Count of `yes` RSVPs. */
  yes: int32;

  /** Count of `no` RSVPs. */
  no: int32;

  /** Count of `maybe` RSVPs. */
  maybe: int32;

  /** Confirmed adults (summed over `yes` RSVPs). */
  adults: int32;

  /** Confirmed children (summed over `yes` RSVPs). */
  children: int32;

  /** The event's attendance minimum (`0` = no minimum). */
  minParticipants: int32;

  /**
   * True when `minParticipants == 0` or confirmed attendance
   * (adults + children) >= `minParticipants`.
   */
  minimumMet: boolean;

  /** Count of open (unresolved) attention items for the event. */
  openAttention: int32;
}

/**
 * The frozen v0 Eventius-MVP event wire shape. This is intentionally separate
 * from the v1 canonical Happening projection, whose scheduling fields are
 * independently optional.
 */
model LegacyEvent {
  id: EventID;
  spaceID: SpaceID;
  title: string;
  start: utcDateTime;
  location: string;
  description?: string;
  status: string;
  createdAt: utcDateTime;
  updatedAt: utcDateTime;
  vertical?: string;
  label?: string;
  minParticipants?: int32;
}

/** An event plus its computed rollup — one row of the host overview. */
model EventWithRollup {
  ...LegacyEvent;

  /** Server-computed attendance summary. */
  rollup: RsvpRollup;
}

/** Why an attention item was created. */
enum AttentionKind {
  /**
   * Confirmed attendance crossed from >= minimum to below it after the minimum
   * had been reached (refusals/downgrades). Auto-resolved on recovery.
   */
  `below-minimum`,

  /**
   * The minimum was never reached and the event start is near. Time-based —
   * triggered by the host scheduler via the engine's `StartingNearAt` helper.
   */
  `minimum-not-met-approaching`,
}

/**
 * A host-attention item, persisted under the event with a space-level listing
 * path for the bot's attention list. Idempotent per crossing: recovery above
 * the minimum auto-resolves the open `below-minimum` item; a re-crossing after
 * recovery creates a new item.
 */
model AttentionItem {
  /** Attention item id. */
  id: string;

  /** Host space the event lives in. */
  spaceID: SpaceID;

  /** The event this item concerns. */
  eventID: EventID;

  kind: AttentionKind;

  /** Human-readable detail, e.g. `8 confirmed, below 10 minimum`. */
  detail?: string;

  /** When the item was created (RFC3339). */
  at: utcDateTime;

  /** When the item was auto-resolved; absent while the item is open. */
  resolvedAt?: utcDateTime;
}

@tag("hostview")
@useAuth(BearerAuth)
interface HostView {
  /**
   * Host overview: upcoming/current events (status `active`, start within
   * `horizon` of now) each with a server-computed `RsvpRollup`. Ordered by
   * start ascending. Caller MUST be a member of `{spaceID}`.
   *
   * `horizon` is an optional Go-style duration (e.g. `168h`); default 720h
   * (30 days). An unparseable value falls back to the default.
   */
  @get
  @route("/spaces/{spaceID}/overview")
  listUpcomingEvents(
    @path spaceID: SpaceID,
    @query horizon?: string,
  ): EventWithRollup[] | ApiError;

  /**
   * The space's open (unresolved) attention items — the bot's notifications/
   * attention list. Caller MUST be a member of `{spaceID}`.
   */
  @get
  @route("/spaces/{spaceID}/attention")
  listOpenAttention(@path spaceID: SpaceID): AttentionItem[] | ApiError;
}
