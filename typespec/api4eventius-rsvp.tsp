import "@typespec/http";

using Http;

/**
 * Eventius RSVP API (Task 4).
 *
 * A responder submits an RSVP via a token (anonymous link/QR) or while signed
 * in. Captures status (yes/no/maybe), adults/children headcount, dietary notes
 * and a comment. Status `no` forces headcounts to zero. Submitting an RSVP is
 * pure event-attendance — it NEVER adds the responder to the host's space
 * (attend-not-join is structural here: the eventius backend owns its own RSVP
 * store and never invokes any join-space path).
 *
 * Persisted at `/spaces/{spaceID}/ext/eventius/events/{eventID}/rsvps/{rsvpID}`.
 *
 * Verifies backstage feature `eventius-mvp`:
 *   - REQ:rsvp-response (AC: rsvp-full-fields-captured, no-rsvp-zeroes-headcount)
 *   - REQ:attend-not-join (AC: rsvp-does-not-join-space)
 *   - REQ:rsvp-attribution (AC: attribution-by-link-type) — Task 5
 *   - REQ:rsvp-update (AC: rsvp-can-be-changed) — Task 5
 *
 * Attribution (Task 5): a per-invitee link auto-attributes the RSVP to its
 * `invitationID`. The open link carries no invitation, so the responder MUST
 * self-identify with a free-text `selfIdentifiedName` (no guest-list selection);
 * that name is recorded on the RSVP. The host view (listRsvps + listInvitations)
 * shows which invitees responded and the open-link responses by name.
 *
 * Auth: submit is token-gated and works with NO auth (anonymous) or WITH a
 * bearer token (account path — `viaAccount` true; graph enrichment is Task 6).
 * Listing RSVPs for the host requires space membership.
 */
@route("/v0/api4eventius")
namespace Eventius.Api4Eventius;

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
   * Attribution for a per-invitee link: the invitation this RSVP answers.
   * Empty for an open-link response (which is attributed by `selfIdentifiedName`).
   */
  invitationID?: string;

  /** Attribution for an open-link response: the responder's self-identified name. */
  selfIdentifiedName?: string;

  /** Optional self-identified family name (open link). */
  selfIdentifiedFamilyName?: string;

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

  /**
   * REQUIRED for an OPEN-link token (the responder self-identifies); ignored for
   * a per-invitee token (attribution comes from the invitation). The form MUST
   * NOT offer a guest-list selection — only this free-text name.
   */
  selfIdentifiedName?: string;

  /** Optional self-identified family name (open link). */
  selfIdentifiedFamilyName?: string;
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
   * Change a previously-submitted RSVP while the event is open (not cancelled).
   * The latest submission replaces the previous one. For a per-invitee token a
   * responder may also just re-`submitRsvp` (keyed by invitation); this explicit
   * update keys an open-link response by its `rsvpID`. Rejected (409) once the
   * event is cancelled. (AC: rsvp-can-be-changed)
   */
  @put
  @route("/rsvp/{token}/{rsvpID}")
  updateRsvp(
    @path token: string,
    @path rsvpID: string,
    @body body: SubmitRsvpRequest,
  ): Rsvp | ApiError;

  /**
   * List the event's RSVPs (host view). Caller MUST be a member of `{spaceID}`.
   * (AC: rsvp-full-fields-captured — visible to the host)
   */
  @get
  @route("/spaces/{spaceID}/events/{eventID}/rsvps")
  @useAuth(BearerAuth)
  listRsvps(@path spaceID: SpaceID, @path eventID: EventID): Rsvp[] | ApiError;
}
