package eventus

import (
	"context"
	"fmt"
	"time"

	"github.com/dal-go/dalgo/dal"
)

// eventDBO is the persisted representation of an Event. It is distinct from the
// API wire shape (Event) so it can store host/audit fields like createdBy that
// are not serialised to API responses.
type eventDBO struct {
	Title       string    `json:"title"`
	Start       time.Time `json:"start"`
	Location    string    `json:"location"`
	Description string    `json:"description,omitempty"`
	Status      Status    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
	CreatedBy   string    `json:"createdBy"`
}

func toDBO(e Event) eventDBO {
	return eventDBO{
		Title:       e.Title,
		Start:       e.Start,
		Location:    e.Location,
		Description: e.Description,
		Status:      e.Status,
		CreatedAt:   e.CreatedAt,
		UpdatedAt:   e.UpdatedAt,
		CreatedBy:   e.CreatedBy,
	}
}

func (d eventDBO) toEvent(spaceID, eventID string) Event {
	return Event{
		ID:          eventID,
		SpaceID:     spaceID,
		Title:       d.Title,
		Start:       d.Start,
		Location:    d.Location,
		Description: d.Description,
		Status:      d.Status,
		CreatedAt:   d.CreatedAt,
		UpdatedAt:   d.UpdatedAt,
		CreatedBy:   d.CreatedBy,
	}
}

// Sneat space-module key convention (mirrors
// sneat-core-modules/spaceus/dbo4spaceus): an item of a space module lives at
//
//	spaces/{spaceID} -> ext/{moduleID} -> {collection}/{itemID}
//
// For eventus that is spaces/{spaceID}/ext/eventus/events/{eventID}.
const (
	spacesCollection = "spaces"
	extCollection    = "ext"
	moduleID         = "eventus"
	eventsCollection = "events"
)

// eventKey builds the dalgo key for an event at
// /spaces/{spaceID}/ext/eventus/events/{eventID}.
func eventKey(spaceID, eventID string) *dal.Key {
	spaceKey := dal.NewKeyWithID(spacesCollection, spaceID)
	moduleKey := dal.NewKeyWithParentAndID(spaceKey, extCollection, moduleID)
	return dal.NewKeyWithParentAndID(moduleKey, eventsCollection, eventID)
}

// dalgoStore is an EventStore backed by a dalgo dal.DB. Tests use dalgo's
// in-memory database (dalgo2memory); production wires a Firestore DB.
type dalgoStore struct {
	db dal.DB
}

// NewDalgoStore returns an EventStore backed by the given dalgo database.
func NewDalgoStore(db dal.DB) EventStore {
	return &dalgoStore{db: db}
}

func (s *dalgoStore) Create(ctx context.Context, e Event) error {
	return s.set(ctx, e, "failed to persist event")
}

func (s *dalgoStore) Update(ctx context.Context, e Event) error {
	return s.set(ctx, e, "failed to update event")
}

func (s *dalgoStore) set(ctx context.Context, e Event, msg string) error {
	dbo := toDBO(e)
	return s.db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		rec := dal.NewRecordWithData(eventKey(e.SpaceID, e.ID), &dbo)
		if err := tx.Set(ctx, rec); err != nil {
			return fmt.Errorf("%s: %w", msg, err)
		}
		return nil
	})
}

func (s *dalgoStore) Get(ctx context.Context, spaceID, eventID string) (Event, error) {
	var dbo eventDBO
	err := s.db.RunReadonlyTransaction(ctx, func(ctx context.Context, tx dal.ReadTransaction) error {
		rec := dal.NewRecordWithData(eventKey(spaceID, eventID), &dbo)
		if err := tx.Get(ctx, rec); err != nil {
			if dal.IsNotFound(err) {
				return ErrNotFound
			}
			return fmt.Errorf("failed to read event: %w", err)
		}
		if !rec.Exists() {
			return ErrNotFound
		}
		return nil
	})
	if err != nil {
		return Event{}, err
	}
	return dbo.toEvent(spaceID, eventID), nil
}
