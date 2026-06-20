package eventus

import (
	"context"
	"fmt"
	"time"

	"github.com/dal-go/dalgo/dal"
)

// overlayDBO is the persisted representation of an EventOverlay. Its document id
// equals the happeningID and it lives at the same key as the event itself:
// /spaces/{spaceID}/ext/eventus/events/{happeningID}.
//
// Field names match the frontend's Firestore-direct read model
// (IEventusEventDbo = IEventusEventBrief & IWithSpaceIDs & IWithCreated):
// spaceIDs (array), createdAt, createdBy, bringAlongListID. Both `firestore` and
// `json` tags are set so Firestore stores the lowercase field names the
// frontend reads (without firestore tags the Admin SDK would store the
// capitalized Go field names).
type overlayDBO struct {
	SpaceIDs         []string  `firestore:"spaceIDs" json:"spaceIDs"`
	CreatedAt        time.Time `firestore:"createdAt" json:"createdAt"`
	CreatedBy        string    `firestore:"createdBy" json:"createdBy"`
	BringAlongListID string    `firestore:"bringAlongListID,omitempty" json:"bringAlongListID,omitempty"`
}

// dalgoOverlayStore is an OverlayStore backed by a dalgo dal.DB. Writes go
// through the backend (Admin SDK) because prod Firestore rules deny client
// writes to /spaces/**.
type dalgoOverlayStore struct {
	db dal.DB
}

// NewDalgoOverlayStore returns an OverlayStore backed by the given dalgo database.
func NewDalgoOverlayStore(db dal.DB) OverlayStore {
	return &dalgoOverlayStore{db: db}
}

func (s *dalgoOverlayStore) Create(ctx context.Context, happeningID string, o EventOverlay) error {
	dbo := overlayDBO{
		SpaceIDs:         []string{o.SpaceID},
		CreatedAt:        o.CreatedAt,
		CreatedBy:        o.CreatedBy,
		BringAlongListID: o.BringAlongListID,
	}
	return s.db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		rec := dal.NewRecordWithData(eventKey(o.SpaceID, happeningID), &dbo)
		if err := tx.Set(ctx, rec); err != nil {
			return fmt.Errorf("failed to persist event overlay: %w", err)
		}
		return nil
	})
}
