import "@typespec/http";

using Http;

/**
 * Canonical Eventius Events API.
 *
 * Eventius owns lifecycle, authorization and event-oriented queries. A
 * returned `Event` is a projection of the canonical Calendarius Happening
 * whose `kind` is `event`: `Event.id == Happening.id`. There is no second
 * Eventius event document or Eventius-local event ID.
 *
 * A title is the only scheduling detail required at creation. Date, time,
 * location and description are independently optional so a space can start
 * planning before details are known. Schedule state is derived: it is
 * `scheduled` only when both `date` and `time` are present, otherwise it is
 * `planning`. It is never a separately persisted state or a wire field.
 *
 * Every mutation requires a caller-generated `requestID`. Retrying a request
 * with the same key is idempotent and returns the already committed result.
 * The platform-neutral source contract is
 * `ext-eventius/backend/facade4eventius.Service`.
 */
@route("/v1/api4eventius")
namespace Eventius.Api4EventiusV1;

/** Lifecycle status projected from the event Happening. */
enum EventStatus {
  active,
  archived,
  cancelled,
}

/**
 * The Eventius view of a canonical Calendarius `kind: event` Happening.
 * `id` is exactly the Happening ID.
 */
model Event {
  id: EventID;
  spaceID: SpaceID;
  title: string;

  /** ISO `YYYY-MM-DD`; absent while a date is undecided. */
  date?: string;

  /** Local `HH:MM`; absent while a start time is undecided. */
  time?: string;

  /** Optional free-text location, independent of date/time. */
  location?: string;

  /** Optional free-text description, independent of all planning fields. */
  description?: string;

  status: EventStatus;
  createdBy: UserID;
  createdAt: utcDateTime;
}

/** Intent to create a planning or scheduled event. */
model CreateEventRequest {
  /** Required client-generated mutation key. */
  requestID: RequestID;

  /** Required, non-empty display title. */
  title: string;

  /** Optional ISO `YYYY-MM-DD`; may be supplied without `time`. */
  date?: string;

  /** Optional local `HH:MM`; may be supplied without `date`. */
  time?: string;

  location?: string;
  description?: string;
}

/**
 * A partial event update. Absence leaves a field unchanged. For `date`,
 * `time`, `location`, and `description`, an explicitly supplied empty string
 * clears that value; `title` may not be cleared. A mutation requires at least
 * one changed field.
 */
model UpdateEventRequest {
  requestID: RequestID;
  title?: string;
  date?: string;
  time?: string;
  location?: string;
  description?: string;
}

@tag("events")
@useAuth(BearerAuth)
interface Events {
  /** Any member of the space may create an event. */
  @post
  @route("/spaces/{spaceID}/events")
  createEvent(
    @path spaceID: SpaceID,
    @body body: CreateEventRequest,
  ): {
    @statusCode statusCode: 201;
    @body event: Event;
  } | ApiError;

  /** Lists planning and scheduled events visible to the space member. */
  @get
  @route("/spaces/{spaceID}/events")
  listEvents(@path spaceID: SpaceID): Event[] | ApiError;

  @get
  @route("/spaces/{spaceID}/events/{eventID}")
  getEvent(@path spaceID: SpaceID, @path eventID: EventID): Event | ApiError;

  /** Any space member may update the planning details in this MVP. */
  @put
  @route("/spaces/{spaceID}/events/{eventID}")
  updateEvent(
    @path spaceID: SpaceID,
    @path eventID: EventID,
    @body body: UpdateEventRequest,
  ): {
    @statusCode statusCode: 200;
    @body event: Event;
  } | ApiError;
}
