package eventius

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/sneat-ext-contracts/eventius/facade4eventius"
)

const (
	competiosAttendanceEventsCollection      = "competiosAttendanceEvents"
	competiosAttendanceInvitationsCollection = "competiosAttendanceInvitations"
	competiosAttendanceCommandsCollection    = "competiosAttendanceCommands"
)

// CompetiosAttendanceRepository is the private, durable correlation store.
// It contains only typed opaque identities and lifecycle state; RSVP content,
// links, contact data, and payment data live elsewhere (or not at all).
type CompetiosAttendanceRepository interface {
	// RunCommand performs one exact attendance command. The binding read, the
	// mutation, the reason audit, and the binding write share a single atomic
	// unit; a replay of the same (principal, requestID) never mutates again.
	RunCommand(ctx context.Context, principal, requestID string, operation facade4eventius.AttendanceCommandOperation, fingerprint facade4eventius.AttendanceCommandPayloadFingerprint, mutate attendanceMutation) (facade4eventius.AttendanceStatusProjection, error)
	GetCommandBinding(ctx context.Context, principal, requestID string) (facade4eventius.AttendanceCommandBinding, error)
	GetEvent(context.Context, facade4eventius.CompetiosEventKey) (attendanceEventRecord, error)
	GetEventByID(context.Context, facade4eventius.AttendanceEventID) (attendanceEventRecord, error)
	GetInvitation(context.Context, facade4eventius.AttendanceEventID, attendanceInviteeTuple) (attendanceInvitationRecord, error)
	GetInvitationByID(context.Context, facade4eventius.AttendanceInvitationID) (attendanceInvitationRecord, error)
}

// attendanceMutation runs inside the repository's single readwrite transaction
// and returns the safe projection the command binding records. It must issue
// every read before its first write: the durable store mirrors Firestore's
// no-reads-after-writes rule.
type attendanceMutation func(context.Context, attendanceTx) (facade4eventius.AttendanceStatusProjection, error)

// attendanceTx exposes the bridge primitives a command may touch. It
// deliberately cannot reach the invitation, link, or RSVP stores: nesting one
// of their transactions inside this one would deadlock the durable store.
type attendanceTx interface {
	GetEvent(context.Context, facade4eventius.CompetiosEventKey) (attendanceEventRecord, bool, error)
	GetEventByID(context.Context, facade4eventius.AttendanceEventID) (attendanceEventRecord, bool, error)
	PutEvent(context.Context, attendanceEventRecord) error
	GetInvitation(context.Context, facade4eventius.AttendanceEventID, attendanceInviteeTuple) (attendanceInvitationRecord, bool, error)
	GetInvitationByID(context.Context, facade4eventius.AttendanceInvitationID) (attendanceInvitationRecord, bool, error)
	PutInvitation(context.Context, attendanceInvitationRecord) error
}

// attendanceInviteeTuple is the complete opaque identity of exactly one invitee
// lifecycle and is the invitation uniqueness key. A registration alone names
// zero or many invitees, so it can never select one.
type attendanceInviteeTuple struct {
	CompetiosTournamentKey          facade4eventius.CompetiosTournamentKey
	CompetiosCompetitionKey         facade4eventius.CompetiosCompetitionKey
	CompetiosEntryKey               facade4eventius.CompetiosEntryKey
	CompetiosRegistrationKey        facade4eventius.CompetiosRegistrationKey
	CompetiosInviteeKey             facade4eventius.CompetiosInviteeKey
	CompetiosEntryLifecycleRevision facade4eventius.CompetiosEntryLifecycleRevision
}

type attendanceEventRecord struct {
	CompetiosEventKey facade4eventius.CompetiosEventKey
	AttendanceEventID facade4eventius.AttendanceEventID
	CalendarEvent     facade4eventius.CalendarEventRef
	Cancelled         bool
	CancelledReason   string
}

