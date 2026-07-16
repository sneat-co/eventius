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
 * Eventius is a family-first event-planning extension in the Sneat ecosystem.
 * It is a Sneat **space module** persisted on Firestore via dalgo under
 * `/spaces/{spaceID}/ext/eventius/...`, and it extends the existing `invitus`
 * invitation module (see backstage `spec/research/core-modules-interface.md`).
 *
 * These TypeSpec files are the **frozen wire contract** between the Go backend
 * (`eventius/backend`) and the Angular/Ionic frontend (`eventius/frontend`).
 * No emitters are configured — the `.tsp` is the source of truth for the wire
 * shape; both sides hand-implement matching types (same convention as the
 * sneat-go `typespec/` directory).
 */
@service(#{ title: "Eventius API" })
namespace Eventius;
