package eventius

import (
	"context"
	"fmt"
	"reflect"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
)

// slotsCollection is the child collection of an event holding its bring-along
// slots: /spaces/{spaceID}/ext/eventius/events/{eventID}/slots.
const slotsCollection = "slots"

// slotDBO is the persisted representation of a BringAlongSlot. spaceID and
// eventID are denormalised onto the record so the list query can filter by the
// owning event (Firestore scopes sub-collection queries by the parent path; the
// in-memory adapter keys collections by name only, so these fields keep the two
// backends consistent).
type slotDBO struct {
	SpaceID   string        `json:"spaceID"`
	EventID   string        `json:"eventID"`
	Label     string        `json:"label"`
	Note      string        `json:"note,omitempty"`
	ClaimedBy *SlotClaimant `json:"claimedBy,omitempty"`
	CreatedAt time.Time     `json:"createdAt"`
}

func toSlotDBO(spaceID, eventID string, slot BringAlongSlot) slotDBO {
	return slotDBO{
		SpaceID:   spaceID,
		EventID:   eventID,
		Label:     slot.Label,
		Note:      slot.Note,
		ClaimedBy: slot.ClaimedBy,
		CreatedAt: slot.CreatedAt,
	}
}

func (d slotDBO) toSlot(id string) BringAlongSlot {
	return BringAlongSlot{
		ID:        id,
		Label:     d.Label,
		Note:      d.Note,
		ClaimedBy: d.ClaimedBy,
		CreatedAt: d.CreatedAt,
	}
}

// slotsCollectionRef is the dalgo collection ref for an event's slots, parented
// at /spaces/{spaceID}/ext/eventius/events/{eventID}.
func slotsCollectionRef(spaceID, eventID string) dal.CollectionRef {
	return dal.NewCollectionRef(slotsCollection, "", eventKey(spaceID, eventID))
}

// slotKey builds the dalgo key for one slot at
// /spaces/{spaceID}/ext/eventius/events/{eventID}/slots/{slotID}.
func slotKey(spaceID, eventID, slotID string) *record.Key {
	return record.NewKeyWithParentAndID(eventKey(spaceID, eventID), slotsCollection, slotID)
}

type dalgoSlotStore struct {
	db dal.DB
}

// NewDalgoSlotStore returns a SlotStore backed by the given dalgo database.
func NewDalgoSlotStore(db dal.DB) SlotStore {
	return &dalgoSlotStore{db: db}
}

func (s *dalgoSlotStore) Create(ctx context.Context, spaceID, eventID string, slot BringAlongSlot) error {
	dbo := toSlotDBO(spaceID, eventID, slot)
	return s.db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		rec := record.NewRecordWithData(slotKey(spaceID, eventID, slot.ID), &dbo)
		if err := tx.Set(ctx, rec); err != nil {
			return fmt.Errorf("failed to persist slot: %w", err)
		}
		return nil
	})
}

func (s *dalgoSlotStore) ListByEvent(ctx context.Context, spaceID, eventID string) ([]BringAlongSlot, error) {
	q := dal.From(slotsCollectionRef(spaceID, eventID)).NewQuery().
		WhereField("spaceID", dal.Equal, spaceID).
		WhereField("eventID", dal.Equal, eventID).
		SelectIntoRecord(func() record.Record {
			return record.NewRecordWithIncompleteKey(slotsCollection, reflect.String, new(slotDBO))
		})

	records, err := dal.ExecuteQueryAndReadAllToRecords(ctx, q, s.db)
	if err != nil {
		return nil, fmt.Errorf("failed to list slots: %w", err)
	}
	slots := make([]BringAlongSlot, 0, len(records))
	for _, rec := range records {
		id, _ := rec.Key().ID.(string)
		dbo := rec.Data().(*slotDBO)
		slots = append(slots, dbo.toSlot(id))
	}
	return slots, nil
}

// Claim reads the slot inside a single readwrite transaction and only writes the
// claimant if the slot is currently open. If it is already claimed it returns
// ErrAlreadyClaimed without writing, so two concurrent claims cannot both
// succeed.
func (s *dalgoSlotStore) Claim(ctx context.Context, spaceID, eventID, slotID string, claimant SlotClaimant) (BringAlongSlot, error) {
	var dbo slotDBO
	err := s.db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		rec := record.NewRecordWithData(slotKey(spaceID, eventID, slotID), &dbo)
		if err := tx.Get(ctx, rec); err != nil {
			if record.IsNotFound(err) {
				return ErrSlotNotFound
			}
			return fmt.Errorf("failed to read slot: %w", err)
		}
		if !rec.Exists() {
			return ErrSlotNotFound
		}
		if dbo.ClaimedBy != nil {
			return ErrAlreadyClaimed
		}
		c := claimant
		dbo.ClaimedBy = &c
		if err := tx.Set(ctx, rec); err != nil {
			return fmt.Errorf("failed to persist claim: %w", err)
		}
		return nil
	})
	if err != nil {
		return BringAlongSlot{}, err
	}
	return dbo.toSlot(slotID), nil
}

// Release reads the slot inside a single readwrite transaction and only clears
// the claimant if ref matches the current claimant. If the slot is open or
// claimed by a different ref it returns ErrNotClaimant without writing.
func (s *dalgoSlotStore) Release(ctx context.Context, spaceID, eventID, slotID, ref string) (BringAlongSlot, error) {
	var dbo slotDBO
	err := s.db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		rec := record.NewRecordWithData(slotKey(spaceID, eventID, slotID), &dbo)
		if err := tx.Get(ctx, rec); err != nil {
			if record.IsNotFound(err) {
				return ErrSlotNotFound
			}
			return fmt.Errorf("failed to read slot: %w", err)
		}
		if !rec.Exists() {
			return ErrSlotNotFound
		}
		if dbo.ClaimedBy == nil || dbo.ClaimedBy.Ref != ref {
			return ErrNotClaimant
		}
		dbo.ClaimedBy = nil
		if err := tx.Set(ctx, rec); err != nil {
			return fmt.Errorf("failed to persist release: %w", err)
		}
		return nil
	})
	if err != nil {
		return BringAlongSlot{}, err
	}
	return dbo.toSlot(slotID), nil
}
