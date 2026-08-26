package eventius_test

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/sneat-co/eventius/backend/eventius"
	"github.com/sneat-co/sneat-ext-contracts/eventius/facade4eventius"
	"github.com/sneat-co/sneat-ext-contracts/eventius/participation"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
)

type verifiedCalendar struct{ valid bool }

func (v verifiedCalendar) VerifyCalendarEvent(_ context.Context, _ facade4eventius.CalendarEventRef) error {
	if !v.valid {
		return errors.New("not a scheduled active kind=event happening")
	}
	return nil
}

func newCompetiosAttendance(t *testing.T, valid bool) (*eventius.CompetiosAttendance, dal.DB) {
	t.Helper()
	db := sneatcoretesting.NewMemoryDB()
	ids := 0
	service := eventius.NewCompetiosAttendance(db, verifiedCalendar{valid: valid}, func() time.Time {
		return time.Date(2026, 8, 14, 12, 0, 0, 0, time.UTC)
	}, func() string {
		ids++
		return "id-" + itoa(ids)
	})
	return service, db
}

func requestEvent() facade4eventius.EnsureAttendanceEventRequest {
	return facade4eventius.EnsureAttendanceEventRequest{RequestID: "outbox-event", CompetiosEventKey: "competios-event", CalendarEvent: facade4eventius.CalendarEventRef{SpaceID: "space", HappeningID: "happening"}}
}

func requestInvitee(eventID facade4eventius.AttendanceEventID) facade4eventius.EnsureAttendanceInviteeInvitationRequest {
	return facade4eventius.EnsureAttendanceInviteeInvitationRequest{
		RequestID: "outbox-invitation", AttendanceEventID: eventID,
		CompetiosEventKey: "competios-event", CompetiosTournamentKey: "tournament",
		CompetiosCompetitionKey: "competition", CompetiosEntryKey: "entry",
		CompetiosRegistrationKey: "registration", CompetiosInviteeKey: "invitee-a",
		CompetiosEntryLifecycleRevision: "revision-1",
		Responder:                       facade4eventius.AttendanceResponderRef{Kind: facade4eventius.AttendanceResponderAccount, AccountID: "player"},
	}
}

func lookupInvitee() facade4eventius.GetAttendanceInviteeStatusRequest {
	return facade4eventius.GetAttendanceInviteeStatusRequest{
		CompetiosEventKey: "competios-event", CompetiosTournamentKey: "tournament",
		CompetiosCompetitionKey: "competition", CompetiosEntryKey: "entry",
		CompetiosRegistrationKey: "registration", CompetiosInviteeKey: "invitee-a",
		CompetiosEntryLifecycleRevision: "revision-1",
	}
}

func revokeCommand(status facade4eventius.AttendanceStatusProjection) facade4eventius.RevokeAttendanceInvitationCommand {
	return facade4eventius.RevokeAttendanceInvitationCommand{
		RequestID: "outbox-revoke", AttendanceEventID: status.AttendanceEventID,
		AttendanceInvitationID: status.AttendanceInvitationID,
		CompetiosEventKey:      "competios-event", CompetiosTournamentKey: "tournament",
		CompetiosCompetitionKey: "competition", CompetiosEntryKey: "entry",
		CompetiosRegistrationKey: "registration", CompetiosInviteeKey: "invitee-a",
		CompetiosEntryLifecycleRevision: "revision-1", Reason: "withdrawn",
	}
}

func cancelCommand(eventID facade4eventius.AttendanceEventID) facade4eventius.CancelAttendanceEventCommand {
	return facade4eventius.CancelAttendanceEventCommand{RequestID: "outbox-cancel", AttendanceEventID: eventID, CompetiosEventKey: "competios-event", Reason: "cancelled"}
}

