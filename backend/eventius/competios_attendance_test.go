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
	"github.com/sneat-co/ext-eventius/backend/facade4eventius"
	"github.com/sneat-co/ext-eventius/backend/participation"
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

func requestInvitation(eventID facade4eventius.AttendanceEventID) facade4eventius.EnsureAttendanceInvitationRequest {
	return facade4eventius.EnsureAttendanceInvitationRequest{RequestID: "outbox-invitation", AttendanceEventID: eventID, CompetiosRegistrationKey: "registration", CompetiosTournamentKey: "tournament", CompetiosCompetitionKey: "competition", CompetiosEntryKey: "entry", Responder: facade4eventius.AttendanceResponderRef{Kind: facade4eventius.AttendanceResponderAccount, AccountID: "player"}}
}

func TestCompetiosAttendanceUsesCanonicalStoresAndSurvivesColdRestart(t *testing.T) {
	service, db := newCompetiosAttendance(t, true)
	ctx := context.Background()
	event, err := service.EnsureAttendanceEvent(ctx, "competios", requestEvent())
	if err != nil {
		t.Fatal(err)
	}
	if event.AttendanceEventID != "happening" {
		t.Fatalf("attendance must use the supplied canonical happening, got %q", event.AttendanceEventID)
	}
	invitation, err := service.EnsureAttendanceInvitation(ctx, "competios", requestInvitation(event.AttendanceEventID))
	if err != nil {
		t.Fatal(err)
	}
	if invitation.AttendanceInvitationID == "" {
		t.Fatal("expected canonical invitation")
	}

	// Reconstruct the service with the same DAL DB. No process-local state is
	// retained, and both ensures resolve to the first correlation.
	restarted := eventius.NewCompetiosAttendance(db, verifiedCalendar{valid: true}, time.Now, func() string { return "would-be-new" })
	again, err := restarted.EnsureAttendanceEvent(ctx, "competios", requestEvent())
	if err != nil || again.AttendanceEventID != event.AttendanceEventID {
		t.Fatalf("event ensure after restart = %#v, %v", again, err)
	}
	againInvitation, err := restarted.EnsureAttendanceInvitation(ctx, "competios", requestInvitation(event.AttendanceEventID))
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
			result, err := service.EnsureAttendanceInvitation(ctx, "competios", requestInvitation(event.AttendanceEventID))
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

func TestCompetiosAttendanceRequiresBoundAccountAndRevokePreventsResponse(t *testing.T) {
	service, _ := newCompetiosAttendance(t, true)
	ctx := context.Background()
	event, err := service.EnsureAttendanceEvent(ctx, "competios", requestEvent())
	if err != nil {
		t.Fatal(err)
	}
	invitation, err := service.EnsureAttendanceInvitation(ctx, "competios", requestInvitation(event.AttendanceEventID))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.SubmitCompetiosAttendanceResponse(ctx, invitation.AttendanceInvitationID, "other", participation.CoarseYes, time.Now()); !errors.Is(err, eventius.ErrAttendanceForbidden) {
		t.Fatalf("wrong account error = %v", err)
	}
	if _, err := service.RevokeAttendanceInvitation(ctx, "competios", invitation.AttendanceInvitationID, "withdrawn"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.SubmitCompetiosAttendanceResponse(ctx, invitation.AttendanceInvitationID, "player", participation.CoarseNo, time.Now()); !errors.Is(err, eventius.ErrAttendanceNotFound) {
		t.Fatalf("revoked invitation accepted: %v", err)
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
	event, err := service.EnsureAttendanceEvent(ctx, "competios", requestEvent())
	if err != nil {
		t.Fatal(err)
	}
	attendance, err := service.EnsureAttendanceInvitation(ctx, "competios", requestInvitation(event.AttendanceEventID))
	if err != nil {
		t.Fatal(err)
	}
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

func TestCompetiosAttendanceStatusCancellationAndAuthorization(t *testing.T) {
	service, _ := newCompetiosAttendance(t, true)
	ctx := context.Background()
	event, err := service.EnsureAttendanceEvent(ctx, "competios", requestEvent())
	if err != nil {
		t.Fatal(err)
	}
	attendance, err := service.EnsureAttendanceInvitation(ctx, "competios", requestInvitation(event.AttendanceEventID))
	if err != nil {
		t.Fatal(err)
	}
	if err := service.AuthorizeInvitationSubmission(ctx, "space", "happening", string(attendance.AttendanceInvitationID), "player"); err != nil {
		t.Fatalf("bound account rejected: %v", err)
	}
	if err := service.AuthorizeInvitationSubmission(ctx, "space", "happening", string(attendance.AttendanceInvitationID), "other"); !errors.Is(err, eventius.ErrAttendanceForbidden) {
		t.Fatalf("unbound account error = %v", err)
	}
	if err := service.AuthorizeInvitationSubmission(ctx, "space", "happening", "ordinary-eventius-invitation", ""); err != nil {
		t.Fatalf("ordinary Eventius invitation should retain normal link policy: %v", err)
	}
	status, err := service.GetAttendanceStatus(ctx, "competios", "competios-event", "registration")
	if err != nil || status.AttendanceInvitationID != attendance.AttendanceInvitationID {
		t.Fatalf("status = %#v, %v", status, err)
	}
	cancelled, err := service.CancelAttendanceEvent(ctx, "competios", event.AttendanceEventID, "cancelled")
	if err != nil || cancelled.EventState != facade4eventius.AttendanceEventCancelled {
		t.Fatalf("cancel = %#v, %v", cancelled, err)
	}
	status, err = service.GetAttendanceStatus(ctx, "competios", "competios-event", "registration")
	if err != nil || status.InvitationState != facade4eventius.AttendanceInvitationRevoked {
		t.Fatalf("cancelled invitation status = %#v, %v", status, err)
	}
	if err := service.AuthorizeInvitationSubmission(ctx, "space", "happening", string(attendance.AttendanceInvitationID), "player"); !errors.Is(err, eventius.ErrAttendanceNotFound) {
		t.Fatalf("cancelled invitation accepted: %v", err)
	}
}

func TestCompetiosAttendanceRejectsConflictingCorrelation(t *testing.T) {
	service, _ := newCompetiosAttendance(t, true)
	ctx := context.Background()
	event, err := service.EnsureAttendanceEvent(ctx, "competios", requestEvent())
	if err != nil {
		t.Fatal(err)
	}
	conflict := requestEvent()
	conflict.CalendarEvent.HappeningID = "another-happening"
	if _, err := service.EnsureAttendanceEvent(ctx, "competios", conflict); !errors.Is(err, facade4eventius.ErrInvalidCompetiosAttendanceRequest) {
		t.Fatalf("conflicting happening error = %v", err)
	}
	if _, err := service.EnsureAttendanceInvitation(ctx, "", requestInvitation(event.AttendanceEventID)); !errors.Is(err, facade4eventius.ErrInvalidCompetiosAttendanceRequest) {
		t.Fatalf("blank principal error = %v", err)
	}
	invitation, err := service.EnsureAttendanceInvitation(ctx, "competios", requestInvitation(event.AttendanceEventID))
	if err != nil {
		t.Fatal(err)
	}
	conflictingInvite := requestInvitation(event.AttendanceEventID)
	conflictingInvite.CompetiosEntryKey = "another-entry"
	if _, err := service.EnsureAttendanceInvitation(ctx, "competios", conflictingInvite); !errors.Is(err, facade4eventius.ErrInvalidCompetiosAttendanceRequest) {
		t.Fatalf("conflicting entry error = %v", err)
	}
	if _, err := service.SubmitCompetiosAttendanceResponse(ctx, invitation.AttendanceInvitationID, "player", participation.Coarse("later"), time.Now()); !errors.Is(err, facade4eventius.ErrInvalidCompetiosAttendanceRequest) {
		t.Fatalf("invalid response error = %v", err)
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
