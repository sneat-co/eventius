package eventius

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/sneat-co/sneat-ext-contracts/eventius/facade4eventius"
	"github.com/sneat-co/sneat-ext-contracts/eventius/participation"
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
	return facade4eventius.ValidateCompetiosAttendanceServicePrincipalID(value)
}

func (s *CompetiosAttendance) EnsureAttendanceEvent(ctx context.Context, principal string, request facade4eventius.EnsureAttendanceEventRequest) (facade4eventius.AttendanceStatusProjection, error) {
	if err := requireServicePrincipal(principal); err != nil {
		return facade4eventius.AttendanceStatusProjection{}, err
	}
	fingerprint, err := facade4eventius.FingerprintEnsureAttendanceEventRequest(request)
	if err != nil {
		return facade4eventius.AttendanceStatusProjection{}, err
	}
	if s.calendar == nil || s.repository == nil {
		return facade4eventius.AttendanceStatusProjection{}, ErrAttendanceNotFound
	}
	// A replay answers from the recorded binding, so it never depends on the
	// host calendar port still resolving the happening.
	replayed, bound, err := s.replay(ctx, principal, request.RequestID, facade4eventius.AttendanceCommandEnsureEvent, fingerprint)
	if err != nil || bound {
		return replayed, err
	}
	// Verify before allocating any correlation. A missing/unscheduled binding is
	// therefore a retryable caller outcome with no Eventius mutation.
	if err := s.calendar.VerifyCalendarEvent(ctx, request.CalendarEvent); err != nil {
		return facade4eventius.AttendanceStatusProjection{}, err
	}
	return s.repository.RunCommand(ctx, principal, request.RequestID, facade4eventius.AttendanceCommandEnsureEvent, fingerprint, func(ctx context.Context, tx attendanceTx) (facade4eventius.AttendanceStatusProjection, error) {
		event, found, err := tx.GetEvent(ctx, request.CompetiosEventKey)
		if err != nil {
			return facade4eventius.AttendanceStatusProjection{}, err
		}
		if found {
			if event.CalendarEvent != request.CalendarEvent {
				return facade4eventius.AttendanceStatusProjection{}, facade4eventius.ErrInvalidCompetiosAttendanceRequest
			}
			return eventProjection(event), nil
		}
		event = attendanceEventRecord{
			CompetiosEventKey: request.CompetiosEventKey,
			AttendanceEventID: facade4eventius.AttendanceEventID(request.CalendarEvent.HappeningID),
			CalendarEvent:     request.CalendarEvent,
		}
		if _, taken, err := tx.GetEventByID(ctx, event.AttendanceEventID); err != nil {
			return facade4eventius.AttendanceStatusProjection{}, err
		} else if taken {
			return facade4eventius.AttendanceStatusProjection{}, facade4eventius.ErrInvalidCompetiosAttendanceRequest
		}
		if err := tx.PutEvent(ctx, event); err != nil {
			return facade4eventius.AttendanceStatusProjection{}, err
		}
		return eventProjection(event), nil
	})
}

// EnsureAttendanceInvitation is retained only for source compatibility. Its
// request cannot name one invitee lifecycle, so it fails closed rather than
// collapsing several of them onto a single invitation.
func (s *CompetiosAttendance) EnsureAttendanceInvitation(context.Context, string, facade4eventius.EnsureAttendanceInvitationRequest) (facade4eventius.AttendanceStatusProjection, error) {
	return facade4eventius.AttendanceStatusProjection{}, facade4eventius.ErrLegacyCompetiosAttendanceEnsureUnsupported
}

