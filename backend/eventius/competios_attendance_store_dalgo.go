package eventius

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/ext-eventius/backend/facade4eventius"
)

const (
	competiosAttendanceEventsCollection      = "competiosAttendanceEvents"
	competiosAttendanceInvitationsCollection = "competiosAttendanceInvitations"
)

// CompetiosAttendanceRepository is the private, durable correlation store.
// It contains only typed opaque identities and lifecycle state; RSVP content,
// links, contact data, and payment data live elsewhere (or not at all).
type CompetiosAttendanceRepository interface {
	EnsureEvent(context.Context, attendanceEventRecord) (attendanceEventRecord, error)
	GetEvent(context.Context, facade4eventius.CompetiosEventKey) (attendanceEventRecord, error)
	GetEventByID(context.Context, facade4eventius.AttendanceEventID) (attendanceEventRecord, error)
	CancelEvent(context.Context, facade4eventius.AttendanceEventID) (attendanceEventRecord, error)
	EnsureInvitation(context.Context, attendanceInvitationRecord) (attendanceInvitationRecord, error)
	GetInvitation(context.Context, facade4eventius.AttendanceEventID, facade4eventius.CompetiosRegistrationKey) (attendanceInvitationRecord, error)
	GetInvitationByID(context.Context, facade4eventius.AttendanceInvitationID) (attendanceInvitationRecord, error)
	RevokeInvitation(context.Context, facade4eventius.AttendanceInvitationID) (attendanceInvitationRecord, error)
}

type attendanceEventRecord struct {
	CompetiosEventKey facade4eventius.CompetiosEventKey
	AttendanceEventID facade4eventius.AttendanceEventID
	CalendarEvent     facade4eventius.CalendarEventRef
	Cancelled         bool
}

type attendanceInvitationRecord struct {
	AttendanceEventID        facade4eventius.AttendanceEventID
	CompetiosRegistrationKey facade4eventius.CompetiosRegistrationKey
	CompetiosTournamentKey   facade4eventius.CompetiosTournamentKey
	CompetiosCompetitionKey  facade4eventius.CompetiosCompetitionKey
	CompetiosEntryKey        facade4eventius.CompetiosEntryKey
	InvitationID             facade4eventius.AttendanceInvitationID
	Responder                facade4eventius.AttendanceResponderRef
	Revoked                  bool
}

type attendanceEventDBO struct {
	CompetiosEventKey string `json:"competiosEventKey"`
	SpaceID           string `json:"spaceID"`
	HappeningID       string `json:"happeningID"`
	Cancelled         bool   `json:"cancelled,omitempty"`
}

type attendanceInvitationDBO struct {
	AttendanceEventID        string `json:"attendanceEventID"`
	CompetiosRegistrationKey string `json:"competiosRegistrationKey"`
	CompetiosTournamentKey   string `json:"competiosTournamentKey"`
	CompetiosCompetitionKey  string `json:"competiosCompetitionKey"`
	CompetiosEntryKey        string `json:"competiosEntryKey"`
	InvitationID             string `json:"invitationID"`
	ResponderKind            string `json:"responderKind"`
	ResponderAccountID       string `json:"responderAccountID"`
	Revoked                  bool   `json:"revoked,omitempty"`
}

func (d attendanceEventDBO) toRecord() attendanceEventRecord {
	return attendanceEventRecord{CompetiosEventKey: facade4eventius.CompetiosEventKey(d.CompetiosEventKey), AttendanceEventID: facade4eventius.AttendanceEventID(d.HappeningID), CalendarEvent: facade4eventius.CalendarEventRef{SpaceID: d.SpaceID, HappeningID: d.HappeningID}, Cancelled: d.Cancelled}
}

func eventDBOFromRecord(value attendanceEventRecord) attendanceEventDBO {
	return attendanceEventDBO{CompetiosEventKey: string(value.CompetiosEventKey), SpaceID: value.CalendarEvent.SpaceID, HappeningID: value.CalendarEvent.HappeningID, Cancelled: value.Cancelled}
}

