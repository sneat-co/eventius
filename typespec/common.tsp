import "@typespec/http";

using Http;

/**
 * Models and scalars shared across Eventius API modules.
 *
 * These live in the root `Eventius` namespace so any sub-namespace
 * (e.g. `Eventius.Api4Eventius`) can reference them by simple name.
 */
namespace Eventius;

/** A `spaceus` space identifier (e.g. the host space or a `family` space). */
scalar SpaceID extends string;

/** A `contactus` contact identifier within a space. */
scalar ContactID extends string;

/** An Eventius event identifier, unique within its host space. */
scalar EventID extends string;

/**
 * Standard error body returned with a non-2xx status.
 * Mirrors the JSON the backend emits on rejection.
 */
@error
model ApiError {
  /** Machine-readable error code, e.g. `unauthorized`, `not_found`, `bad_request`. */
  code: string;

  /** Human-readable message. */
  message: string;
}