func ensureAttendance(t *testing.T, service *eventius.CompetiosAttendance) (facade4eventius.AttendanceStatusProjection, facade4eventius.AttendanceStatusProjection) {
	t.Helper()
	ctx := context.Background()
	event, err := service.EnsureAttendanceEvent(ctx, "competios", requestEvent())
	if err != nil {
		t.Fatal(err)
	}
	invitation, err := service.EnsureAttendanceInviteeInvitation(ctx, "competios", requestInvitee(event.AttendanceEventID))
	if err != nil {
		t.Fatal(err)
	}
	return event, invitation
}

func TestCompetiosAttendanceUsesCanonicalStoresAndSurvivesColdRestart(t *testing.T) {
	service, db := newCompetiosAttendance(t, true)
	ctx := context.Background()
	event, invitation := ensureAttendance(t, service)
	if event.AttendanceEventID != "happening" {
		t.Fatalf("attendance must use the supplied canonical happening, got %q", event.AttendanceEventID)
	}
	if invitation.AttendanceInvitationID == "" || invitation.CompetiosInviteeKey != "invitee-a" || invitation.CompetiosEntryLifecycleRevision != "revision-1" {
		t.Fatalf("expected canonical invitee invitation, got %#v", invitation)
	}

	// Reconstruct the service with the same DAL DB. No process-local state is
	// retained, and both ensures resolve to the first correlation.
	restarted := eventius.NewCompetiosAttendance(db, verifiedCalendar{valid: true}, time.Now, func() string { return "would-be-new" })
	again, err := restarted.EnsureAttendanceEvent(ctx, "competios", requestEvent())
	if err != nil || again.AttendanceEventID != event.AttendanceEventID {
		t.Fatalf("event ensure after restart = %#v, %v", again, err)
	}
	againInvitation, err := restarted.EnsureAttendanceInviteeInvitation(ctx, "competios", requestInvitee(event.AttendanceEventID))
	if err != nil || againInvitation.AttendanceInvitationID != invitation.AttendanceInvitationID {
		t.Fatalf("invitation ensure after restart = %#v, %v", againInvitation, err)
	}

	answered, err := restarted.SubmitCompetiosAttendanceResponse(ctx, invitation.AttendanceInvitationID, "player", participation.CoarseYes, time.Time{})
	if err != nil || answered.Response == nil || *answered.Response != participation.CoarseYes {
		t.Fatalf("canonical RSVP = %#v, %v", answered, err)
	}
	changed, err := restarted.SubmitCompetiosAttendanceResponse(ctx, invitation.AttendanceInvitationID, "player", participation.CoarseMaybe, time.Time{})
	if err != nil || changed.Response == nil || *changed.Response != participation.CoarseMaybe {
		t.Fatalf("canonical RSVP change = %#v, %v", changed, err)
	}
	status, err := restarted.GetAttendanceInviteeStatus(ctx, "competios", lookupInvitee())
	if err != nil || status.Response == nil || *status.Response != participation.CoarseMaybe {
		t.Fatalf("invitee status = %#v, %v", status, err)
	}
}

// A second invitee of the same registration is a distinct invitation lifecycle.
// The old (eventID, registration) key silently returned the first one.
func TestCompetiosAttendanceSeparatesInviteesSharingARegistration(t *testing.T) {
	service, _ := newCompetiosAttendance(t, true)
	ctx := context.Background()
	event, first := ensureAttendance(t, service)

	second := requestInvitee(event.AttendanceEventID)
	second.RequestID, second.CompetiosInviteeKey = "outbox-invitation-b", "invitee-b"
	second.Responder = facade4eventius.AttendanceResponderRef{Kind: facade4eventius.AttendanceResponderGuardian, AccountID: "guardian"}
	other, err := service.EnsureAttendanceInviteeInvitation(ctx, "competios", second)
	if err != nil {
		t.Fatal(err)
	}
	if other.AttendanceInvitationID == first.AttendanceInvitationID {
		t.Fatalf("two invitees of one registration collapsed onto %q", other.AttendanceInvitationID)
	}

	// A new Entry lifecycle revision is likewise its own invitation.
	relifed := requestInvitee(event.AttendanceEventID)
	relifed.RequestID, relifed.CompetiosEntryLifecycleRevision = "outbox-invitation-c", "revision-2"
	next, err := service.EnsureAttendanceInviteeInvitation(ctx, "competios", relifed)
	if err != nil {
		t.Fatal(err)
	}
	if next.AttendanceInvitationID == first.AttendanceInvitationID {
		t.Fatalf("a new entry lifecycle revision reused invitation %q", next.AttendanceInvitationID)
	}

	lookup := lookupInvitee()
	lookup.CompetiosInviteeKey = "invitee-b"
	status, err := service.GetAttendanceInviteeStatus(ctx, "competios", lookup)
	if err != nil || status.AttendanceInvitationID != other.AttendanceInvitationID {
		t.Fatalf("exact invitee lookup = %#v, %v", status, err)
	}
}

