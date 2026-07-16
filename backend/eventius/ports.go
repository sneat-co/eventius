package eventius

import (
	"context"
	"time"
)

// HappeningSpec is the minimal timing/place eventius needs to create the single
// Calendarius happening that backs an event. It is an eventius-own type so
// eventius/backend stays free of any calendarius dependency; the host adapter
// translates it into a calendarius create request.
type HappeningSpec struct {
	Title    string
	Start    time.Time
	Location string
	// DurationMinutes is the event's length in minutes. When zero, the host's
	// calendarius facade applies its default (60m). Eventius does not require a
	// host to know an end time — only a start.
	DurationMinutes int
	// Vertical is the RSVP.express vertical (e.g. "personal-events") the created
	// occasion belongs to; the host adapter persists it as an eventius extra on
	// the happening so the occasion carries its source/vertical (occasion-family
	// §4b). Empty for a plain engine event.
	Vertical string
	// Label is the occasion's free-text celebration label (e.g. "birthday"). Like
	// Vertical it is persisted as an eventius extra on the happening.
	Label string
}

// HappeningCreator creates the single Calendarius happening that backs an
// eventius event and returns its id. The real adapter (in the host backend)
// calls facade4calendarius.CreateHappening; tests inject a fake.
type HappeningCreator interface {
	CreateHappening(ctx context.Context, userID, spaceID string, spec HappeningSpec) (happeningID string, err error)
}

// Membership reports whether a user is a member of a space. The real adapter
// is backed by spaceus.GetSpace; tests inject a fake.
type Membership interface {
	IsMember(ctx context.Context, userID, spaceID string) (bool, error)
}

// UserIdentity extracts the authenticated caller's userID from a request's
// bearer token. Real extraction is a stub for this slice; tests inject the
// userID directly.
type UserIdentity interface {
	// UserID returns the caller's id and true when authenticated, or "" and
	// false when the request carries no valid identity.
	UserID(ctx context.Context, bearerToken string) (string, bool)
}

// Relationship-graph attendance role constants. A real GraphEnricher adapter
// passes these to linkage.UpdateRelatedAndIDsOfSpaceItem: the responder item
// gets RoleAttendee toward the host, and (because GetOppositeRole maps the
// pair) the host item gets the registered opposite RoleHost toward the
// responder — mirroring dbo4linkage's parent/child reciprocal-role pattern.
// These are an event-ATTENDANCE edge in the relationship graph; they are NOT
// space membership (attend-not-join).
const (
	// RoleAttendee is the responder's role on the host↔responder edge.
	RoleAttendee = "event-attendee"
	// RoleHost is the registered opposite of RoleAttendee (the host's role).
	RoleHost = "event-host"
)

// RecordAttendanceRequest carries the RSVP details eventius hands to the host
// when a responder RSVPs while signed in to a Sneat account. It lets the host
// both enrich its relationship graph AND alert the host of the new RSVP with the
// guest's answer (and name, when cheaply known).
type RecordAttendanceRequest struct {
	// HostSpaceID is the host space the event lives in.
	HostSpaceID string
	// EventID is the event (happening) the RSVP is for.
	EventID string
	// ResponderUserID is the signed-in responder's Sneat userID.
	ResponderUserID string
	// Answer is the responder's RSVP status (yes/no/maybe).
	Answer RsvpStatus
	// GuestDisplayName is the responder's display name when eventius/backend
	// cheaply knows it — i.e. the open-link responder's self-identified name. It
	// is EMPTY for an invitee-link RSVP, where the invitee's name lives in the
	// host's spaceus/contactus (an Invitation records IDs only) and must be
	// resolved host-side. Consumers must degrade gracefully when it is empty.
	GuestDisplayName string
}

// GraphEnricher adds a host↔responder event-attendance edge to the relationship
// graph when a responder RSVPs while signed in to a Sneat account. The edge is
// a graph relationship only — it never grants space membership (attend-not-join).
type GraphEnricher interface {
	// RecordAttendance adds a host↔responder event-attendance edge (RoleAttendee
	// with its registered opposite RoleHost). Called only on the account RSVP
	// path; the anonymous path never calls it. The request also carries the RSVP
	// answer + guest display name so the host can alert on the new RSVP.
	RecordAttendance(ctx context.Context, req RecordAttendanceRequest) error
}
