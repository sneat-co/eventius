package eventius

import (
	"context"
	"fmt"
	"reflect"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
)

// rsvpsCollection is the child collection of an event holding its RSVPs:
// /spaces/{spaceID}/ext/eventius/events/{eventID}/rsvps.
const rsvpsCollection = "rsvps"

// rsvpDBO is the persisted representation of an Rsvp. spaceID and eventID are
// denormalised onto the record so the list query can filter by the owning event
// (mirrors invitationDBO: Firestore scopes sub-collection queries by the parent
// path; the in-memory adapter keys collections by name only).
type rsvpDBO struct {
	SpaceID                  string     `json:"spaceID"`
	EventID                  string     `json:"eventID"`
	InvitationID             string     `json:"invitationID,omitempty"`
	SelfIdentifiedName       string     `json:"selfIdentifiedName,omitempty"`
	SelfIdentifiedFamilyName string     `json:"selfIdentifiedFamilyName,omitempty"`
	Status                   RsvpStatus `json:"status"`
	Adults                   int32      `json:"adults"`
	Children                 int32      `json:"children"`
	Dietary                  string     `json:"dietary,omitempty"`
	Comment                  string     `json:"comment,omitempty"`
	ViaAccount               bool       `json:"viaAccount"`
	SubmittedAt              time.Time  `json:"submittedAt"`
}

func toRsvpDBO(spaceID, eventID string, rsvp Rsvp) rsvpDBO {
	return rsvpDBO{
		SpaceID:                  spaceID,
		EventID:                  eventID,
		InvitationID:             rsvp.InvitationID,
		SelfIdentifiedName:       rsvp.SelfIdentifiedName,
		SelfIdentifiedFamilyName: rsvp.SelfIdentifiedFamilyName,
		Status:                   rsvp.Status,
		Adults:                   rsvp.Adults,
		Children:                 rsvp.Children,
		Dietary:                  rsvp.Dietary,
		Comment:                  rsvp.Comment,
		ViaAccount:               rsvp.ViaAccount,
		SubmittedAt:              rsvp.SubmittedAt,
	}
}

func (d rsvpDBO) toRsvp(id string) Rsvp {
	return Rsvp{
		ID:                       id,
		InvitationID:             d.InvitationID,
		SelfIdentifiedName:       d.SelfIdentifiedName,
		SelfIdentifiedFamilyName: d.SelfIdentifiedFamilyName,
		Status:                   d.Status,
		Adults:                   d.Adults,
		Children:                 d.Children,
		Dietary:                  d.Dietary,
		Comment:                  d.Comment,
		ViaAccount:               d.ViaAccount,
		SubmittedAt:              d.SubmittedAt,
	}
}

// rsvpsCollectionRef is the dalgo collection ref for an event's RSVPs, parented
// at /spaces/{spaceID}/ext/eventius/events/{eventID}.
func rsvpsCollectionRef(spaceID, eventID string) dal.CollectionRef {
	return dal.NewCollectionRef(rsvpsCollection, "", eventKey(spaceID, eventID))
}

// rsvpKey builds the dalgo key for one RSVP at
// /spaces/{spaceID}/ext/eventius/events/{eventID}/rsvps/{rsvpID}.
func rsvpKey(spaceID, eventID, rsvpID string) *record.Key {
	return record.NewKeyWithParentAndID(eventKey(spaceID, eventID), rsvpsCollection, rsvpID)
}

type dalgoRsvpStore struct {
	db dal.DB
}

// NewDalgoRsvpStore returns an RsvpStore backed by the given dalgo database.
func NewDalgoRsvpStore(db dal.DB) RsvpStore {
	return &dalgoRsvpStore{db: db}
}

func (s *dalgoRsvpStore) Create(ctx context.Context, spaceID, eventID string, rsvp Rsvp) error {
	dbo := toRsvpDBO(spaceID, eventID, rsvp)
	return s.db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		rec := record.NewRecordWithData(rsvpKey(spaceID, eventID, rsvp.ID), &dbo)
		if err := tx.Set(ctx, rec); err != nil {
			return fmt.Errorf("failed to persist rsvp: %w", err)
		}
		return nil
	})
}

func (s *dalgoRsvpStore) Get(ctx context.Context, spaceID, eventID, rsvpID string) (Rsvp, error) {
	var dbo rsvpDBO
	err := s.db.RunReadonlyTransaction(ctx, func(ctx context.Context, tx dal.ReadTransaction) error {
		rec := record.NewRecordWithData(rsvpKey(spaceID, eventID, rsvpID), &dbo)
		if err := tx.Get(ctx, rec); err != nil {
			if record.IsNotFound(err) {
				return ErrRsvpNotFound
			}
			return fmt.Errorf("failed to read rsvp: %w", err)
		}
		if !rec.Exists() {
			return ErrRsvpNotFound
		}
		return nil
	})
	if err != nil {
		return Rsvp{}, err
	}
	return dbo.toRsvp(rsvpID), nil
}

func (s *dalgoRsvpStore) Update(ctx context.Context, spaceID, eventID string, rsvp Rsvp) error {
	dbo := toRsvpDBO(spaceID, eventID, rsvp)
	return s.db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		// Confirm the RSVP exists before replacing it so an unknown id is reported
		// as ErrRsvpNotFound rather than silently created.
		existing := record.NewRecordWithData(rsvpKey(spaceID, eventID, rsvp.ID), &rsvpDBO{})
		if err := tx.Get(ctx, existing); err != nil {
			if record.IsNotFound(err) {
				return ErrRsvpNotFound
			}
			return fmt.Errorf("failed to read rsvp: %w", err)
		}
		if !existing.Exists() {
			return ErrRsvpNotFound
		}
		rec := record.NewRecordWithData(rsvpKey(spaceID, eventID, rsvp.ID), &dbo)
		if err := tx.Set(ctx, rec); err != nil {
			return fmt.Errorf("failed to persist rsvp: %w", err)
		}
		return nil
	})
}

func (s *dalgoRsvpStore) ListByEvent(ctx context.Context, spaceID, eventID string) ([]Rsvp, error) {
	q := dal.From(rsvpsCollectionRef(spaceID, eventID)).NewQuery().
		WhereField("spaceID", dal.Equal, spaceID).
		WhereField("eventID", dal.Equal, eventID).
		SelectIntoRecord(func() record.Record {
			return record.NewRecordWithIncompleteKey(rsvpsCollection, reflect.String, new(rsvpDBO))
		})

	records, err := dal.ExecuteQueryAndReadAllToRecords(ctx, q, s.db)
	if err != nil {
		return nil, fmt.Errorf("failed to list rsvps: %w", err)
	}
	rsvps := make([]Rsvp, 0, len(records))
	for _, rec := range records {
		id, _ := rec.Key().ID.(string)
		dbo := rec.Data().(*rsvpDBO)
		rsvps = append(rsvps, dbo.toRsvp(id))
	}
	return rsvps, nil
}