func TestCompetiosAttendanceRejectsLegacyAndAmbiguousEntryPoints(t *testing.T) {
	service, _ := newCompetiosAttendance(t, true)
	ctx := context.Background()
	event, invitation := ensureAttendance(t, service)

	if _, err := service.EnsureAttendanceInvitation(ctx, "competios", facade4eventius.EnsureAttendanceInvitationRequest{
		RequestID: "outbox-legacy", AttendanceEventID: event.AttendanceEventID, CompetiosRegistrationKey: "registration",
		CompetiosTournamentKey: "tournament", CompetiosCompetitionKey: "competition", CompetiosEntryKey: "entry",
		Responder: facade4eventius.AttendanceResponderRef{Kind: facade4eventius.AttendanceResponderAccount, AccountID: "player"},
	}); !errors.Is(err, facade4eventius.ErrLegacyCompetiosAttendanceEnsureUnsupported) {
		t.Fatalf("legacy ensure error = %v", err)
	}
	if _, err := service.RevokeAttendanceInvitation(ctx, "competios", invitation.AttendanceInvitationID, "withdrawn"); !errors.Is(err, facade4eventius.ErrLegacyCompetiosAttendanceMutationUnsupported) {
		t.Fatalf("legacy revoke error = %v", err)
	}
	if _, err := service.CancelAttendanceEvent(ctx, "competios", event.AttendanceEventID, "cancelled"); !errors.Is(err, facade4eventius.ErrLegacyCompetiosAttendanceMutationUnsupported) {
		t.Fatalf("legacy cancel error = %v", err)
	}
	if _, err := service.GetAttendanceStatus(ctx, "competios", "competios-event", "registration"); !errors.Is(err, facade4eventius.ErrAmbiguousCompetiosAttendanceLookup) {
		t.Fatalf("registration-only lookup error = %v", err)
	}
	// The event-only legacy lookup stays answerable: it names one bridge.
	status, err := service.GetAttendanceStatus(ctx, "competios", "competios-event", "")
	if err != nil || status.AttendanceEventID != event.AttendanceEventID || status.AttendanceInvitationID != "" {
		t.Fatalf("event-only lookup = %#v, %v", status, err)
	}
	// A partial tuple can never select an invitee either.
	partial := lookupInvitee()
	partial.CompetiosEntryLifecycleRevision = ""
	if _, err := service.GetAttendanceInviteeStatus(ctx, "competios", partial); !errors.Is(err, facade4eventius.ErrInvalidCompetiosAttendanceRequest) {
		t.Fatalf("partial tuple lookup error = %v", err)
	}
}