type attendanceInvitationRecord struct {
	AttendanceEventID facade4eventius.AttendanceEventID
	Invitee           attendanceInviteeTuple
	InvitationID      facade4eventius.AttendanceInvitationID
	Responder         facade4eventius.AttendanceResponderRef
	Revoked           bool
	RevokedReason     string
}

type attendanceEventDBO struct {
	CompetiosEventKey string `json:"competiosEventKey"`
	SpaceID           string `json:"spaceID"`
	HappeningID       string `json:"happeningID"`
	Cancelled         bool   `json:"cancelled,omitempty"`
	CancelledReason   string `json:"cancelledReason,omitempty"`
}

type attendanceInvitationDBO struct {
	AttendanceEventID               string `json:"attendanceEventID"`
	CompetiosTournamentKey          string `json:"competiosTournamentKey"`
	CompetiosCompetitionKey         string `json:"competiosCompetitionKey"`
	CompetiosEntryKey               string `json:"competiosEntryKey"`
	CompetiosRegistrationKey        string `json:"competiosRegistrationKey"`
	CompetiosInviteeKey             string `json:"competiosInviteeKey"`
	CompetiosEntryLifecycleRevision string `json:"competiosEntryLifecycleRevision"`
	InvitationID                    string `json:"invitationID"`
	ResponderKind                   string `json:"responderKind"`
	ResponderAccountID              string `json:"responderAccountID"`
	Revoked                         bool   `json:"revoked,omitempty"`
	RevokedReason                   string `json:"revokedReason,omitempty"`
}

func (d attendanceEventDBO) toRecord() attendanceEventRecord {
	return attendanceEventRecord{CompetiosEventKey: facade4eventius.CompetiosEventKey(d.CompetiosEventKey), AttendanceEventID: facade4eventius.AttendanceEventID(d.HappeningID), CalendarEvent: facade4eventius.CalendarEventRef{SpaceID: d.SpaceID, HappeningID: d.HappeningID}, Cancelled: d.Cancelled, CancelledReason: d.CancelledReason}
}

func eventDBOFromRecord(value attendanceEventRecord) attendanceEventDBO {
	return attendanceEventDBO{CompetiosEventKey: string(value.CompetiosEventKey), SpaceID: value.CalendarEvent.SpaceID, HappeningID: value.CalendarEvent.HappeningID, Cancelled: value.Cancelled, CancelledReason: value.CancelledReason}
}

func (d attendanceInvitationDBO) toRecord() attendanceInvitationRecord {
	return attendanceInvitationRecord{
		AttendanceEventID: facade4eventius.AttendanceEventID(d.AttendanceEventID),
		Invitee: attendanceInviteeTuple{
			CompetiosTournamentKey:          facade4eventius.CompetiosTournamentKey(d.CompetiosTournamentKey),
			CompetiosCompetitionKey:         facade4eventius.CompetiosCompetitionKey(d.CompetiosCompetitionKey),
			CompetiosEntryKey:               facade4eventius.CompetiosEntryKey(d.CompetiosEntryKey),
			CompetiosRegistrationKey:        facade4eventius.CompetiosRegistrationKey(d.CompetiosRegistrationKey),
			CompetiosInviteeKey:             facade4eventius.CompetiosInviteeKey(d.CompetiosInviteeKey),
			CompetiosEntryLifecycleRevision: facade4eventius.CompetiosEntryLifecycleRevision(d.CompetiosEntryLifecycleRevision),
		},
		InvitationID:  facade4eventius.AttendanceInvitationID(d.InvitationID),
		Responder:     facade4eventius.AttendanceResponderRef{Kind: facade4eventius.AttendanceResponderKind(d.ResponderKind), AccountID: d.ResponderAccountID},
		Revoked:       d.Revoked,
		RevokedReason: d.RevokedReason,
	}
}