func (d attendanceInvitationDBO) toRecord() attendanceInvitationRecord {
	return attendanceInvitationRecord{AttendanceEventID: facade4eventius.AttendanceEventID(d.AttendanceEventID), CompetiosRegistrationKey: facade4eventius.CompetiosRegistrationKey(d.CompetiosRegistrationKey), CompetiosTournamentKey: facade4eventius.CompetiosTournamentKey(d.CompetiosTournamentKey), CompetiosCompetitionKey: facade4eventius.CompetiosCompetitionKey(d.CompetiosCompetitionKey), CompetiosEntryKey: facade4eventius.CompetiosEntryKey(d.CompetiosEntryKey), InvitationID: facade4eventius.AttendanceInvitationID(d.InvitationID), Responder: facade4eventius.AttendanceResponderRef{Kind: facade4eventius.AttendanceResponderKind(d.ResponderKind), AccountID: d.ResponderAccountID}, Revoked: d.Revoked}
}

func invitationDBOFromRecord(value attendanceInvitationRecord) attendanceInvitationDBO {
	return attendanceInvitationDBO{AttendanceEventID: string(value.AttendanceEventID), CompetiosRegistrationKey: string(value.CompetiosRegistrationKey), CompetiosTournamentKey: string(value.CompetiosTournamentKey), CompetiosCompetitionKey: string(value.CompetiosCompetitionKey), CompetiosEntryKey: string(value.CompetiosEntryKey), InvitationID: string(value.InvitationID), ResponderKind: string(value.Responder.Kind), ResponderAccountID: value.Responder.AccountID, Revoked: value.Revoked}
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

func attendanceInvitationKey(eventID facade4eventius.AttendanceEventID, registration facade4eventius.CompetiosRegistrationKey) *record.Key {
	return record.NewKeyWithID(competiosAttendanceInvitationsCollection, attendanceHash(string(eventID), string(registration)))
}

func attendanceInvitationIDKey(invitationID facade4eventius.AttendanceInvitationID) *record.Key {
	return record.NewKeyWithID(competiosAttendanceInvitationsCollection, "i-"+attendanceHash(string(invitationID)))
}

type dalgoCompetiosAttendanceRepository struct{ db dal.DB }

// NewDalgoCompetiosAttendanceRepository persists the bridge via dalgo. It is
// safe for a Firestore production DB and is used unchanged with dalgo2memory
// in the repository conformance tests.
func NewDalgoCompetiosAttendanceRepository(db dal.DB) CompetiosAttendanceRepository {
	return &dalgoCompetiosAttendanceRepository{db: db}
}

func (s *dalgoCompetiosAttendanceRepository) EnsureEvent(ctx context.Context, value attendanceEventRecord) (attendanceEventRecord, error) {
	var result attendanceEventRecord
	err := s.db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		var dbo attendanceEventDBO
		rec := record.NewRecordWithData(attendanceEventKey(value.CompetiosEventKey), &dbo)
		if err := tx.Get(ctx, rec); err != nil && !record.IsNotFound(err) {
			return fmt.Errorf("read attendance event: %w", err)
		}
		if rec.Exists() {
			result = dbo.toRecord()
			if result.CalendarEvent != value.CalendarEvent {
				return facade4eventius.ErrInvalidCompetiosAttendanceRequest
			}
			return nil
		}
		value.AttendanceEventID = facade4eventius.AttendanceEventID(value.CalendarEvent.HappeningID)
		other := record.NewRecordWithData(attendanceEventIDKey(value.AttendanceEventID), &attendanceEventDBO{})
		if err := tx.Get(ctx, other); err != nil && !record.IsNotFound(err) {
			return fmt.Errorf("read attendance happening index: %w", err)
		}
		if other.Exists() {
			return facade4eventius.ErrInvalidCompetiosAttendanceRequest
		}
		out := eventDBOFromRecord(value)
		if err := tx.Set(ctx, record.NewRecordWithData(attendanceEventKey(value.CompetiosEventKey), &out)); err != nil {
			return fmt.Errorf("persist attendance event: %w", err)
		}
		if err := tx.Set(ctx, record.NewRecordWithData(attendanceEventIDKey(value.AttendanceEventID), &out)); err != nil {
			return fmt.Errorf("persist attendance happening index: %w", err)
		}
		result = value
		return nil
	})
	return result, err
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