func TestCompetiosAttendanceCommandsAreIdempotentAndConflictOnChange(t *testing.T) {
	service, _ := newCompetiosAttendance(t, true)
	ctx := context.Background()
	event, invitation := ensureAttendance(t, service)

	// An identical replay returns the recorded projection without mutating.
	replay, err := service.EnsureAttendanceInviteeInvitation(ctx, "competios", requestInvitee(event.AttendanceEventID))
	if err != nil || replay.AttendanceInvitationID != invitation.AttendanceInvitationID {
		t.Fatalf("ensure replay = %#v, %v", replay, err)
	}
	// The same RequestID with a changed payload is a conflict, never a mutation.
	changed := requestInvitee(event.AttendanceEventID)
	changed.CompetiosInviteeKey = "invitee-b"
	if _, err := service.EnsureAttendanceInviteeInvitation(ctx, "competios", changed); !errors.Is(err, facade4eventius.ErrCompetiosAttendanceCommandConflict) {
		t.Fatalf("changed payload error = %v", err)
	}
	if _, err := service.CancelAttendanceEventCommand(ctx, "competios", facade4eventius.CancelAttendanceEventCommand{
		RequestID: "outbox-invitation", AttendanceEventID: event.AttendanceEventID, CompetiosEventKey: "competios-event", Reason: "cancelled",
	}); !errors.Is(err, facade4eventius.ErrCompetiosAttendanceCommandConflict) {
		t.Fatalf("cross-method reuse error = %v", err)
	}

	revoked, err := service.RevokeAttendanceInvitationCommand(ctx, "competios", revokeCommand(invitation))
	if err != nil || revoked.InvitationState != facade4eventius.AttendanceInvitationRevoked {
		t.Fatalf("revoke = %#v, %v", revoked, err)
	}
	again, err := service.RevokeAttendanceInvitationCommand(ctx, "competios", revokeCommand(invitation))
	if err != nil || again.AttendanceInvitationID != revoked.AttendanceInvitationID {
		t.Fatalf("revoke replay = %#v, %v", again, err)
	}
	if _, err := service.SubmitCompetiosAttendanceResponse(ctx, invitation.AttendanceInvitationID, "player", participation.CoarseNo, time.Now()); !errors.Is(err, eventius.ErrAttendanceNotFound) {
		t.Fatalf("revoked invitation accepted: %v", err)
	}
}

// The exact commands bind their target twice, so a correct RequestID cannot be
// pointed at a different invitation or a different Competios event.
func TestCompetiosAttendanceCommandsRejectMiscorrelatedTargets(t *testing.T) {
	service, _ := newCompetiosAttendance(t, true)
	ctx := context.Background()
	event, invitation := ensureAttendance(t, service)

	wrongInvitee := revokeCommand(invitation)
	wrongInvitee.RequestID, wrongInvitee.CompetiosInviteeKey = "outbox-revoke-b", "invitee-b"
	if _, err := service.RevokeAttendanceInvitationCommand(ctx, "competios", wrongInvitee); !errors.Is(err, facade4eventius.ErrInvalidCompetiosAttendanceRequest) {
		t.Fatalf("miscorrelated invitee error = %v", err)
	}
	wrongEvent := cancelCommand(event.AttendanceEventID)
	wrongEvent.CompetiosEventKey = "another-competios-event"
	if _, err := service.CancelAttendanceEventCommand(ctx, "competios", wrongEvent); !errors.Is(err, facade4eventius.ErrInvalidCompetiosAttendanceRequest) {
		t.Fatalf("miscorrelated event error = %v", err)
	}
	// The rejected commands bound nothing, so the bridge is untouched.
	status, err := service.GetAttendanceInviteeStatus(ctx, "competios", lookupInvitee())
	if err != nil || status.InvitationState != facade4eventius.AttendanceInvitationActive {
		t.Fatalf("rejected commands mutated state: %#v, %v", status, err)
	}
	// An invitee ensure whose event pair is not correlated is rejected too.
	miscorrelated := requestInvitee(event.AttendanceEventID)
	miscorrelated.RequestID, miscorrelated.CompetiosEventKey = "outbox-invitation-d", "another-competios-event"
	if _, err := service.EnsureAttendanceInviteeInvitation(ctx, "competios", miscorrelated); !errors.Is(err, facade4eventius.ErrInvalidCompetiosAttendanceRequest) {
		t.Fatalf("miscorrelated ensure error = %v", err)
	}
}

