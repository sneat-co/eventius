package eventius

import (
	"context"
	"fmt"
	"reflect"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
)

// attentionCollection is the child collection of the space module holding
// attention items: /spaces/{spaceID}/ext/eventius/attention/{itemID}.
const attentionCollection = "attention"

// attentionDBO is the persisted representation of an AttentionItem.
// SpaceID and EventID are denormalised for in-memory query filtering.
type attentionDBO struct {
	ID         string        `json:"id"`
	SpaceID    string        `json:"spaceID"`
	EventID    string        `json:"eventID"`
	Kind       AttentionKind `json:"kind"`
	Detail     string        `json:"detail,omitempty"`
	At         time.Time     `json:"at"`
	ResolvedAt *time.Time    `json:"resolvedAt,omitempty"`
	Resolved   bool          `json:"resolved"`
}

func toAttentionDBO(item AttentionItem) attentionDBO {
	resolved := item.ResolvedAt != nil
	return attentionDBO{
		ID:         item.ID,
		SpaceID:    item.SpaceID,
		EventID:    item.EventID,
		Kind:       item.Kind,
		Detail:     item.Detail,
		At:         item.At,
		ResolvedAt: item.ResolvedAt,
		Resolved:   resolved,
	}
}

func (d attentionDBO) toItem() AttentionItem {
	return AttentionItem{
		ID:         d.ID,
		SpaceID:    d.SpaceID,
		EventID:    d.EventID,
		Kind:       d.Kind,
		Detail:     d.Detail,
		At:         d.At,
		ResolvedAt: d.ResolvedAt,
	}
}

// attentionKey builds the dalgo key for an attention item at
// /spaces/{spaceID}/ext/eventius/attention/{itemID}.
func attentionKey(spaceID, itemID string) *record.Key {
	spaceKey := record.NewKeyWithID(spacesCollection, spaceID)
	moduleKey := record.NewKeyWithParentAndID(spaceKey, extCollection, moduleID)
	return record.NewKeyWithParentAndID(moduleKey, attentionCollection, itemID)
}

// attentionCollectionRef is the dalgo collection ref for a space's attention items.
func attentionCollectionRef(spaceID string) dal.CollectionRef {
	spaceKey := record.NewKeyWithID(spacesCollection, spaceID)
	moduleKey := record.NewKeyWithParentAndID(spaceKey, extCollection, moduleID)
	return dal.NewCollectionRef(attentionCollection, "", moduleKey)
}

// dalgoAttentionStore is an AttentionStore backed by a dalgo dal.DB.
type dalgoAttentionStore struct {
	db dal.DB
}

// NewDalgoAttentionStore returns an AttentionStore backed by the given dalgo database.
func NewDalgoAttentionStore(db dal.DB) AttentionStore {
	return &dalgoAttentionStore{db: db}
}

func (s *dalgoAttentionStore) CreateAttention(ctx context.Context, item AttentionItem) error {
	dbo := toAttentionDBO(item)
	return s.db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		rec := record.NewRecordWithData(attentionKey(item.SpaceID, item.ID), &dbo)
		if err := tx.Set(ctx, rec); err != nil {
			return fmt.Errorf("failed to persist attention item: %w", err)
		}
		return nil
	})
}

func (s *dalgoAttentionStore) ResolveAttention(ctx context.Context, spaceID, eventID string, kind AttentionKind, resolvedAt time.Time) error {
	// List all items for the space and resolve matching open ones.
	items, err := s.listAll(ctx, spaceID)
	if err != nil {
		return err
	}
	for _, item := range items {
		if item.EventID == eventID && item.Kind == kind && item.ResolvedAt == nil {
			t := resolvedAt
			item.ResolvedAt = &t
			dbo := toAttentionDBO(item)
			if err := s.db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
				rec := record.NewRecordWithData(attentionKey(spaceID, item.ID), &dbo)
				return tx.Set(ctx, rec)
			}); err != nil {
				return fmt.Errorf("failed to resolve attention item %s: %w", item.ID, err)
			}
		}
	}
	return nil
}

func (s *dalgoAttentionStore) ListByEvent(ctx context.Context, spaceID, eventID string) ([]AttentionItem, error) {
	all, err := s.listAll(ctx, spaceID)
	if err != nil {
		return nil, err
	}
	var result []AttentionItem
	for _, item := range all {
		if item.EventID == eventID {
			result = append(result, item)
		}
	}
	return result, nil
}

func (s *dalgoAttentionStore) ListOpenBySpace(ctx context.Context, spaceID string) ([]AttentionItem, error) {
	all, err := s.listAll(ctx, spaceID)
	if err != nil {
		return nil, err
	}
	var result []AttentionItem
	for _, item := range all {
		if item.ResolvedAt == nil {
			result = append(result, item)
		}
	}
	return result, nil
}

func (s *dalgoAttentionStore) listAll(ctx context.Context, spaceID string) ([]AttentionItem, error) {
	q := dal.From(attentionCollectionRef(spaceID)).NewQuery().
		WhereField("spaceID", dal.Equal, spaceID).
		SelectIntoRecord(func() record.Record {
			return record.NewRecordWithIncompleteKey(attentionCollection, reflect.String, new(attentionDBO))
		})

	records, err := dal.ExecuteQueryAndReadAllToRecords(ctx, q, s.db)
	if err != nil {
		return nil, fmt.Errorf("failed to list attention items: %w", err)
	}
	items := make([]AttentionItem, 0, len(records))
	for _, rec := range records {
		dbo := rec.Data().(*attentionDBO)
		items = append(items, dbo.toItem())
	}
	return items, nil
}
