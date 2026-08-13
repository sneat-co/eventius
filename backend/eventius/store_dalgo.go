package eventius

import (
	"context"
	"fmt"
	"reflect"
	"sort"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
)

// eventDBO is the persisted representation of an Event. It is distinct from the
// API wire shape (Event) so it can store host/audit fields like createdBy that
// are not serialised to API responses.
//
// SpaceID is denormalised onto the record so the list-by-space query can filter
// by the owning space (Firestore scopes sub-collection queries by the parent
// path; the in-memory adapter keys collections by name only, so this field
// keeps the two backends consistent — same rationale as invitationDBO).
type eventDBO struct {
	SpaceID         string    `json:"spaceID"`
	Title           string    `json:"title"`
	Start           time.Time `json:"start"`
	Location        string    `json:"location"`
	Description     string    `json:"description,omitempty"`
	Status          Status    `json:"status"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
	CreatedBy       string    `json:"createdBy"`
	Vertical        string    `json:"vertical,omitempty"`
	Label           string    `json:"label,omitempty"`
	MinParticipants int       `json:"minParticipants,omitempty"`
	// Capacity is the optional maximum confirmed yes-headcount (0=uncapped).
	// (feature: organiser-wedge/event-capacity)
	Capacity int `json:"capacity,omitempty"`
}

func toDBO(e Event) eventDBO {
	return eventDBO{
		SpaceID:         e.SpaceID,
		Title:           e.Title,
		Start:           e.Start,
		Location:        e.Location,
		Description:     e.Description,
		Status:          e.Status,
		CreatedAt:       e.CreatedAt,
		UpdatedAt:       e.UpdatedAt,
		CreatedBy:       e.CreatedBy,
		Vertical:        e.Vertical,
		Label:           e.Label,
		MinParticipants: e.MinParticipants,
		Capacity:        e.Capacity,
	}
}

func (d eventDBO) toEvent(spaceID, eventID string) Event {
	return Event{
		ID:              eventID,
		SpaceID:         spaceID,
		Title:           d.Title,
		Start:           d.Start,
		Location:        d.Location,
		Description:     d.Description,
		Status:          d.Status,
		CreatedAt:       d.CreatedAt,
		UpdatedAt:       d.UpdatedAt,
		CreatedBy:       d.CreatedBy,
		Vertical:        d.Vertical,
		Label:           d.Label,
		MinParticipants: d.MinParticipants,
		Capacity:        d.Capacity,
	}
}

// Sneat space-module key convention (mirrors
// sneat-core-modules/spaceus/dbo4spaceus): an item of a space module lives at
//
//	spaces/{spaceID} -> ext/{moduleID} -> {collection}/{itemID}
//
// For eventius that is spaces/{spaceID}/ext/eventius/events/{eventID}.
const (
	spacesCollection = "spaces"
	extCollection    = "ext"
	moduleID         = "eventius"
	eventsCollection = "events"
)

// eventKey builds the dalgo key for an event at
// /spaces/{spaceID}/ext/eventius/events/{eventID}.
func eventKey(spaceID, eventID string) *record.Key {
	spaceKey := record.NewKeyWithID(spacesCollection, spaceID)
	moduleKey := record.NewKeyWithParentAndID(spaceKey, extCollection, moduleID)
	return record.NewKeyWithParentAndID(moduleKey, eventsCollection, eventID)
}

// eventsCollectionRef is the dalgo collection ref for a space's events,
// parented at /spaces/{spaceID}/ext/eventius.
func eventsCollectionRef(spaceID string) dal.CollectionRef {
	spaceKey := record.NewKeyWithID(spacesCollection, spaceID)
	moduleKey := record.NewKeyWithParentAndID(spaceKey, extCollection, moduleID)
	return dal.NewCollectionRef(eventsCollection, "", moduleKey)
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
		rec := record.NewRecordWithData(eventKey(e.SpaceID, e.ID), &dbo)
		if err := tx.Set(ctx, rec); err != nil {
			return fmt.Errorf("%s: %w", msg, err)
		}
		return nil
	})
}

func (s *dalgoStore) Get(ctx context.Context, spaceID, eventID string) (Event, error) {
	var dbo eventDBO
	err := s.db.RunReadonlyTransaction(ctx, func(ctx context.Context, tx dal.ReadTransaction) error {
		rec := record.NewRecordWithData(eventKey(spaceID, eventID), &dbo)
		if err := tx.Get(ctx, rec); err != nil {
			if record.IsNotFound(err) {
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

func (s *dalgoStore) ListBySpace(ctx context.Context, spaceID string) ([]Event, error) {
	q := dal.From(eventsCollectionRef(spaceID)).NewQuery().
		WhereField("spaceID", dal.Equal, spaceID).
		SelectIntoRecord(func() record.Record {
			return record.NewRecordWithIncompleteKey(eventsCollection, reflect.String, new(eventDBO))
		})

	records, err := dal.ExecuteQueryAndReadAllToRecords(ctx, q, s.db)
	if err != nil {
		return nil, fmt.Errorf("failed to list events: %w", err)
	}
	events := make([]Event, 0, len(records))
	for _, rec := range records {
		id, _ := rec.Key().ID.(string)
		dbo := rec.Data().(*eventDBO)
		events = append(events, dbo.toEvent(spaceID, id))
	}
	// Order most-recent-first by start, deterministically.
	sort.Slice(events, func(i, j int) bool {
		return events[i].Start.After(events[j].Start)
	})
	return events, nil
}

// ListUpcoming returns events starting after now and within now+horizon,
// ordered by start ascending.
func (s *dalgoStore) ListUpcoming(ctx context.Context, spaceID string, now time.Time, horizon time.Duration) ([]Event, error) {
	all, err := s.ListBySpace(ctx, spaceID)
	if err != nil {
		return nil, err
	}
	cutoff := now.Add(horizon)
	upcoming := make([]Event, 0, len(all))
	for _, e := range all {
		if e.Start.After(now) && !e.Start.After(cutoff) {
			upcoming = append(upcoming, e)
		}
	}
	// Order start ascending (ListBySpace returns most-recent-first).
	sort.Slice(upcoming, func(i, j int) bool {
		return upcoming[i].Start.Before(upcoming[j].Start)
	})
	return upcoming, nil
}