func TestCompetiosAttendanceRejectsMissingCalendarBindingWithoutMutation(t *testing.T) {
	service, _ := newCompetiosAttendance(t, false)
	_, err := service.EnsureAttendanceEvent(context.Background(), "competios", requestEvent())
	if err == nil {
		t.Fatal("expected calendar verification failure")
	}
	if _, statusErr := service.GetAttendanceStatus(context.Background(), "competios", "competios-event", ""); !errors.Is(statusErr, eventius.ErrAttendanceNotFound) {
		t.Fatalf("failed ensure mutated state: %v", statusErr)
	}
}

func TestCompetiosAttendanceConcurrentEnsureAndRedactedProjection(t *testing.T) {
	service, _ := newCompetiosAttendance(t, true)
	ctx := context.Background()
	event, err := service.EnsureAttendanceEvent(ctx, "competios", requestEvent())
	if err != nil {
		t.Fatal(err)
	}
	const workers = 12
	results := make(chan facade4eventius.AttendanceStatusProjection, workers)
	errs := make(chan error, workers)
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			result, err := service.EnsureAttendanceInviteeInvitation(ctx, "competios", requestInvitee(event.AttendanceEventID))
			if err != nil {
				errs <- err
				return
			}
			results <- result
		}()
	}
	wg.Wait()
	close(results)
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent ensure: %v", err)
	}
	var first facade4eventius.AttendanceStatusProjection
	for result := range results {
		if first.AttendanceInvitationID == "" {
			first = result
		} else if result.AttendanceInvitationID != first.AttendanceInvitationID {
			t.Fatalf("concurrent ensure produced two invitations: %q and %q", first.AttendanceInvitationID, result.AttendanceInvitationID)
		}
	}
	encoded, err := json.Marshal(first)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"player", "token", "contact", "payment", "dietary", "comment"} {
		if string(encoded) == secret || contains(string(encoded), secret) {
			t.Fatalf("safe Competios projection leaked %q: %s", secret, encoded)
		}
	}
}

func TestCompetiosAttendanceRequiresBoundAccount(t *testing.T) {
	service, _ := newCompetiosAttendance(t, true)
	ctx := context.Background()
	_, invitation := ensureAttendance(t, service)
	if _, err := service.SubmitCompetiosAttendanceResponse(ctx, invitation.AttendanceInvitationID, "other", participation.CoarseYes, time.Now()); !errors.Is(err, eventius.ErrAttendanceForbidden) {
		t.Fatalf("wrong account error = %v", err)
	}
	if _, err := service.SubmitCompetiosAttendanceResponse(ctx, invitation.AttendanceInvitationID, "player", participation.Coarse("later"), time.Now()); !errors.Is(err, facade4eventius.ErrInvalidCompetiosAttendanceRequest) {
		t.Fatalf("invalid response error = %v", err)
	}
}

func TestCompetiosAttendanceCanonicalInvitationLinkAndRSVPConformance(t *testing.T) {
	db := sneatcoretesting.NewMemoryDB()
	invitationStore := eventius.NewDalgoInvitationStore(db)
	linkStore := eventius.NewDalgoLinkStore(db)
	rsvpStore := eventius.NewDalgoRsvpStore(db)
	ids := []string{"canonical-invitation", "opaque-link-token"}
	service := eventius.NewCompetiosAttendanceWithStores(
		eventius.NewDalgoCompetiosAttendanceRepository(db), verifiedCalendar{valid: true},
		invitationStore, linkStore, rsvpStore, time.Now, func() string {
			value := ids[0]
			ids = ids[1:]
			return value
		},
	)
	ctx := context.Background()
	_, attendance := ensureAttendance(t, service)
	if _, err := invitationStore.Get(ctx, "space", "happening", string(attendance.AttendanceInvitationID)); err != nil {
		t.Fatalf("canonical invitation was not persisted: %v", err)
	}
	link, err := linkStore.Resolve(ctx, "opaque-link-token")
	if err != nil || link.InvitationID != string(attendance.AttendanceInvitationID) {
		t.Fatalf("canonical opaque link = %#v, %v", link, err)
	}
	if _, err := service.SubmitCompetiosAttendanceResponse(ctx, attendance.AttendanceInvitationID, "player", participation.CoarseNo, time.Now()); err != nil {
		t.Fatal(err)
	}
	rsvp, err := rsvpStore.Get(ctx, "space", "happening", string(attendance.AttendanceInvitationID))
	if err != nil || rsvp.Status != participation.CoarseNo {
		t.Fatalf("canonical RSVP = %#v, %v", rsvp, err)
	}
}

