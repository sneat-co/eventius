import "@typespec/http";

using Http;

/**
 * Legacy compatibility API: Eventius bring-along (Task 7).
 *
 * This file describes an existing handler surface. It is retained for callers
 * still on that wire contract and is not part of the canonical Events vertical
 * persistence model.
 *
 * The host defines item slots on an event (e.g. "Drinks", "Cake"); responders
 * claim an open slot and may release it. A claimed slot shows its claimant and
 * is no longer offered as open, preventing duplicate contributions.
 *
 * Persisted at
 * `/spaces/{spaceID}/ext/eventius/events/{eventID}/slots/{slotID}`.
 *
 * Verifies backstage feature `eventius-mvp`:
 *   - REQ:bring-along-slots (AC: host-defines-slots)
 *   - REQ:claim-slot        (AC: claim-prevents-duplicates)
 *
 * Auth: bearer. Defining slots is host-only; claiming/releasing requires space
 * membership in this MVP slice (anonymous link-gated claiming integrates with
 * the Task 3 link infrastructure later).
 */
@route("/v0/api4eventius")
namespace Eventius.Api4Eventius;

/**
 * Who claimed a slot. Stored as an opaque reference plus a display label so the
 * slot can render "Drinks — Smith Family" without resolving the reference.
 */
model SlotClaimant {
  /** Opaque claimant reference (e.g. a family space id, contact id, or guest token). */
  ref: string;

  /** Display label shown next to the slot, e.g. "Smith Family". */
  label: string;
}

/** A bring-along item slot on an event. `claimedBy` absent => the slot is open. */
model BringAlongSlot {
  /** Slot id, unique within its event. */
  id: string;

  /** What's needed, e.g. "Drinks". */
  label: string;

  /** Optional free-text quantity/notes, e.g. "2 bottles". */
  note?: string;

  /** Present when claimed; absent means the slot is open. */
  claimedBy?: SlotClaimant;

  /** Audit: when the slot was defined (RFC3339). */
  createdAt: utcDateTime;
}

/** Body to define a slot. Host-only. */
model DefineSlotRequest {
  label: string;
  note?: string;
}

/** Body to claim a slot. */
model ClaimSlotRequest {
  /** Opaque claimant reference. */
  ref: string;

  /** Display label for the claimant. */
  label: string;
}

/** Body to release a slot — only the claiming `ref` may release. */
model ReleaseSlotRequest {
  ref: string;
}

@tag("bring-along")
@useAuth(BearerAuth)
interface BringAlong {
  /**
   * Define a bring-along slot on the event. **Host-only.** Returns the slot,
   * open (no claimant). (AC: host-defines-slots)
   */
  @post
  @route("/spaces/{spaceID}/events/{eventID}/slots")
  defineSlot(
    @path spaceID: SpaceID,
    @path eventID: EventID,
    @body body: DefineSlotRequest,
  ): {
    @statusCode statusCode: 201;
    @body slot: BringAlongSlot;
  } | ApiError;

  /** List the event's slots (open and claimed). Space member. */
  @get
  @route("/spaces/{spaceID}/events/{eventID}/slots")
  listSlots(@path spaceID: SpaceID, @path eventID: EventID): BringAlongSlot[] | ApiError;

  /**
   * Claim an open slot. If the slot is already claimed, the claim is rejected
   * (409) so contributions are not duplicated. Returns the now-claimed slot.
   * (AC: claim-prevents-duplicates)
   */
  @post
  @route("/spaces/{spaceID}/events/{eventID}/slots/{slotID}/claim")
  claimSlot(
    @path spaceID: SpaceID,
    @path eventID: EventID,
    @path slotID: string,
    @body body: ClaimSlotRequest,
  ): BringAlongSlot | ApiError;

  /**
   * Release a previously-claimed slot, returning it to open. Only the claiming
   * `ref` may release. (AC: claim-prevents-duplicates)
   */
  @post
  @route("/spaces/{spaceID}/events/{eventID}/slots/{slotID}/release")
  releaseSlot(
    @path spaceID: SpaceID,
    @path eventID: EventID,
    @path slotID: string,
    @body body: ReleaseSlotRequest,
  ): BringAlongSlot | ApiError;
}
