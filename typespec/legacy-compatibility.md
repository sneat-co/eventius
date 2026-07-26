# Legacy Eventius HTTP compatibility

The canonical Events vertical is specified by `api4eventius.tsp`,
`api4eventius-invitations.tsp`, and `api4eventius-rsvp.tsp`. It projects
Calendarius `kind: "event"` Happenings and composes canonical Invitus
invitations and responses through `facade4eventius.Service`.
It is served at `/v1/api4eventius`.

The repository also retains older HTTP handlers and their clients/tests. They
are compatibility-only and are intentionally not extended by the Events
vertical:

- the older `POST/GET/PUT /v0/api4eventius/spaces/{spaceID}/events` contract,
  whose create body requires `title`, RFC3339 `start`, and `location`, plus
  its cancellation route and Eventius-local event storage;
- its `.../invitations` family/person request shape
  (`inviteeType` with `familySpaceID` or `contactID`), its per-invitee/open
  link routes, and `/rsvp/{token}` bodies with headcounts and self-identified
  names — all backed by Eventius-local invitation, link and RSVP stores;
- bring-along, host-attention and booking routes documented in their respective
  `api4eventius-*.tsp` files.

Those handlers remain available only while existing callers are migrated. New
work must call the facade-aligned API and must never add a parallel Eventius
event, invitation, link, or RSVP persistence model.