// The bridge commits in its own transaction, so a call can bind the command and
// then fail before the canonical invitation and link exist. A replay must repair
// that rather than report success over a half-written invitation.
func TestCompetiosAttendanceReplayRepairsMissingCanonicalInvitation(t *testing.T) {
	db := sneatcoretesting.NewMemoryDB()
	links := eventius.NewDalgoLinkStore(db)
	failing := &brokenInvitationStore{InvitationStore: eventius.NewDalgoInvitationStore(db), broken: true}
	tokens := 0
	newID := func() string {
		tokens++
		return "id-" + itoa(tokens)
	}
	service := eventius.NewCompetiosAttendanceWithStores(
		eventius.NewDalgoCompetiosAttendanceRepository(db), verifiedCalendar{valid: true},
		failing, links, eventius.NewDalgoRsvpStore(db), time.Now, newID,
	)
	ctx := context.Background()
	event, err := service.EnsureAttendanceEvent(ctx, "competios", requestEvent())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.EnsureAttendanceInviteeInvitation(ctx, "competios", requestInvitee(event.AttendanceEventID)); err == nil {
		t.Fatal("expected the canonical invitation write to fail")
	}

	failing.broken = false
	repaired, err := service.EnsureAttendanceInviteeInvitation(ctx, "competios", requestInvitee(event.AttendanceEventID))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := failing.Get(ctx, "space", "happening", string(repaired.AttendanceInvitationID)); err != nil {
		t.Fatalf("replay did not repair the canonical invitation: %v", err)
	}
}

type brokenInvitationStore struct {
	eventius.InvitationStore
	broken bool
}

func (s *brokenInvitationStore) Create(ctx context.Context, spaceID, eventID string, invitation eventius.Invitation) error {
	if s.broken {
		return errors.New("canonical invitation store unavailable")
	}
	return s.InvitationStore.Create(ctx, spaceID, eventID, invitation)
}

func TestCompetiosAttendanceCancellationSuppressesInvitations(t *testing.T) {
	service, _ := newCompetiosAttendance(t, true)
	ctx := context.Background()
	event, attendance := ensureAttendance(t, service)
	if err := service.AuthorizeInvitationSubmission(ctx, "space", "happening", string(attendance.AttendanceInvitationID), "player"); err != nil {
		t.Fatalf("bound account rejected: %v", err)
	}
	if err := service.AuthorizeInvitationSubmission(ctx, "space", "happening", string(attendance.AttendanceInvitationID), "other"); !errors.Is(err, eventius.ErrAttendanceForbidden) {
		t.Fatalf("unbound account error = %v", err)
	}
	if err := service.AuthorizeInvitationSubmission(ctx, "space", "happening", "ordinary-eventius-invitation", ""); err != nil {
		t.Fatalf("ordinary Eventius invitation should retain normal link policy: %v", err)
	}
	status, err := service.GetAttendanceInviteeStatus(ctx, "competios", lookupInvitee())
	if err != nil || status.AttendanceInvitationID != attendance.AttendanceInvitationID {
		t.Fatalf("status = %#v, %v", status, err)
	}
	cancelled, err := service.CancelAttendanceEventCommand(ctx, "competios", cancelCommand(event.AttendanceEventID))
	if err != nil || cancelled.EventState != facade4eventius.AttendanceEventCancelled {
		t.Fatalf("cancel = %#v, %v", cancelled, err)
	}
	status, err = service.GetAttendanceInviteeStatus(ctx, "competios", lookupInvitee())
	if err != nil || status.InvitationState != facade4eventius.AttendanceInvitationRevoked {
		t.Fatalf("cancelled invitation status = %#v, %v", status, err)
	}
	if err := service.AuthorizeInvitationSubmission(ctx, "space", "happening", string(attendance.AttendanceInvitationID), "player"); !errors.Is(err, eventius.ErrAttendanceNotFound) {
		t.Fatalf("cancelled invitation accepted: %v", err)
	}
	// A cancelled bridge cannot grow new invitations.
	late := requestInvitee(event.AttendanceEventID)
	late.RequestID, late.CompetiosInviteeKey = "outbox-invitation-late", "invitee-late"
	if _, err := service.EnsureAttendanceInviteeInvitation(ctx, "competios", late); !errors.Is(err, eventius.ErrAttendanceNotFound) {
		t.Fatalf("ensure after cancel error = %v", err)
	}
}

