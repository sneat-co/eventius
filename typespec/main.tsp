import "@typespec/http";
import "./common.tsp";
import "./api4eventius.tsp";
import "./api4eventius-invitations.tsp";
import "./api4eventius-bringalong.tsp";
import "./api4eventius-links.tsp";
import "./api4eventius-rsvp.tsp";
import "./api4eventius-hostview.tsp";
import "./api4eventius-bookings.tsp";

using Http;

/**
 * Eventius HTTP/JSON API.
 *
 * Eventius is the Sneat Events vertical. Its canonical event identity is a
 * Calendarius Happening with `kind: event`, exposed as `EventID`; Eventius
 * does not persist a parallel Event aggregate. Canonical invitations and RSVP
 * responses belong to Invitus. Eventius's application facade owns the
 * lifecycle, authorization, event queries and orchestration between them.
 *
 * `api4eventius.tsp`, `api4eventius-invitations.tsp`, and
 * `api4eventius-rsvp.tsp` describe the current facade-aligned vertical API.
 * The remaining imported files document the existing legacy HTTP handlers for
 * compatibility only; they are not the persistence design for new work and
 * must not be extended with Eventius-local event, invitation, link, or RSVP
 * state. No emitters are configured — these `.tsp` files remain the source of
 * truth for hand-written delivery adapters. See
 * `typespec/legacy-compatibility.md` for the retained legacy route catalogue.
 */
@service(#{ title: "Eventius API" })
namespace Eventius;
