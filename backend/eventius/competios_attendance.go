package eventius

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/sneat-co/ext-eventius/backend/facade4eventius"
	"github.com/sneat-co/ext-eventius/backend/participation"
)

// CalendarEventVerifier verifies that a reference is an already-created,
// scheduled, active Calendarius kind=event Happening. It is deliberately a
// host port: Eventius must not guess a space or create a fallback happening.
type CalendarEventVerifier interface {
	VerifyCalendarEvent(context.Context, facade4eventius.CalendarEventRef) error
}

var (
	ErrAttendanceNotFound  = errors.New("competios attendance not found")
	ErrAttendanceForbidden = errors.New("competios attendance responder is not bound to invitation")
)

// CompetiosAttendance owns only the durable bridge from a Competios Event to
// its existing Calendarius happening. Invitations, links, and RSVP responses
// remain in the normal Eventius stores; this type never keeps a response map or
// manufactures an Eventius Event aggregate.
type CompetiosAttendance struct {
	calendar    CalendarEventVerifier
	repository  CompetiosAttendanceRepository
	invitations InvitationStore
	links       LinkStore
	rsvps       RsvpStore
	now         Clock
	newID       IDGen
	idMu        sync.Mutex
}

func (s *CompetiosAttendance) nextID() string {
	s.idMu.Lock()
	defer s.idMu.Unlock()
	return s.newID()
}

// NewCompetiosAttendance is the production composition root. A dalgo DB is
// backed by Firestore in production and dalgo2memory in tests, exercising the
// same durable repository rather than a forgiving in-memory implementation.
func NewCompetiosAttendance(db dal.DB, calendar CalendarEventVerifier, now Clock, newID IDGen) *CompetiosAttendance {
	return NewCompetiosAttendanceWithStores(
		NewDalgoCompetiosAttendanceRepository(db), calendar,
		NewDalgoInvitationStore(db), NewDalgoLinkStore(db), NewDalgoRsvpStore(db), now, newID,
	)
}

// NewCompetiosAttendanceWithStores permits hosts and conformance tests to use
// their normal Eventius persistence adapters. It is intentionally not a
// convenience constructor for a process-local map.
func NewCompetiosAttendanceWithStores(repository CompetiosAttendanceRepository, calendar CalendarEventVerifier, invitations InvitationStore, links LinkStore, rsvps RsvpStore, now Clock, newID IDGen) *CompetiosAttendance {
	if now == nil {
		now = time.Now
	}
	if newID == nil {
		newID = randomID
	}
	return &CompetiosAttendance{calendar: calendar, repository: repository, invitations: invitations, links: links, rsvps: rsvps, now: now, newID: newID}
}

func requireServicePrincipal(value string) error {
	if strings.TrimSpace(value) == "" {
		return facade4eventius.ErrInvalidCompetiosAttendanceRequest
	}
	return nil
}

func (s *CompetiosAttendance) EnsureAttendanceEvent(ctx context.Context, principal string, request facade4eventius.EnsureAttendanceEventRequest) (facade4eventius.AttendanceStatusProjection, error) {
	if err := requireServicePrincipal(principal); err != nil {
		return facade4eventius.AttendanceStatusProjection{}, err
	}
	if err := facade4eventius.ValidateEnsureAttendanceEventRequest(request); err != nil {
		return facade4eventius.AttendanceStatusProjection{}, err
	}
	if s.calendar == nil || s.repository == nil {
		return facade4eventius.AttendanceStatusProjection{}, ErrAttendanceNotFound
	}
	// Verify before allocating any correlation. A missing/unscheduled binding is
	// therefore a retryable caller outcome with no Eventius mutation.
	if err := s.calendar.VerifyCalendarEvent(ctx, request.CalendarEvent); err != nil {
		return facade4eventius.AttendanceStatusProjection{}, err
	}
	record, err := s.repository.EnsureEvent(ctx, attendanceEventRecord{
		CompetiosEventKey: request.CompetiosEventKey,
		CalendarEvent:     request.CalendarEvent,
	})
	if err != nil {
		return facade4eventius.AttendanceStatusProjection{}, err
	}
	return s.eventProjection(record), nil
}