func (s *CompetiosAttendance) EnsureAttendanceInviteeInvitation(ctx context.Context, principal string, request facade4eventius.EnsureAttendanceInviteeInvitationRequest) (facade4eventius.AttendanceStatusProjection, error) {
	if err := requireServicePrincipal(principal); err != nil {
		return facade4eventius.AttendanceStatusProjection{}, err
	}
	fingerprint, err := facade4eventius.FingerprintEnsureAttendanceInviteeInvitationRequest(request)
	if err != nil {
		return facade4eventius.AttendanceStatusProjection{}, err
	}
	if s.repository == nil || s.invitations == nil || s.links == nil {
		return facade4eventius.AttendanceStatusProjection{}, ErrAttendanceNotFound
	}
	// The repository chooses the winning generated id in its transaction. A
	// concurrent retry that loses the race receives that exact canonical id.
	candidate := facade4eventius.AttendanceInvitationID(s.nextID())
	var event attendanceEventRecord
	var invitation attendanceInvitationRecord
	projection, err := s.repository.RunCommand(ctx, principal, request.RequestID, facade4eventius.AttendanceCommandEnsureInvitation, fingerprint, func(ctx context.Context, tx attendanceTx) (facade4eventius.AttendanceStatusProjection, error) {
		parent, found, err := tx.GetEventByID(ctx, request.AttendanceEventID)
		if err != nil {
			return facade4eventius.AttendanceStatusProjection{}, err
		}
		if !found {
			return facade4eventius.AttendanceStatusProjection{}, ErrAttendanceNotFound
		}
		// The pair must be correlated before anything is created or returned, so
		// an AttendanceEventID cannot be paired with another Competios event.
		if parent.CompetiosEventKey != request.CompetiosEventKey {
			return facade4eventius.AttendanceStatusProjection{}, facade4eventius.ErrInvalidCompetiosAttendanceRequest
		}
		if parent.Cancelled {
			return facade4eventius.AttendanceStatusProjection{}, ErrAttendanceNotFound
		}
		invitee := inviteeTupleOfEnsure(request)
		existing, found, err := tx.GetInvitation(ctx, request.AttendanceEventID, invitee)
		if err != nil {
			return facade4eventius.AttendanceStatusProjection{}, err
		}
		if found {
			if existing.Responder != request.Responder {
				return facade4eventius.AttendanceStatusProjection{}, facade4eventius.ErrInvalidCompetiosAttendanceRequest
			}
			event, invitation = parent, existing
			return bridgeInvitationProjection(parent, existing), nil
		}
		if _, taken, err := tx.GetInvitationByID(ctx, candidate); err != nil {
			return facade4eventius.AttendanceStatusProjection{}, err
		} else if taken {
			return facade4eventius.AttendanceStatusProjection{}, facade4eventius.ErrInvalidCompetiosAttendanceRequest
		}
		created := attendanceInvitationRecord{AttendanceEventID: request.AttendanceEventID, Invitee: invitee, InvitationID: candidate, Responder: request.Responder}
		if err := tx.PutInvitation(ctx, created); err != nil {
			return facade4eventius.AttendanceStatusProjection{}, err
		}
		event, invitation = parent, created
		return bridgeInvitationProjection(parent, created), nil
	})
	if err != nil {
		return facade4eventius.AttendanceStatusProjection{}, err
	}
	// A replay leaves the closure untouched, so reload the bridge it recorded.
	// The canonical invitation and link live outside the command transaction:
	// re-running their get-or-create is what repairs an earlier call that
	// committed the bridge and then failed before writing them.
	if invitation.InvitationID == "" {
		if event, invitation, err = s.loadInvitation(ctx, projection.AttendanceInvitationID); err != nil {
			return facade4eventius.AttendanceStatusProjection{}, err
		}
	}
	if err := s.ensureCanonicalInvitation(ctx, event, invitation); err != nil {
		return facade4eventius.AttendanceStatusProjection{}, err
	}
	return projection, nil
}

