import "@typespec/http";

using Http;

/**
 * Models and scalars shared across Eventius API modules.
 *
 * `EventID` is deliberately an Eventius name at the delivery boundary. Its
 * canonical storage identity is the ID of a Calendarius Happening with
 * `kind: "event"`; Eventius does not allocate or persist a second event
 * aggregate. Invitations and RSVP responses have their own IDs and MUST NOT
 * reuse an EventID.
 */
namespace Eventius;

/** A `spaceus` space identifier. */
scalar SpaceID extends string;

/** A Sneat user identifier. */
scalar UserID extends string;

/**
 * The ID of a Calendarius Happening whose `kind` is `event`, exposed through
 * the Eventius facade as an Event ID.
 */
scalar EventID extends string;

/** Canonical Invitus invitation identity; distinct from `EventID`. */
scalar InvitationID extends string;

/** Canonical Invitus InviteResponse identity; distinct from both other IDs. */
scalar InvitationResponseID extends string;

/** Client-supplied idempotency key for one mutation attempt. */
scalar RequestID extends string;

/**
 * Standard error body returned with a non-2xx status.
 * Mirrors the application-facade error vocabulary.
 */
@error
model ApiError {
  /** `unauthorized`, `forbidden`, `bad_request`, `conflict`, `closed`, `not_found`, or `unavailable`. */
  code: string;

  /** Human-readable, safe-to-display explanation. */
  message: string;
}
