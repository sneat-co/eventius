import "@typespec/http";

using Http;

/**
 * Legacy compatibility API: Eventius asset bookings.
 *
 * This independent booking surface is retained for existing callers. It is not
 * part of the canonical Events vertical and must not influence Event identity,
 * invitations, or RSVP persistence.
 *
 * Wire contract for the booking aggregate: create, confirm, cancel a booking
 * from an availability occurrence, and query available times for an asset.
 *
 * Architecture decision (2026-07-16): reservation locks live at
 * /spaces/{spaceID}/ext/eventius/reservationLocks/{assetID}:{occurrenceStart}
 * because eventius owns the booking flow. Assetus owns the asset marker only.
 * Calendarius owns recurrence/occurrence expansion (injected via AvailabilityExpander port).
 *
 * One-way refs: booking carries asset+schedule+customer refs; the asset record
 * and availability happening are never written back (REQ:one-way-booking-refs).
 * Bookings are discovered by the asset-ref array-contains query on HappeningDbo.
 *
 * Verifies backstage feature eventius/asset-bookings.
 */
@route("/v0/api4eventius")
namespace Eventius.Api4Bookings;

/** Lifecycle status of a booking. */
enum BookingStatus {
  /** Created, awaiting confirmation by the host. */
  held,
  /** Confirmed by the host. */
  confirmed,
  /** Cancelled; reservation lock atomically released. */
  cancelled,
}

/** An asset booking — a single non-repeating happening of kind "booking". */
model Booking {
  id: string;
  spaceID: string;
  status: BookingStatus;
  /** One-way ref to the booked asset (never written back onto the asset record). */
  assetRef: string;
  /** One-way ref to the availability happening (schedule). */
  scheduleRef: string;
  /** One-way ref to the customer contact. */
  customerRef: string;
  assetID: string;
  scheduleHappeningID: string;
  occurrenceStart: utcDateTime;
  /** Optional Paymentus PaymentTerms ref/embed. */
  paymentTermsRef?: string;
  createdAt: utcDateTime;
  updatedAt: utcDateTime;
}

/** POST body to create a booking. */
model CreateBookingRequest {
  assetID: string;
  scheduleHappeningID: string;
  occurrenceStart: utcDateTime;
  /** Existing contact ID. Exactly one of customerContactID or walkInName must be set. */
  customerContactID?: string;
  /** Walk-in customer name (creates a new contact in the business space). */
  walkInName?: string;
  walkInEmail?: string;
  /** Optional Paymentus PaymentTerms ref. */
  paymentTermsRef?: string;
  /** Asset capacity; defaults to 1. */
  capacity?: int32;
}

/** An expanded availability occurrence with residual capacity. */
model AvailabilityOccurrence {
  happeningID: string;
  occurrenceStart: utcDateTime;
  occurrenceEnd: utcDateTime;
  /** Remaining capacity (capacity minus current lock count). */
  availableCapacity: int32;
}

@tag("bookings")
@useAuth(BearerAuth)
interface Bookings {
  /** Create a booking from an availability occurrence. Returns booking with status=held. */
  @post
  @route("/spaces/{spaceID}/bookings")
  createBooking(@path spaceID: string, @body body: CreateBookingRequest): {
    @statusCode statusCode: 201;
    @body booking: Booking;
  } | ApiError;

  /** Confirm a held booking (host-only). */
  @post
  @route("/spaces/{spaceID}/bookings/{bookingID}/confirm")
  confirmBooking(@path spaceID: string, @path bookingID: string): Booking | ApiError;

  /** Cancel a held or confirmed booking. Atomically releases the reservation lock. */
  @post
  @route("/spaces/{spaceID}/bookings/{bookingID}/cancel")
  cancelBooking(@path spaceID: string, @path bookingID: string): Booking | ApiError;
}

@tag("availability")
@useAuth(BearerAuth)
interface Availability {
  /** Query available booking times for an asset. */
  @get
  @route("/spaces/{spaceID}/assets/{assetID}/availability")
  queryAvailability(
    @path spaceID: string,
    @path assetID: string,
    @query from?: utcDateTime,
    @query to?: utcDateTime,
  ): AvailabilityOccurrence[] | ApiError;
}
