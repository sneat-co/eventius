import "@typespec/http";

using Http;

/**
 * Canonical Eventius invitation API.
 *
 * Invitations are generic Invitus `Invite` records targeted at an Eventius
 * event Happening. Eventius orchestrates authorization and event context; it
 * does not persist an Eventius-local invitation record. An invitation ID is
 * distinct from the Event/Happening ID and from an RSVP response ID.
 */
@route("/v1/api4eventius")
namespace Eventius.Api4EventiusV1;

/** `personal` targets one known user; `open` is shareable. */
enum InvitationKind {
  personal,
  open,
}

/** Lifecycle projected from canonical Invitus state. */
enum InvitationStatus {
  active,
  revoked,
  expired,
}

/** An Eventius view of one canonical Invitus invitation. */
model Invitation {
  id: InvitationID;
  spaceID: SpaceID;
  eventID: EventID;
  kind: InvitationKind;
  status: InvitationStatus;
  createdBy: UserID;

  /** Present only for a personal invitation. */
  inviteeUserID?: UserID;
  createdAt: utcDateTime;
  expiresAt?: utcDateTime;
  goingCount?: int32;
  maybeCount?: int32;
  declinedCount?: int32;
}

/** Creates a personal invite when `inviteeUserID` is set, otherwise an open invite. */
model CreateInviteRequest {
  requestID: RequestID;
  inviteeUserID?: UserID;
}

/** The authenticated invitee's event and current answer, if one exists. */
model InvitationContext {
  invite: Invitation;
  event: Event;
  response?: InviteResponse;
}

@tag("invitations")
@useAuth(BearerAuth)
interface Invitations {
  /** Any member of the event's space may create an event invitation in this MVP. */
  @post
  @route("/spaces/{spaceID}/events/{eventID}/invitations")
  createInvitation(
    @path spaceID: SpaceID,
    @path eventID: EventID,
    @body body: CreateInviteRequest,
  ): {
    @statusCode statusCode: 201;
    @body invitation: Invitation;
  } | ApiError;

  /** Resolves invitation context for the signed-in invitee without joining them to the space. */
  @get
  @route("/invitations/{invitationID}")
  getInvitation(@path invitationID: InvitationID): InvitationContext | ApiError;
}
