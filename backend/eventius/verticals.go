package eventius

// IdentityMode is the responder identity contract a vertical declares over the
// engine's hybrid identity (eventius-mvp REQ:rsvp-hybrid-identity). It is the
// rsvp-express umbrella's vertical-identity-mode set.
type IdentityMode string

const (
	// IdentityAnonymous — no account; link/QR token possession suffices. This is
	// the friction-removal + viral loop (personal-events).
	IdentityAnonymous IdentityMode = "anonymous"
	// IdentityAccountRequired — a Sneat account is required (feeds an official
	// record or a limited resource).
	IdentityAccountRequired IdentityMode = "account-required"
	// IdentityMixed — anonymous attendees plus signed-in organizers/role-holders
	// in one occasion.
	IdentityMixed IdentityMode = "mixed"
)

// Vertical describes one RSVP.express vertical: its id (stored on the occasion
// as Event.Vertical), its identity mode, and its documented known labels. New
// verticals slot in by adding a row to verticals below — nothing else in the
// engine needs to change.
type Vertical struct {
	// ID is the stored vertical id (e.g. "personal-events").
	ID string
	// IdentityMode is the responder identity contract for this vertical.
	IdentityMode IdentityMode
	// KnownLabels is the documented set of occasion labels for this vertical.
	// Label is an OPEN string, so this is a hint set for UI/validation, not an
	// exhaustive constraint.
	KnownLabels []string
}

// verticals is the engine's vertical registry: the single place declaring each
// vertical's identity mode. For this MVP only personal-events (the launch
// vertical) is implemented; the rsvp-express umbrella's other verticals
// (sport-events, club-community-events, classes-workshops, practice-training)
// slot in here as they are built.
var verticals = map[string]Vertical{
	VerticalPersonalEvents: {
		ID:           VerticalPersonalEvents,
		IdentityMode: IdentityAnonymous,
		KnownLabels: []string{
			LabelBirthday, LabelAnniversary, LabelDinner,
			LabelParty, LabelShower, LabelReunion,
		},
	},
}

// LookupVertical returns the registered vertical for id and whether it is known.
func LookupVertical(id string) (Vertical, bool) {
	v, ok := verticals[id]
	return v, ok
}

// IsKnownVertical reports whether id is a vertical the engine knows.
func IsKnownVertical(id string) bool {
	_, ok := verticals[id]
	return ok
}

// IdentityModeOf returns the identity mode a vertical declares, or false when
// the vertical is unknown.
func IdentityModeOf(id string) (IdentityMode, bool) {
	v, ok := verticals[id]
	if !ok {
		return "", false
	}
	return v.IdentityMode, true
}

// PersonalEventsNote maps the personal-events vertical's single free-text
// "note" onto the engine's RSVP fields (Dietary, Comment). The personal-events
// response shape intentionally COLLAPSES the engine's separate dietary/comment
// fields into one note ("allergy detail matters less for a party" —
// rsvp-express/personal-events REQ:personal-anonymous-response). We keep the
// engine's two fields intact (other verticals use both) and honestly map the
// vertical's single note onto Comment, leaving Dietary empty. A front door that
// speaks the personal-events response shape calls this to build the engine
// SubmitRsvpRequest fields; the round-trip is lossless for this vertical because
// it only ever has the one note.
func PersonalEventsNote(note string) (dietary, comment string) {
	return "", note
}
