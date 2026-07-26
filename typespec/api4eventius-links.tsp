import "@typespec/http";

using Http;

/**
 * Legacy compatibility API: Eventius invitation links (Task 3).
 *
 * This documents existing handlers so existing callers/tests remain legible.
 * It is not part of the canonical Events vertical: new delivery paths use the
 * Eventius facade over canonical Invitus invites and responses, and must not
 * create Eventius-local link or RSVP persistence.
 *
 * Issues shareable RSVP links: a unique tokenized link per invitation, and one
 * optional open (shared) event link. A matching QR code is rendered CLIENT-SIDE
 * from the returned `url` (no server-side image generation). The public resolve
 * endpoint returns only what the RSVP form needs and NEVER the guest list.
 *
 * Token storage mirrors the `invitus` link-channel idea (an opaque token that
 * maps to an event, optionally to one invitation). Persisted at
 * `/spaces/{spaceID}/ext/eventius/events/{eventID}/links/{token}`.
 *
 * Verifies backstage feature `eventius-mvp`:
 *   - REQ:per-invitee-links (AC: per-invitee-link-and-qr-issued)
 *   - REQ:open-event-link   (AC: open-link-issued-and-anonymous)
 *
 * Auth: link issuance is host-only (bearer); resolve is PUBLIC (token-gated).
 */
@route("/v0/api4eventius")
namespace Eventius.Api4Eventius;

/** A tokenized link (+ url for QR). `kind` says whether it targets one invitee or is open. */
model RsvpLink {
  /** Opaque link token. */
  token: string;

  /** Full shareable RSVP URL, e.g. `https://eventius.sneat.app/r/{token}`. */
  url: string;

  /** `invitee` = bound to a single invitation; `open` = shared event link. */
  kind: LinkKind;
}

enum LinkKind {
  invitee,
  open,
}

/**
 * Public context returned when a token is resolved — only what the RSVP form
 * needs. NEVER includes the guest list or any other invitee.
 */
model RsvpContext {
  /** Display fields for the event. */
  eventTitle: string;
  eventStart: utcDateTime;
  eventLocation: string;

  /** Whether the event still accepts RSVPs (false once cancelled). */
  open: boolean;

  /** `invitee` → pre-attributed to one invitee; `open` → responder self-identifies. */
  kind: LinkKind;

  /**
   * Set only when `kind == invitee`: the invitation this link is bound to, so
   * the form can attribute the response. No other invitee is ever exposed.
   */
  invitationID?: string;
}

@tag("links")
@useAuth(BearerAuth)
interface Links {
  /**
   * Get-or-create the unique RSVP link for one invitation. **Host-only.** The
   * caller renders the QR from `url`. (AC: per-invitee-link-and-qr-issued)
   */
  @post
  @route("/spaces/{spaceID}/events/{eventID}/invitations/{invitationID}/link")
  issueInviteeLink(
    @path spaceID: SpaceID,
    @path eventID: EventID,
    @path invitationID: string,
  ): RsvpLink | ApiError;

  /**
   * Get-or-create the single open (shared) event link. **Host-only.**
   * (AC: open-link-issued-and-anonymous)
   */
  @post
  @route("/spaces/{spaceID}/events/{eventID}/open-link")
  issueOpenLink(@path spaceID: SpaceID, @path eventID: EventID): RsvpLink | ApiError;
}

@tag("links-public")
interface PublicLinks {
  /**
   * Resolve a token to its RSVP context. **No auth** (token possession is the
   * gate). Returns event display info + link kind (+ invitationID for invitee
   * links). MUST NOT reveal the guest list. (AC: open-link-issued-and-anonymous)
   */
  @get
  @route("/rsvp/{token}")
  resolveToken(@path token: string): RsvpContext | ApiError;
}
