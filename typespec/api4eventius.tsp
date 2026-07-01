import "@typespec/http";

using Http;

/**
 * Eventius core API — events.
 *
 * Wire contract for the event aggregate (create / read / update / cancel).
 * Backend handlers live in `eventius/backend`; the event is persisted via the
 * `eventius` space module at `/spaces/{spaceID}/ext/eventius/events/{eventID}`
 * (Firestore via dalgo). Identity/contacts stay in `spaceus`/`contactus` — the
 * event references space/contact identifiers and never copies contact details.
 *
 * Verifies backstage feature `eventius-mvp`:
 *   - REQ:create-event  (AC: host-creates-event)
 *   - REQ:manage-event  (AC: only-host-edits)
 *
 * Auth: all operations require `Authorization: Bearer <token>` and the caller
 * MUST be a member of `{spaceID}` (`spaceus.GetSpace` membership). Create is
 * allowed for any space member (the host); edit/cancel are host-only.
 */
@route("/v0/api4eventius")
namespace Eventius.Api4Eventius;

// ---------------------------------------------------------------------------
// Models
// ---------------------------------------------------------------------------

/** Lifecycle status of an event. */
enum EventStatus {
  /** Open for RSVPs and edits. */
  active,

  /** Cancelled by the host; no longer accepts RSVPs. */
  cancelled,
}

/**
 * An Eventius event. Persisted at
 * `/spaces/{spaceID}/ext/eventius/events/{eventID}`.
 */
model Event {
  /** Event id, unique within its host space. */
  id: EventID;

  /** Host space id this event belongs to (the creating space). */
  spaceID: SpaceID;

  /** Display name, e.g. "Sophie's 10th Birthday". */
  title: string;

  /** Event start date/time (RFC3339 / Go `time.Time`). */
  start: utcDateTime;

  /** Free-text location. */
  location: string;

  /** Optional free-text description. */
  description?: string;

  /** Lifecycle status; `active` on creation. */
  status: EventStatus;

  /** Audit: creation timestamp (RFC3339). */
  createdAt: utcDateTime;

  /** Audit: last-modification timestamp (RFC3339). */
  updatedAt: utcDateTime;
}

/** POST body to create an event. */
model CreateEventRequest {
  /** Display name (required, non-empty). */
  title: string;

  /** Event start date/time (RFC3339). */
  start: utcDateTime;

  /** Free-text location (required, non-empty). */
  location: string;

  /** Optional free-text description. */
  description?: string;
}

/**
 * PUT body to edit an event. All fields optional; only present fields are
 * updated. Editing does not change `spaceID` or `status` (use cancel for
 * status). Host-only.
 */
model UpdateEventRequest {
  title?: string;
  start?: utcDateTime;
  location?: string;
  description?: string;
}

// ---------------------------------------------------------------------------
// Operations
// ---------------------------------------------------------------------------

@tag("events")
@useAuth(BearerAuth)
interface Events {
  /**
   * Create an event within `{spaceID}`. The caller MUST be a member of the
   * space; the created event references the host space. Returns the persisted
   * event with a server-assigned `id`, `status: active`, and audit timestamps.
   * (AC: host-creates-event)
   */
  @post
  @route("/spaces/{spaceID}/events")
  createEvent(@path spaceID: SpaceID, @body body: CreateEventRequest): {
    @statusCode statusCode: 201;
    @body event: Event;
  } | ApiError;

  /**
   * List all events of `{spaceID}` (active and cancelled). Caller MUST be a
   * member of the space. Ordered most-recent-first (by start) by the backend.
   */
  @get
  @route("/spaces/{spaceID}/events")
  listEvents(@path spaceID: SpaceID): Event[] | ApiError;

  /**
   * Fetch a single event by id. Caller MUST be a member of `{spaceID}`.
   * (AC: host-creates-event — retrievable with entered fields)
   */
  @get
  @route("/spaces/{spaceID}/events/{eventID}")
  getEvent(@path spaceID: SpaceID, @path eventID: EventID): Event | ApiError;

  /**
   * Edit an event's name/date-time/location/description. **Host-only**: a
   * non-host member's attempt MUST be rejected and the event left unchanged.
   * Returns the updated event. (AC: only-host-edits)
   */
  @put
  @route("/spaces/{spaceID}/events/{eventID}")
  updateEvent(
    @path spaceID: SpaceID,
    @path eventID: EventID,
    @body body: UpdateEventRequest,
  ): Event | ApiError;

  /**
   * Cancel an event (sets `status: cancelled`). **Host-only**. Returns the
   * updated event. (AC: only-host-edits)
   */
  @post
  @route("/spaces/{spaceID}/events/{eventID}/cancel")
  cancelEvent(@path spaceID: SpaceID, @path eventID: EventID): Event | ApiError;
}
