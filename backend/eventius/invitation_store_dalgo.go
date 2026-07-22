package eventius

import (
	"context"
	"fmt"
	"reflect"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
)

// invitationsCollection is the child collection of an event holding its
// invitations: /spaces/{spaceID}/ext/eventius/events/{eventID}/invitations.
const invitationsCollection = "invitations"

// invitationDBO is the persisted representation of an Invitation. spaceID and
// eventID are denormalised onto the record so the list query can filter by the
// owning event (Firestore scopes sub-collection queries by the parent path; the
// in-memory adapter keys collections by name only, so these fields keep the two
// backends consistent).
type invitationDBO struct {
	SpaceID       string      `json:"spaceID"`
	EventID       string      `json:"eventID"`
	InviteeType   InviteeType `json:"inviteeType"`
	FamilySpaceID string      `json:"familySpaceID,omitempty"`
	ContactID     string      `json:"contactID,omitempty"`
	CreatedAt     time.Time   `json:"createdAt"`
}

func toInvitationDBO(spaceID, eventID string, inv Invitation) invitationDBO {
	return invitationDBO{
		SpaceID:       spaceID,
		EventID:       eventID,
		InviteeType:   inv.InviteeType,
		FamilySpaceID: inv.FamilySpaceID,
		ContactID:     inv.ContactID,
		CreatedAt:     inv.CreatedAt,
	}
}

func (d invitationDBO) toInvitation(id string) Invitation {
	return Invitation{
		ID:            id,
		InviteeType:   d.InviteeType,
		FamilySpaceID: d.FamilySpaceID,
		ContactID:     d.ContactID,
		CreatedAt:     d.CreatedAt,
	}
}

// invitationsCollectionRef is the dalgo collection ref for an event's
// invitations, parented at /spaces/{spaceID}/ext/eventius/events/{eventID}.
func invitationsCollectionRef(spaceID, eventID string) dal.CollectionRef {
	return dal.NewCollectionRef(invitationsCollection, "", eventKey(spaceID, eventID))
}

// invitationKey builds the dalgo key for one invitation at
// /spaces/{spaceID}/ext/eventius/events/{eventID}/invitations/{invitationID}.
func invitationKey(spaceID, eventID, invitationID string) *record.Key {
	return record.NewKeyWithParentAndID(eventKey(spaceID, eventID), invitationsCollection, invitationID)
}

type dalgoInvitationStore struct {
	db dal.DB
}

// NewDalgoInvitationStore returns an InvitationStore backed by the given dalgo
// database.
func NewDalgoInvitationStore(db dal.DB) InvitationStore {
	return &dalgoInvitationStore{db: db}
}

func (s *dalgoInvitationStore) Create(ctx context.Context, spaceID, eventID string, inv Invitation) error {
	dbo := toInvitationDBO(spaceID, eventID, inv)
	return s.db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		rec := record.NewRecordWithData(invitationKey(spaceID, eventID, inv.ID), &dbo)
		if err := tx.Set(ctx, rec); err != nil {
			return fmt.Errorf("failed to persist invitation: %w", err)
		}
		return nil
	})
}

func (s *dalgoInvitationStore) Get(ctx context.Context, spaceID, eventID, invitationID string) (Invitation, error) {
	var dbo invitationDBO
	err := s.db.RunReadonlyTransaction(ctx, func(ctx context.Context, tx dal.ReadTransaction) error {
		rec := record.NewRecordWithData(invitationKey(spaceID, eventID, invitationID), &dbo)
		if err := tx.Get(ctx, rec); err != nil {
			if record.IsNotFound(err) {
				return ErrInvitationNotFound
			}
			return fmt.Errorf("failed to read invitation: %w", err)
		}
		if !rec.Exists() {
			return ErrInvitationNotFound
		}
		return nil
	})
	if err != nil {
		return Invitation{}, err
	}
	return dbo.toInvitation(invitationID), nil
}

func (s *dalgoInvitationStore) ListByEvent(ctx context.Context, spaceID, eventID string) ([]Invitation, error) {
	q := dal.From(invitationsCollectionRef(spaceID, eventID)).NewQuery().
		WhereField("spaceID", dal.Equal, spaceID).
		WhereField("eventID", dal.Equal, eventID).
		SelectIntoRecord(func() record.Record {
			return record.NewRecordWithIncompleteKey(invitationsCollection, reflect.String, new(invitationDBO))
		})

	records, err := dal.ExecuteQueryAndReadAllToRecords(ctx, q, s.db)
	if err != nil {
		return nil, fmt.Errorf("failed to list invitations: %w", err)
	}
	invitations := make([]Invitation, 0, len(records))
	for _, rec := range records {
		id, _ := rec.Key().ID.(string)
		dbo := rec.Data().(*invitationDBO)
		invitations = append(invitations, dbo.toInvitation(id))
	}
	return invitations, nil
}
