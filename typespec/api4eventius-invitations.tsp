import "@typespec/http";

using Http;

/**
 * Eventius invitations API (Task 2).
 *
 * The host adds invitees to an event by referencing things that already exist
 * in Sneat — a `family` (a `spaceus` space of type family) or a `person` (a
 * `contactus` contact). An invitation stores ONLY the referenced identifier;
 * it never copies the invitee's name or contact details.
 *
 * Persisted at
 * `/spaces/{spaceID}/ext/eventius/events/{eventID}/invitations/{invitationID}`.
 *
 * Verifies backstage feature `eventius-mvp`:
 *   - REQ:invite-from-contacts (AC: invite-family-from-contacts)
 *
 * Auth: bearer; adding/listing invitees is host-only (caller == event creator).
 */
@route("/v0/api4eventius")
namespace Eventius.Api4Eventius;

/** Whether an invitation targets a whole family (space) or a single person. */
enum InviteeType {
  /** A `spaceus` space of type `family`, referenced by `familySpaceID`. */
  family,

  /** A `contactus` contact, referenced by `contactID`. */
  person,
}

/**
 * An invitation of a family or person to an event. References the invitee by
 * identifier only — Sneat (`spaceus`/`contactus`) stays the source of truth for
 * the invitee's name and details.
 */
model Invitation {
  /** Invitation id, unique within its event. */
  id: string;

  /** Discriminates which reference field is populated. */
  inviteeType: InviteeType;

  /** Set when `inviteeType == family`: the invited family's space id. */
  familySpaceID?: SpaceID;

  /** Set when `inviteeType == person`: the invited contact's id. */
  contactID?: ContactID;

  /** Audit: when the invitation was added (RFC3339). */
  createdAt: utcDateTime;
}

/**
 * Body to add one invitee. Exactly one of `familySpaceID` / `contactID` MUST be
 * set, matching `inviteeType`. No name or contact detail is sent — only the id.
 */
model AddInviteeRequest {
  inviteeType: InviteeType;
  familySpaceID?: SpaceID;
  contactID?: ContactID;
}

@tag("invitations")
@useAuth(BearerAuth)
interface Invitations {
  /**
   * Add an invitee (family or person) to the event by reference. **Host-only.**
   * Returns the persisted invitation. (AC: invite-family-from-contacts)
   */
  @post
  @route("/spaces/{spaceID}/events/{eventID}/invitations")
  addInvitee(
    @path spaceID: SpaceID,
    @path eventID: EventID,
    @body body: AddInviteeRequest,
  ): {
    @statusCode statusCode: 201;
    @body invitation: Invitation;
  } | ApiError;

  /**
   * List the event's invitations. Caller MUST be a member of `{spaceID}`.
   * (AC: invite-family-from-contacts — recorded against the event)
   */
  @get
  @route("/spaces/{spaceID}/events/{eventID}/invitations")
  listInvitations(
    @path spaceID: SpaceID,
    @path eventID: EventID,
  ): Invitation[] | ApiError;
}