func (s *dalgoCompetiosAttendanceRepository) CancelEvent(ctx context.Context, id facade4eventius.AttendanceEventID) (attendanceEventRecord, error) {
	var result attendanceEventRecord
	err := s.db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		var dbo attendanceEventDBO
		idRecord := record.NewRecordWithData(attendanceEventIDKey(id), &dbo)
		if err := tx.Get(ctx, idRecord); err != nil && !record.IsNotFound(err) {
			return fmt.Errorf("read attendance event: %w", err)
		}
		if !idRecord.Exists() {
			return ErrAttendanceNotFound
		}
		result = dbo.toRecord()
		result.Cancelled = true
		out := eventDBOFromRecord(result)
		if err := tx.Set(ctx, record.NewRecordWithData(attendanceEventIDKey(id), &out)); err != nil {
			return err
		}
		if err := tx.Set(ctx, record.NewRecordWithData(attendanceEventKey(result.CompetiosEventKey), &out)); err != nil {
			return err
		}
		return nil
	})
	return result, err
}

func (s *dalgoCompetiosAttendanceRepository) EnsureInvitation(ctx context.Context, value attendanceInvitationRecord) (attendanceInvitationRecord, error) {
	var result attendanceInvitationRecord
	err := s.db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		var dbo attendanceInvitationDBO
		rec := record.NewRecordWithData(attendanceInvitationKey(value.AttendanceEventID, value.CompetiosRegistrationKey), &dbo)
		if err := tx.Get(ctx, rec); err != nil && !record.IsNotFound(err) {
			return fmt.Errorf("read attendance invitation: %w", err)
		}
		if rec.Exists() {
			result = dbo.toRecord()
			if result.CompetiosTournamentKey != value.CompetiosTournamentKey || result.CompetiosCompetitionKey != value.CompetiosCompetitionKey || result.CompetiosEntryKey != value.CompetiosEntryKey || result.Responder != value.Responder {
				return facade4eventius.ErrInvalidCompetiosAttendanceRequest
			}
			return nil
		}
		var byID attendanceInvitationDBO
		idRec := record.NewRecordWithData(attendanceInvitationIDKey(value.InvitationID), &byID)
		if err := tx.Get(ctx, idRec); err != nil && !record.IsNotFound(err) {
			return fmt.Errorf("read attendance invitation id index: %w", err)
		}
		if idRec.Exists() {
			return facade4eventius.ErrInvalidCompetiosAttendanceRequest
		}
		out := invitationDBOFromRecord(value)
		if err := tx.Set(ctx, record.NewRecordWithData(attendanceInvitationKey(value.AttendanceEventID, value.CompetiosRegistrationKey), &out)); err != nil {
			return fmt.Errorf("persist attendance invitation: %w", err)
		}
		if err := tx.Set(ctx, record.NewRecordWithData(attendanceInvitationIDKey(value.InvitationID), &out)); err != nil {
			return fmt.Errorf("persist attendance invitation id index: %w", err)
		}
		result = value
		return nil
	})
	return result, err
}

func (s *dalgoCompetiosAttendanceRepository) GetInvitation(ctx context.Context, eventID facade4eventius.AttendanceEventID, registration facade4eventius.CompetiosRegistrationKey) (attendanceInvitationRecord, error) {
	return s.getInvitation(ctx, attendanceInvitationKey(eventID, registration))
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

func (s *dalgoCompetiosAttendanceRepository) RevokeInvitation(ctx context.Context, id facade4eventius.AttendanceInvitationID) (attendanceInvitationRecord, error) {
	var result attendanceInvitationRecord
	err := s.db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		var dbo attendanceInvitationDBO
		idRec := record.NewRecordWithData(attendanceInvitationIDKey(id), &dbo)
		if err := tx.Get(ctx, idRec); err != nil && !record.IsNotFound(err) {
			return fmt.Errorf("read attendance invitation: %w", err)
		}
		if !idRec.Exists() {
			return ErrAttendanceNotFound
		}
		result = dbo.toRecord()
		result.Revoked = true
		out := invitationDBOFromRecord(result)
		if err := tx.Set(ctx, record.NewRecordWithData(attendanceInvitationIDKey(id), &out)); err != nil {
			return err
		}
		return tx.Set(ctx, record.NewRecordWithData(attendanceInvitationKey(result.AttendanceEventID, result.CompetiosRegistrationKey), &out))
	})
	return result, err
}

var _ CompetiosAttendanceRepository = (*dalgoCompetiosAttendanceRepository)(nil)