func invitationDBOFromRecord(value attendanceInvitationRecord) attendanceInvitationDBO {
	return attendanceInvitationDBO{
		AttendanceEventID:               string(value.AttendanceEventID),
		CompetiosTournamentKey:          string(value.Invitee.CompetiosTournamentKey),
		CompetiosCompetitionKey:         string(value.Invitee.CompetiosCompetitionKey),
		CompetiosEntryKey:               string(value.Invitee.CompetiosEntryKey),
		CompetiosRegistrationKey:        string(value.Invitee.CompetiosRegistrationKey),
		CompetiosInviteeKey:             string(value.Invitee.CompetiosInviteeKey),
		CompetiosEntryLifecycleRevision: string(value.Invitee.CompetiosEntryLifecycleRevision),
		InvitationID:                    string(value.InvitationID),
		ResponderKind:                   string(value.Responder.Kind),
		ResponderAccountID:              value.Responder.AccountID,
		Revoked:                         value.Revoked,
		RevokedReason:                   value.RevokedReason,
	}
}

func attendanceHash(parts ...string) string {
	h := sha256.New()
	for _, part := range parts {
		_, _ = h.Write([]byte{0})
		_, _ = h.Write([]byte(part))
	}
	return hex.EncodeToString(h.Sum(nil))
}

func attendanceEventKey(value facade4eventius.CompetiosEventKey) *record.Key {
	return record.NewKeyWithID(competiosAttendanceEventsCollection, attendanceHash(string(value)))
}

func attendanceEventIDKey(value facade4eventius.AttendanceEventID) *record.Key {
	return record.NewKeyWithID(competiosAttendanceEventsCollection, "h-"+attendanceHash(string(value)))
}

func attendanceInvitationKey(eventID facade4eventius.AttendanceEventID, invitee attendanceInviteeTuple) *record.Key {
	return record.NewKeyWithID(competiosAttendanceInvitationsCollection, attendanceHash(
		string(eventID),
		string(invitee.CompetiosTournamentKey),
		string(invitee.CompetiosCompetitionKey),
		string(invitee.CompetiosEntryKey),
		string(invitee.CompetiosRegistrationKey),
		string(invitee.CompetiosInviteeKey),
		string(invitee.CompetiosEntryLifecycleRevision),
	))
}

func attendanceInvitationIDKey(invitationID facade4eventius.AttendanceInvitationID) *record.Key {
	return record.NewKeyWithID(competiosAttendanceInvitationsCollection, "i-"+attendanceHash(string(invitationID)))
}

func attendanceCommandKey(principal, requestID string) *record.Key {
	return record.NewKeyWithID(competiosAttendanceCommandsCollection, attendanceHash(principal, requestID))
}

type dalgoCompetiosAttendanceRepository struct{ db dal.DB }

// NewDalgoCompetiosAttendanceRepository persists the bridge via dalgo. It is
// safe for a Firestore production DB and is used unchanged with dalgo2memory
// in the repository conformance tests.
func NewDalgoCompetiosAttendanceRepository(db dal.DB) CompetiosAttendanceRepository {
	return &dalgoCompetiosAttendanceRepository{db: db}
}

func (s *dalgoCompetiosAttendanceRepository) RunCommand(ctx context.Context, principal, requestID string, operation facade4eventius.AttendanceCommandOperation, fingerprint facade4eventius.AttendanceCommandPayloadFingerprint, mutate attendanceMutation) (facade4eventius.AttendanceStatusProjection, error) {
	var result facade4eventius.AttendanceStatusProjection
	err := s.db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		var binding facade4eventius.AttendanceCommandBinding
		bound := record.NewRecordWithData(attendanceCommandKey(principal, requestID), &binding)
		if err := tx.Get(ctx, bound); err != nil && !record.IsNotFound(err) {
			return fmt.Errorf("read attendance command binding: %w", err)
		}
		if bound.Exists() {
			replayed, err := facade4eventius.ResolveAttendanceCommandReplay(binding, principal, requestID, operation, fingerprint)
			if err != nil {
				return err
			}
			result = replayed
			return nil
		}
		projection, err := mutate(ctx, attendanceDalgoTx{tx: tx})
		if err != nil {
			return err
		}
		next, err := facade4eventius.NewAttendanceCommandBinding(principal, requestID, operation, fingerprint, projection)
		if err != nil {
			return err
		}
		if err := tx.Set(ctx, record.NewRecordWithData(attendanceCommandKey(principal, requestID), &next)); err != nil {
			return fmt.Errorf("persist attendance command binding: %w", err)
		}
		result = projection
		return nil
	})
	if err != nil {
		return facade4eventius.AttendanceStatusProjection{}, err
	}
	return result, nil
}