func (s *CompetiosAttendance) EnsureAttendanceInvitation(ctx context.Context, principal string, request facade4eventius.EnsureAttendanceInvitationRequest) (facade4eventius.AttendanceStatusProjection, error) {
	if err := requireServicePrincipal(principal); err != nil {
		return facade4eventius.AttendanceStatusProjection{}, err
	}
	if err := facade4eventius.ValidateEnsureAttendanceInvitationRequest(request); err != nil {
		return facade4eventius.AttendanceStatusProjection{}, err
	}
	if s.repository == nil || s.invitations == nil || s.links == nil {
		return facade4eventius.AttendanceStatusProjection{}, ErrAttendanceNotFound
	}
	event, err := s.repository.GetEventByID(ctx, request.AttendanceEventID)
	if err != nil {
		return facade4eventius.AttendanceStatusProjection{}, err
	}
	if event.Cancelled {
		return facade4eventius.AttendanceStatusProjection{}, ErrAttendanceNotFound
	}

	// The repository chooses the winning generated id in its transaction. A
	// concurrent retry that loses the race receives that exact canonical id.
	invitation, err := s.repository.EnsureInvitation(ctx, attendanceInvitationRecord{
		AttendanceEventID:        request.AttendanceEventID,
		CompetiosRegistrationKey: request.CompetiosRegistrationKey,
		CompetiosTournamentKey:   request.CompetiosTournamentKey,
		CompetiosCompetitionKey:  request.CompetiosCompetitionKey,
		CompetiosEntryKey:        request.CompetiosEntryKey,
		Responder:                request.Responder,
		InvitationID:             facade4eventius.AttendanceInvitationID(s.nextID()),
	})
	if err != nil {
		return facade4eventius.AttendanceStatusProjection{}, err
	}
	if err := s.ensureCanonicalInvitation(ctx, event, invitation); err != nil {
		return facade4eventius.AttendanceStatusProjection{}, err
	}
	return s.invitationProjection(ctx, event, invitation)
}

func (s *CompetiosAttendance) ensureCanonicalInvitation(ctx context.Context, event attendanceEventRecord, invitation attendanceInvitationRecord) error {
	// The canonical invitation is deliberately reference-only. Account/guardian
	// binding belongs to the durable private bridge record, not the public host
	// invitation projection and never to Competios.
	if _, err := s.invitations.Get(ctx, event.CalendarEvent.SpaceID, event.CalendarEvent.HappeningID, string(invitation.InvitationID)); err != nil {
		if !errors.Is(err, ErrInvitationNotFound) {
			return err
		}
		if err := s.invitations.Create(ctx, event.CalendarEvent.SpaceID, event.CalendarEvent.HappeningID, Invitation{
			ID: string(invitation.InvitationID), CreatedAt: s.now().UTC(),
		}); err != nil {
			return err
		}
	}
	// An opaque link is Eventius-only transport authority. Do not put its token
	// or URL into the bridge record or return it in the Competios projection.
	_, err := s.links.GetOrCreateInvitee(ctx, event.CalendarEvent.SpaceID, event.CalendarEvent.HappeningID, string(invitation.InvitationID), s.nextID())
	return err
}

func (s *CompetiosAttendance) GetAttendanceStatus(ctx context.Context, principal string, eventKey facade4eventius.CompetiosEventKey, registrationKey facade4eventius.CompetiosRegistrationKey) (facade4eventius.AttendanceStatusProjection, error) {
	if err := requireServicePrincipal(principal); err != nil {
		return facade4eventius.AttendanceStatusProjection{}, err
	}
	event, err := s.repository.GetEvent(ctx, eventKey)
	if err != nil {
		return facade4eventius.AttendanceStatusProjection{}, err
	}
	if registrationKey == "" {
		return s.eventProjection(event), nil
	}
	invitation, err := s.repository.GetInvitation(ctx, event.AttendanceEventID, registrationKey)
	if err != nil {
		return facade4eventius.AttendanceStatusProjection{}, err
	}
	return s.invitationProjection(ctx, event, invitation)
}

func (s *CompetiosAttendance) RevokeAttendanceInvitation(ctx context.Context, principal string, invitationID facade4eventius.AttendanceInvitationID, _ string) (facade4eventius.AttendanceStatusProjection, error) {
	if err := requireServicePrincipal(principal); err != nil {
		return facade4eventius.AttendanceStatusProjection{}, err
	}
	invitation, err := s.repository.RevokeInvitation(ctx, invitationID)
	if err != nil {
		return facade4eventius.AttendanceStatusProjection{}, err
	}
	event, err := s.repository.GetEventByID(ctx, invitation.AttendanceEventID)
	if err != nil {
		return facade4eventius.AttendanceStatusProjection{}, err
	}
	return s.invitationProjection(ctx, event, invitation)
}

func (s *CompetiosAttendance) CancelAttendanceEvent(ctx context.Context, principal string, eventID facade4eventius.AttendanceEventID, _ string) (facade4eventius.AttendanceStatusProjection, error) {
	if err := requireServicePrincipal(principal); err != nil {
		return facade4eventius.AttendanceStatusProjection{}, err
	}
	event, err := s.repository.CancelEvent(ctx, eventID)
	if err != nil {
		return facade4eventius.AttendanceStatusProjection{}, err
	}
	return s.eventProjection(event), nil
}

