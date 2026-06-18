import "@typespec/http";

using Http;

/**
 * Eventus RSVP API (Task 4).
 *
 * A responder submits an RSVP via a token (anonymous link/QR) or while signed
 * in. Captures status (yes/no/maybe), adults/children headcount, dietary notes
 * and a comment. Status `no` forces headcounts to zero. Submitting an RSVP is
 * pure event-attendance — it NEVER adds the responder to the host's space
 * (attend-not-join is structural here: the eventus backend owns its own RSVP
 * store and never invokes any join-space path).
 *
 * Persisted at `/spaces/{spaceID}/ext/eventus/events/{eventID}/rsvps/{rsvpID}`.
 *
 * Verifies backstage feature `eventus-mvp`:
 *   - REQ:rsvp-response (AC: rsvp-full-fields-captured, no-rsvp-zeroes-headcount)
 *   - REQ:attend-not-join (AC: rsvp-does-not-join-space)
 *
 * Auth: submit is token-gated and works with NO auth (anonymous) or WITH a
 * bearer token (account path — `viaAccount` true; graph enrichment is Task 6).
 * Listing RSVPs for the host requires space membership.
 */
@route("/api4eventus")
namespace Eventus.Api4Eventus;

enum RsvpStatus {
  yes,
  no,
  maybe,
}

/** A submitted RSVP. */
model Rsvp {
  /** RSVP id, unique within its event. */
  id: string;

  /**
   * The invitation this RSVP answers, for a per-invitee link. Empty for an
   * open-link response (self-identification is added in Task 5).
   */
  invitationID?: string;

  status: RsvpStatus;

  /** Adults attending. Forced to 0 when `status == no`. */
  adults: int32;

  /** Children attending. Forced to 0 when `status == no`. */
  children: int32;

  /** Optional dietary/allergy notes. */
  dietary?: string;

  /** Optional free-text comment. */
  comment?: string;

  /** True when submitted by a signed-in Sneat account (drives Task 6 enrichment). */
  viaAccount: boolean;

  /** Audit: submission time (RFC3339). */
  submittedAt: utcDateTime;
}

/** Body to submit an RSVP. Headcounts are ignored/zeroed when `status == no`. */
model SubmitRsvpRequest {
  status: RsvpStatus;
  adults: int32;
  children: int32;
  dietary?: string;
  comment?: string;
}

@tag("rsvp")
interface Rsvps {
  /**
   * Submit an RSVP against a link token. **No auth required** (anonymous); if a
   * bearer token IS supplied, the RSVP is recorded as an account submission
   * (`viaAccount: true`). Submitting NEVER grants the responder any membership
   * or role in the host's space. (AC: rsvp-full-fields-captured,
   * no-rsvp-zeroes-headcount, rsvp-does-not-join-space)
   */
  @post
  @route("/rsvp/{token}")
  submitRsvp(@path token: string, @body body: SubmitRsvpRequest): Rsvp | ApiError;

  /**
   * List the event's RSVPs (host view). Caller MUST be a member of `{spaceID}`.
   * (AC: rsvp-full-fields-captured — visible to the host)
   */
  @get
  @route("/spaces/{spaceID}/events/{eventID}/rsvps")
  @useAuth(BearerAuth)
  listRsvps(@path spaceID: SpaceID, @path eventID: EventID): Rsvp[] | ApiError;
}