func TestCompetiosAttendanceRejectsConflictingCorrelation(t *testing.T) {
	service, _ := newCompetiosAttendance(t, true)
	ctx := context.Background()
	event, invitation := ensureAttendance(t, service)
	conflict := requestEvent()
	conflict.RequestID, conflict.CalendarEvent.HappeningID = "outbox-event-b", "another-happening"
	if _, err := service.EnsureAttendanceEvent(ctx, "competios", conflict); !errors.Is(err, facade4eventius.ErrInvalidCompetiosAttendanceRequest) {
		t.Fatalf("conflicting happening error = %v", err)
	}
	if _, err := service.EnsureAttendanceInviteeInvitation(ctx, "", requestInvitee(event.AttendanceEventID)); !errors.Is(err, facade4eventius.ErrInvalidCompetiosAttendanceRequest) {
		t.Fatalf("blank principal error = %v", err)
	}
	// The same invitee lifecycle cannot be re-bound to another responder.
	rebound := requestInvitee(event.AttendanceEventID)
	rebound.RequestID = "outbox-invitation-rebound"
	rebound.Responder.AccountID = "someone-else"
	if _, err := service.EnsureAttendanceInviteeInvitation(ctx, "competios", rebound); !errors.Is(err, facade4eventius.ErrInvalidCompetiosAttendanceRequest) {
		t.Fatalf("rebound responder error = %v", err)
	}
	if _, err := service.RevokeAttendanceInvitationCommand(ctx, "competios", facade4eventius.RevokeAttendanceInvitationCommand{
		RequestID: "outbox-revoke-invalid", AttendanceEventID: event.AttendanceEventID, AttendanceInvitationID: invitation.AttendanceInvitationID,
	}); !errors.Is(err, facade4eventius.ErrInvalidCompetiosAttendanceRequest) {
		t.Fatalf("incomplete revoke command error = %v", err)
	}
}