func (s *dalgoCompetiosAttendanceRepository) GetCommandBinding(ctx context.Context, principal, requestID string) (facade4eventius.AttendanceCommandBinding, error) {
	var binding facade4eventius.AttendanceCommandBinding
	err := s.db.RunReadonlyTransaction(ctx, func(ctx context.Context, tx dal.ReadTransaction) error {
		rec := record.NewRecordWithData(attendanceCommandKey(principal, requestID), &binding)
		if err := tx.Get(ctx, rec); err != nil && !record.IsNotFound(err) {
			return fmt.Errorf("read attendance command binding: %w", err)
		}
		if !rec.Exists() {
			return ErrAttendanceNotFound
		}
		return nil
	})
	if err != nil {
		return facade4eventius.AttendanceCommandBinding{}, err
	}
	return binding, nil
}

func (s *dalgoCompetiosAttendanceRepository) GetEvent(ctx context.Context, key facade4eventius.CompetiosEventKey) (attendanceEventRecord, error) {
	return s.getEvent(ctx, attendanceEventKey(key))
}

func (s *dalgoCompetiosAttendanceRepository) GetEventByID(ctx context.Context, id facade4eventius.AttendanceEventID) (attendanceEventRecord, error) {
	return s.getEvent(ctx, attendanceEventIDKey(id))
}

func (s *dalgoCompetiosAttendanceRepository) getEvent(ctx context.Context, key *record.Key) (attendanceEventRecord, error) {
	var dbo attendanceEventDBO
	err := s.db.RunReadonlyTransaction(ctx, func(ctx context.Context, tx dal.ReadTransaction) error {
		rec := record.NewRecordWithData(key, &dbo)
		if err := tx.Get(ctx, rec); err != nil && !record.IsNotFound(err) {
			return fmt.Errorf("read attendance event: %w", err)
		}
		if !rec.Exists() {
			return ErrAttendanceNotFound
		}
		return nil
	})
	if err != nil {
		return attendanceEventRecord{}, err
	}
	return dbo.toRecord(), nil
}

func (s *dalgoCompetiosAttendanceRepository) GetInvitation(ctx context.Context, eventID facade4eventius.AttendanceEventID, invitee attendanceInviteeTuple) (attendanceInvitationRecord, error) {
	return s.getInvitation(ctx, attendanceInvitationKey(eventID, invitee))
}

func (s *dalgoCompetiosAttendanceRepository) GetInvitationByID(ctx context.Context, id facade4eventius.AttendanceInvitationID) (attendanceInvitationRecord, error) {
	return s.getInvitation(ctx, attendanceInvitationIDKey(id))
}

func (s *dalgoCompetiosAttendanceRepository) getInvitation(ctx context.Context, key *record.Key) (attendanceInvitationRecord, error) {
	var dbo attendanceInvitationDBO
	err := s.db.RunReadonlyTransaction(ctx, func(ctx context.Context, tx dal.ReadTransaction) error {
		rec := record.NewRecordWithData(key, &dbo)
		if err := tx.Get(ctx, rec); err != nil && !record.IsNotFound(err) {
			return fmt.Errorf("read attendance invitation: %w", err)
		}
		if !rec.Exists() {
			return ErrAttendanceNotFound
		}
		return nil
	})
	if err != nil {
		return attendanceInvitationRecord{}, err
	}
	return dbo.toRecord(), nil
}