func (s *CompetiosAttendance) loadInvitation(ctx context.Context, invitationID facade4eventius.AttendanceInvitationID) (attendanceEventRecord, attendanceInvitationRecord, error) {
	invitation, err := s.repository.GetInvitationByID(ctx, invitationID)
	if err != nil {
		return attendanceEventRecord{}, attendanceInvitationRecord{}, err
	}
	event, err := s.repository.GetEventByID(ctx, invitation.AttendanceEventID)
	if err != nil {
		return attendanceEventRecord{}, attendanceInvitationRecord{}, err
	}
	return event, invitation, nil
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

// GetAttendanceStatus keeps the legacy signature. A registration key names zero
// or many invitee lifecycles, never one, so only the event-only lookup can be
// answered; callers wanting an invitation use GetAttendanceInviteeStatus.
func (s *CompetiosAttendance) GetAttendanceStatus(ctx context.Context, principal string, eventKey facade4eventius.CompetiosEventKey, registrationKey facade4eventius.CompetiosRegistrationKey) (facade4eventius.AttendanceStatusProjection, error) {
	if registrationKey != "" {
		if err := requireServicePrincipal(principal); err != nil {
			return facade4eventius.AttendanceStatusProjection{}, err
		}
		return facade4eventius.AttendanceStatusProjection{}, facade4eventius.ErrAmbiguousCompetiosAttendanceLookup
	}
	return s.GetAttendanceEventStatus(ctx, principal, eventKey)
}

func (s *CompetiosAttendance) GetAttendanceEventStatus(ctx context.Context, principal string, eventKey facade4eventius.CompetiosEventKey) (facade4eventius.AttendanceStatusProjection, error) {
	if err := requireServicePrincipal(principal); err != nil {
		return facade4eventius.AttendanceStatusProjection{}, err
	}
	event, err := s.repository.GetEvent(ctx, eventKey)
	if err != nil {
		return facade4eventius.AttendanceStatusProjection{}, err
	}
	return eventProjection(event), nil
}

func (s *CompetiosAttendance) GetAttendanceInviteeStatus(ctx context.Context, principal string, request facade4eventius.GetAttendanceInviteeStatusRequest) (facade4eventius.AttendanceStatusProjection, error) {
	if err := requireServicePrincipal(principal); err != nil {
		return facade4eventius.AttendanceStatusProjection{}, err
	}
	if err := facade4eventius.ValidateGetAttendanceInviteeStatusRequest(request); err != nil {
		return facade4eventius.AttendanceStatusProjection{}, err
	}
	event, err := s.repository.GetEvent(ctx, request.CompetiosEventKey)
	if err != nil {
		return facade4eventius.AttendanceStatusProjection{}, err
	}
	invitation, err := s.repository.GetInvitation(ctx, event.AttendanceEventID, inviteeTupleOfLookup(request))
	if err != nil {
		return facade4eventius.AttendanceStatusProjection{}, err
	}
	return s.invitationProjection(ctx, event, invitation)
}

// RevokeAttendanceInvitation is retained only for source compatibility. Its
// signature carries no RequestID, so it cannot offer the durable replay and
// conflict semantics an auditable revoke requires.
func (s *CompetiosAttendance) RevokeAttendanceInvitation(context.Context, string, facade4eventius.AttendanceInvitationID, string) (facade4eventius.AttendanceStatusProjection, error) {
	return facade4eventius.AttendanceStatusProjection{}, facade4eventius.ErrLegacyCompetiosAttendanceMutationUnsupported
}

// CancelAttendanceEvent is retained only for source compatibility; see
// RevokeAttendanceInvitation.
func (s *CompetiosAttendance) CancelAttendanceEvent(context.Context, string, facade4eventius.AttendanceEventID, string) (facade4eventius.AttendanceStatusProjection, error) {
	return facade4eventius.AttendanceStatusProjection{}, facade4eventius.ErrLegacyCompetiosAttendanceMutationUnsupported
}

func (s *CompetiosAttendance) RevokeAttendanceInvitationCommand(ctx context.Context, principal string, command facade4eventius.RevokeAttendanceInvitationCommand) (facade4eventius.AttendanceStatusProjection, error) {
	if err := requireServicePrincipal(principal); err != nil {
		return facade4eventius.AttendanceStatusProjection{}, err
	}
	fingerprint, err := facade4eventius.FingerprintRevokeAttendanceInvitationCommand(command)
	if err != nil {
		return facade4eventius.AttendanceStatusProjection{}, err
	}
	return s.repository.RunCommand(ctx, principal, command.RequestID, facade4eventius.AttendanceCommandRevokeInvitation, fingerprint, func(ctx context.Context, tx attendanceTx) (facade4eventius.AttendanceStatusProjection, error) {
		invitation, found, err := tx.GetInvitationByID(ctx, command.AttendanceInvitationID)
		if err != nil {
			return facade4eventius.AttendanceStatusProjection{}, err
		}
		if !found {
			return facade4eventius.AttendanceStatusProjection{}, ErrAttendanceNotFound
		}
		event, found, err := tx.GetEventByID(ctx, invitation.AttendanceEventID)
		if err != nil {
			return facade4eventius.AttendanceStatusProjection{}, err
		}
		if !found {
			return facade4eventius.AttendanceStatusProjection{}, ErrAttendanceNotFound
		}
		if err := facade4eventius.ValidateRevokeAttendanceInvitationTarget(command, bridgeInvitationProjection(event, invitation)); err != nil {
			return facade4eventius.AttendanceStatusProjection{}, err
		}
		invitation.Revoked, invitation.RevokedReason = true, command.Reason
		if err := tx.PutInvitation(ctx, invitation); err != nil {
			return facade4eventius.AttendanceStatusProjection{}, err
		}
		return bridgeInvitationProjection(event, invitation), nil
	})
}

func (s *CompetiosAttendance) CancelAttendanceEventCommand(ctx context.Context, principal string, command facade4eventius.CancelAttendanceEventCommand) (facade4eventius.AttendanceStatusProjection, error) {
	if err := requireServicePrincipal(principal); err != nil {
		return facade4eventius.AttendanceStatusProjection{}, err
	}
	fingerprint, err := facade4eventius.FingerprintCancelAttendanceEventCommand(command)
	if err != nil {
		return facade4eventius.AttendanceStatusProjection{}, err
	}
	return s.repository.RunCommand(ctx, principal, command.RequestID, facade4eventius.AttendanceCommandCancelEvent, fingerprint, func(ctx context.Context, tx attendanceTx) (facade4eventius.AttendanceStatusProjection, error) {
		event, found, err := tx.GetEventByID(ctx, command.AttendanceEventID)
		if err != nil {
			return facade4eventius.AttendanceStatusProjection{}, err
		}
		if !found {
			return facade4eventius.AttendanceStatusProjection{}, ErrAttendanceNotFound
		}
		if err := facade4eventius.ValidateCancelAttendanceEventTarget(command, eventProjection(event)); err != nil {
			return facade4eventius.AttendanceStatusProjection{}, err
		}
		event.Cancelled, event.CancelledReason = true, command.Reason
		// Invitation suppression is derived from the cancelled parent rather
		// than written per invitation, so it cannot lag behind this write.
		if err := tx.PutEvent(ctx, event); err != nil {
			return facade4eventius.AttendanceStatusProjection{}, err
		}
		return eventProjection(event), nil
	})
}

// replay reads the durable binding before a command opens its transaction. It
// reports bound=false when the request has never been seen, leaving the atomic
// re-check to the repository.
func (s *CompetiosAttendance) replay(ctx context.Context, principal, requestID string, operation facade4eventius.AttendanceCommandOperation, fingerprint facade4eventius.AttendanceCommandPayloadFingerprint) (facade4eventius.AttendanceStatusProjection, bool, error) {
	binding, err := s.repository.GetCommandBinding(ctx, principal, requestID)
	if errors.Is(err, ErrAttendanceNotFound) {
		return facade4eventius.AttendanceStatusProjection{}, false, nil
	}
	if err != nil {
		return facade4eventius.AttendanceStatusProjection{}, false, err
	}
	projection, err := facade4eventius.ResolveAttendanceCommandReplay(binding, principal, requestID, operation, fingerprint)
	return projection, true, err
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

func inviteeTupleOfEnsure(request facade4eventius.EnsureAttendanceInviteeInvitationRequest) attendanceInviteeTuple {
	return attendanceInviteeTuple{
		CompetiosTournamentKey:          request.CompetiosTournamentKey,
		CompetiosCompetitionKey:         request.CompetiosCompetitionKey,
		CompetiosEntryKey:               request.CompetiosEntryKey,
		CompetiosRegistrationKey:        request.CompetiosRegistrationKey,
		CompetiosInviteeKey:             request.CompetiosInviteeKey,
		CompetiosEntryLifecycleRevision: request.CompetiosEntryLifecycleRevision,
	}
}

func inviteeTupleOfLookup(request facade4eventius.GetAttendanceInviteeStatusRequest) attendanceInviteeTuple {
	return attendanceInviteeTuple{
		CompetiosTournamentKey:          request.CompetiosTournamentKey,
		CompetiosCompetitionKey:         request.CompetiosCompetitionKey,
		CompetiosEntryKey:               request.CompetiosEntryKey,
		CompetiosRegistrationKey:        request.CompetiosRegistrationKey,
		CompetiosInviteeKey:             request.CompetiosInviteeKey,
		CompetiosEntryLifecycleRevision: request.CompetiosEntryLifecycleRevision,
	}
}

func eventProjection(event attendanceEventRecord) facade4eventius.AttendanceStatusProjection {
	state := facade4eventius.AttendanceEventActive
	if event.Cancelled {
		state = facade4eventius.AttendanceEventCancelled
	}
	return facade4eventius.AttendanceStatusProjection{CompetiosEventKey: event.CompetiosEventKey, AttendanceEventID: event.AttendanceEventID, EventState: state}
}

// bridgeInvitationProjection is the safe projection of the durable bridge
// alone. Command paths use it because reading the RSVP store would nest a
// second transaction inside the command's own.
func bridgeInvitationProjection(event attendanceEventRecord, invitation attendanceInvitationRecord) facade4eventius.AttendanceStatusProjection {
	projection := eventProjection(event)
	projection.CompetiosTournamentKey = invitation.Invitee.CompetiosTournamentKey
	projection.CompetiosCompetitionKey = invitation.Invitee.CompetiosCompetitionKey
	projection.CompetiosEntryKey = invitation.Invitee.CompetiosEntryKey
	projection.CompetiosRegistrationKey = invitation.Invitee.CompetiosRegistrationKey
	projection.CompetiosInviteeKey = invitation.Invitee.CompetiosInviteeKey
	projection.CompetiosEntryLifecycleRevision = invitation.Invitee.CompetiosEntryLifecycleRevision
	projection.AttendanceInvitationID = invitation.InvitationID
	projection.InvitationState = facade4eventius.AttendanceInvitationActive
	if invitation.Revoked || event.Cancelled {
		projection.InvitationState = facade4eventius.AttendanceInvitationRevoked
	}
	return projection
}

func (s *CompetiosAttendance) invitationProjection(ctx context.Context, event attendanceEventRecord, invitation attendanceInvitationRecord) (facade4eventius.AttendanceStatusProjection, error) {
	projection := bridgeInvitationProjection(event, invitation)
	if projection.InvitationState == facade4eventius.AttendanceInvitationRevoked {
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

var _ facade4eventius.CompetiosAttendanceCommandService = (*CompetiosAttendance)(nil)