// Every entry point validates the principal and its request before it reads or
// writes anything, so a malformed call can never reach the durable bridge.
func TestCompetiosAttendanceValidatesBeforeTouchingState(t *testing.T) {
	service, _ := newCompetiosAttendance(t, true)
	ctx := context.Background()
	event, _ := ensureAttendance(t, service)
	invalid := func(name string, err error) {
		t.Helper()
		if !errors.Is(err, facade4eventius.ErrInvalidCompetiosAttendanceRequest) {
			t.Fatalf("%s error = %v", name, err)
		}
	}
	blankRequest := requestEvent()
	blankRequest.RequestID = ""
	_, err := service.EnsureAttendanceEvent(ctx, "competios", blankRequest)
	invalid("blank ensure event request id", err)
	_, err = service.EnsureAttendanceEvent(ctx, " padded ", requestEvent())
	invalid("non-canonical principal", err)
	_, err = service.EnsureAttendanceInviteeInvitation(ctx, "competios", facade4eventius.EnsureAttendanceInviteeInvitationRequest{RequestID: "outbox-x"})
	invalid("incomplete invitee ensure", err)
	_, err = service.GetAttendanceEventStatus(ctx, "", "competios-event")
	invalid("blank principal event status", err)
	_, err = service.GetAttendanceInviteeStatus(ctx, "", lookupInvitee())
	invalid("blank principal invitee status", err)
	_, err = service.GetAttendanceStatus(ctx, "", "competios-event", "registration")
	invalid("blank principal ambiguous lookup", err)
	_, err = service.CancelAttendanceEventCommand(ctx, "competios", facade4eventius.CancelAttendanceEventCommand{AttendanceEventID: event.AttendanceEventID, CompetiosEventKey: "competios-event", Reason: "cancelled"})
	invalid("cancel without request id", err)
	_, err = service.RevokeAttendanceInvitationCommand(ctx, "", revokeCommand(facade4eventius.AttendanceStatusProjection{}))
	invalid("blank principal revoke", err)

	// Unknown targets are reported as absent, never as an arbitrary neighbour.
	unknown := lookupInvitee()
	unknown.CompetiosInviteeKey = "never-enrolled"
	if _, err := service.GetAttendanceInviteeStatus(ctx, "competios", unknown); !errors.Is(err, eventius.ErrAttendanceNotFound) {
		t.Fatalf("unknown invitee error = %v", err)
	}
	if _, err := service.GetAttendanceEventStatus(ctx, "competios", "never-bridged"); !errors.Is(err, eventius.ErrAttendanceNotFound) {
		t.Fatalf("unknown event error = %v", err)
	}
	if _, err := service.CancelAttendanceEventCommand(ctx, "competios", cancelCommand("never-bridged")); !errors.Is(err, eventius.ErrAttendanceNotFound) {
		t.Fatalf("unknown cancel target error = %v", err)
	}
	stale := revokeCommand(facade4eventius.AttendanceStatusProjection{AttendanceEventID: event.AttendanceEventID, AttendanceInvitationID: "never-issued"})
	if _, err := service.RevokeAttendanceInvitationCommand(ctx, "competios", stale); !errors.Is(err, eventius.ErrAttendanceNotFound) {
		t.Fatalf("unknown revoke target error = %v", err)
	}
}

// A partially wired service must refuse work rather than half-bridge an event.
func TestCompetiosAttendanceRefusesWithoutItsPorts(t *testing.T) {
	db := sneatcoretesting.NewMemoryDB()
	repository := eventius.NewDalgoCompetiosAttendanceRepository(db)
	// Nil clock and id generator fall back to real defaults.
	noCalendar := eventius.NewCompetiosAttendanceWithStores(repository, nil, eventius.NewDalgoInvitationStore(db), eventius.NewDalgoLinkStore(db), eventius.NewDalgoRsvpStore(db), nil, nil)
	if _, err := noCalendar.EnsureAttendanceEvent(context.Background(), "competios", requestEvent()); !errors.Is(err, eventius.ErrAttendanceNotFound) {
		t.Fatalf("missing calendar verifier error = %v", err)
	}
	noStores := eventius.NewCompetiosAttendanceWithStores(repository, verifiedCalendar{valid: true}, nil, nil, nil, nil, nil)
	event, err := noStores.EnsureAttendanceEvent(context.Background(), "competios", requestEvent())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := noStores.EnsureAttendanceInviteeInvitation(context.Background(), "competios", requestInvitee(event.AttendanceEventID)); !errors.Is(err, eventius.ErrAttendanceNotFound) {
		t.Fatalf("missing invitation stores error = %v", err)
	}
}

func contains(value, term string) bool {
	for i := 0; i+len(term) <= len(value); i++ {
		if value[i:i+len(term)] == term {
			return true
		}
	}
	return false
}