// attendanceDalgoTx is the transaction-scoped bridge view handed to a command
// mutation. Both key variants of a record are written together so the external
// lookup and the Eventius-id lookup can never disagree.
type attendanceDalgoTx struct{ tx dal.ReadwriteTransaction }

func (s attendanceDalgoTx) GetEvent(ctx context.Context, key facade4eventius.CompetiosEventKey) (attendanceEventRecord, bool, error) {
	return s.getEvent(ctx, attendanceEventKey(key))
}

func (s attendanceDalgoTx) GetEventByID(ctx context.Context, id facade4eventius.AttendanceEventID) (attendanceEventRecord, bool, error) {
	return s.getEvent(ctx, attendanceEventIDKey(id))
}

func (s attendanceDalgoTx) getEvent(ctx context.Context, key *record.Key) (attendanceEventRecord, bool, error) {
	var dbo attendanceEventDBO
	rec := record.NewRecordWithData(key, &dbo)
	if err := s.tx.Get(ctx, rec); err != nil && !record.IsNotFound(err) {
		return attendanceEventRecord{}, false, fmt.Errorf("read attendance event: %w", err)
	}
	if !rec.Exists() {
		return attendanceEventRecord{}, false, nil
	}
	return dbo.toRecord(), true, nil
}

func (s attendanceDalgoTx) PutEvent(ctx context.Context, value attendanceEventRecord) error {
	out := eventDBOFromRecord(value)
	if err := s.tx.Set(ctx, record.NewRecordWithData(attendanceEventKey(value.CompetiosEventKey), &out)); err != nil {
		return fmt.Errorf("persist attendance event: %w", err)
	}
	if err := s.tx.Set(ctx, record.NewRecordWithData(attendanceEventIDKey(value.AttendanceEventID), &out)); err != nil {
		return fmt.Errorf("persist attendance happening index: %w", err)
	}
	return nil
}

func (s attendanceDalgoTx) GetInvitation(ctx context.Context, eventID facade4eventius.AttendanceEventID, invitee attendanceInviteeTuple) (attendanceInvitationRecord, bool, error) {
	return s.getInvitation(ctx, attendanceInvitationKey(eventID, invitee))
}

func (s attendanceDalgoTx) GetInvitationByID(ctx context.Context, id facade4eventius.AttendanceInvitationID) (attendanceInvitationRecord, bool, error) {
	return s.getInvitation(ctx, attendanceInvitationIDKey(id))
}

func (s attendanceDalgoTx) getInvitation(ctx context.Context, key *record.Key) (attendanceInvitationRecord, bool, error) {
	var dbo attendanceInvitationDBO
	rec := record.NewRecordWithData(key, &dbo)
	if err := s.tx.Get(ctx, rec); err != nil && !record.IsNotFound(err) {
		return attendanceInvitationRecord{}, false, fmt.Errorf("read attendance invitation: %w", err)
	}
	if !rec.Exists() {
		return attendanceInvitationRecord{}, false, nil
	}
	return dbo.toRecord(), true, nil
}

func (s attendanceDalgoTx) PutInvitation(ctx context.Context, value attendanceInvitationRecord) error {
	out := invitationDBOFromRecord(value)
	if err := s.tx.Set(ctx, record.NewRecordWithData(attendanceInvitationKey(value.AttendanceEventID, value.Invitee), &out)); err != nil {
		return fmt.Errorf("persist attendance invitation: %w", err)
	}
	if err := s.tx.Set(ctx, record.NewRecordWithData(attendanceInvitationIDKey(value.InvitationID), &out)); err != nil {
		return fmt.Errorf("persist attendance invitation id index: %w", err)
	}
	return nil
}

var (
	_ CompetiosAttendanceRepository = (*dalgoCompetiosAttendanceRepository)(nil)
	_ attendanceTx                  = attendanceDalgoTx{}
)
