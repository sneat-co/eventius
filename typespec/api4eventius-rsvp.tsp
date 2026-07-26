import "@typespec/http";

using Http;

/**
 * Canonical Eventius RSVP API.
 *
 * RSVP is Eventius experience and semantics over canonical Invitus
 * `InviteResponse` state. A response is authenticated and targeted by a
 * distinct invitation ID; responding never joins the user to the event's
 * Space. The three-point vocabulary is `yes`, `maybe`, `no`.
 */
@route("/v1/api4eventius")
namespace Eventius.Api4EventiusV1;

enum RsvpAnswer {
  yes,
  maybe,
  no,
}

/** Eventius view of a canonical Invitus InviteResponse. */
model InviteResponse {
  id: InvitationResponseID;
  inviteID: InvitationID;
  eventID: EventID;
  userID: UserID;
  answer: RsvpAnswer;
  submittedAt: utcDateTime;
  updatedAt: utcDateTime;
}

/** Records or changes the authenticated user's answer. */
model RespondToInvitationRequest {
  /** Required client-generated mutation key. Replays are idempotent. */
  requestID: RequestID;
  answer: RsvpAnswer;
}

@tag("rsvp")
@useAuth(BearerAuth)
interface Rsvps {
  /**
   * Records an answer, or changes the caller's prior answer with a new
   * requestID. The same requestID returns the same canonical response.
   */
  @post
  @route("/invitations/{invitationID}/responses")
  respond(
    @path invitationID: InvitationID,
    @body body: RespondToInvitationRequest,
  ): InviteResponse | ApiError;

  /** Lists canonical responses for an event; only a space member may read it. */
  @get
  @route("/spaces/{spaceID}/events/{eventID}/responses")
  listResponses(
    @path spaceID: SpaceID,
    @path eventID: EventID,
  ): InviteResponse[] | ApiError;
}
