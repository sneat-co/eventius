import "@typespec/http";
import "./common.tsp";
import "./api4eventus.tsp";
import "./api4eventus-invitations.tsp";
import "./api4eventus-bringalong.tsp";
import "./api4eventus-links.tsp";
import "./api4eventus-rsvp.tsp";

using Http;

/**
 * Eventus HTTP/JSON API.
 *
 * Eventus is a family-first event-planning extension in the Sneat ecosystem.
 * It is a Sneat **space module** persisted on Firestore via dalgo under
 * `/spaces/{spaceID}/ext/eventus/...`, and it extends the existing `invitus`
 * invitation module (see backstage `spec/research/core-modules-interface.md`).
 *
 * These TypeSpec files are the **frozen wire contract** between the Go backend
 * (`eventus/backend`) and the Angular/Ionic frontend (`eventus/frontend`).
 * No emitters are configured — the `.tsp` is the source of truth for the wire
 * shape; both sides hand-implement matching types (same convention as the
 * sneat-go `typespec/` directory).
 */
@service(#{ title: "Eventus API" })
namespace Eventus;