// SubmitCompetiosAttendanceResponse writes the normal canonical RSVP record,
// keyed by the canonical invitation. It neither knows nor changes registration,
// booking, payment, roster, fixture, or result state.
func (s *CompetiosAttendance) SubmitCompetiosAttendanceResponse(ctx context.Context, invitationID facade4eventius.AttendanceInvitationID, accountID string, answer participation.Coarse, now time.Time) (facade4eventius.AttendanceStatusProjection, error) {
	if !answer.IsValid() {
		return facade4eventius.AttendanceStatusProjection{}, facade4eventius.ErrInvalidCompetiosAttendanceRequest
	}
	invitation, event, err := s.authorize(ctx, invitationID, accountID)
	if err != nil {
		return facade4eventius.AttendanceStatusProjection{}, err
	}
	at := now.UTC()
	if at.IsZero() {
		at = s.now().UTC()
	}
	rsvp := Rsvp{ID: string(invitationID), InvitationID: string(invitationID), Status: answer, ViaAccount: true, SubmittedAt: at}
	if _, err := s.rsvps.Get(ctx, event.CalendarEvent.SpaceID, event.CalendarEvent.HappeningID, rsvp.ID); err != nil {
		if !errors.Is(err, ErrRsvpNotFound) {
			return facade4eventius.AttendanceStatusProjection{}, err
		}
		if err := s.rsvps.Create(ctx, event.CalendarEvent.SpaceID, event.CalendarEvent.HappeningID, rsvp); err != nil {
			return facade4eventius.AttendanceStatusProjection{}, err
		}
	} else if err := s.rsvps.Update(ctx, event.CalendarEvent.SpaceID, event.CalendarEvent.HappeningID, rsvp); err != nil {
		return facade4eventius.AttendanceStatusProjection{}, err
	}
	return s.invitationProjection(ctx, event, invitation)
}

// AuthorizeInvitationSubmission lets the public RSVP handler apply the same
// account/guardian rule for a bearer-link submission. It returns nil for an
// ordinary Eventius invitation that is not a Competios attendance invitation.
func (s *CompetiosAttendance) AuthorizeInvitationSubmission(ctx context.Context, spaceID, happeningID, invitationID, accountID string) error {
	invitation, err := s.repository.GetInvitationByID(ctx, facade4eventius.AttendanceInvitationID(invitationID))
	if errors.Is(err, ErrAttendanceNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	event, err := s.repository.GetEventByID(ctx, invitation.AttendanceEventID)
	if err != nil {
		return err
	}
	if event.CalendarEvent.SpaceID != spaceID || event.CalendarEvent.HappeningID != happeningID {
		return ErrAttendanceNotFound
	}
	_, _, err = s.authorize(ctx, invitation.InvitationID, accountID)
	return err
}

func (s *CompetiosAttendance) authorize(ctx context.Context, invitationID facade4eventius.AttendanceInvitationID, accountID string) (attendanceInvitationRecord, attendanceEventRecord, error) {
	invitation, err := s.repository.GetInvitationByID(ctx, invitationID)
	if err != nil {
		return attendanceInvitationRecord{}, attendanceEventRecord{}, err
	}
	event, err := s.repository.GetEventByID(ctx, invitation.AttendanceEventID)
	if err != nil {
		return attendanceInvitationRecord{}, attendanceEventRecord{}, err
	}
	if event.Cancelled || invitation.Revoked {
		return attendanceInvitationRecord{}, attendanceEventRecord{}, ErrAttendanceNotFound
	}
	if strings.TrimSpace(accountID) == "" || accountID != invitation.Responder.AccountID {
		return attendanceInvitationRecord{}, attendanceEventRecord{}, ErrAttendanceForbidden
	}
	return invitation, event, nil
}

func (s *CompetiosAttendance) eventProjection(event attendanceEventRecord) facade4eventius.AttendanceStatusProjection {
	state := facade4eventius.AttendanceEventActive
	if event.Cancelled {
		state = facade4eventius.AttendanceEventCancelled
	}
	return facade4eventius.AttendanceStatusProjection{CompetiosEventKey: event.CompetiosEventKey, AttendanceEventID: event.AttendanceEventID, EventState: state}
}

func (s *CompetiosAttendance) invitationProjection(ctx context.Context, event attendanceEventRecord, invitation attendanceInvitationRecord) (facade4eventius.AttendanceStatusProjection, error) {
	projection := s.eventProjection(event)
	projection.CompetiosRegistrationKey = invitation.CompetiosRegistrationKey
	projection.CompetiosTournamentKey = invitation.CompetiosTournamentKey
	projection.CompetiosCompetitionKey = invitation.CompetiosCompetitionKey
	projection.CompetiosEntryKey = invitation.CompetiosEntryKey
	projection.AttendanceInvitationID = invitation.InvitationID
	projection.InvitationState = facade4eventius.AttendanceInvitationActive
	if invitation.Revoked || event.Cancelled {
		projection.InvitationState = facade4eventius.AttendanceInvitationRevoked
		return projection, nil
	}
	rsvp, err := s.rsvps.Get(ctx, event.CalendarEvent.SpaceID, event.CalendarEvent.HappeningID, string(invitation.InvitationID))
	if errors.Is(err, ErrRsvpNotFound) {
		return projection, nil
	}
	if err != nil {
		return facade4eventius.AttendanceStatusProjection{}, err
	}
	answer, at := rsvp.Status, rsvp.SubmittedAt
	projection.Response, projection.RespondedAt = &answer, &at
	return projection, nil
}

var _ facade4eventius.CompetiosAttendanceService = (*CompetiosAttendance)(nil)
