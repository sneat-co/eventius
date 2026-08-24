package eventius

import (
	"context"
	"fmt"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
)

// Link records live in two top-level collections:
//
//   - linksCollection keyed by the opaque token, so the public resolve endpoint
//     can look a link up with nothing but the token (it never has the
//     space/event/invitation context).
//   - linkIndexCollection keyed by a deterministic target id, so get-or-create
//     is idempotent: re-issuing a link for the same invitation (or the same
//     event's open link) finds the existing token instead of minting a new one.
const (
	linksCollection     = "eventiusLinks"
	linkIndexCollection = "eventiusLinkIndex"
)

// linkDBO is the persisted token→target mapping, keyed by token.
type linkDBO struct {
	SpaceID      string   `json:"spaceID"`
	EventID      string   `json:"eventID"`
	InvitationID string   `json:"invitationID,omitempty"`
	Kind         LinkKind `json:"kind"`
}

// linkIndexDBO maps a deterministic target id back to its issued token.
type linkIndexDBO struct {
	Token string `json:"token"`
}

func (d linkDBO) toLink(token string) Link {
	return Link{
		Token:        token,
		SpaceID:      d.SpaceID,
		EventID:      d.EventID,
		InvitationID: d.InvitationID,
		Kind:         d.Kind,
	}
}

func linkKey(token string) *record.Key {
	return record.NewKeyWithID(linksCollection, token)
}

func linkIndexKey(targetID string) *record.Key {
	return record.NewKeyWithID(linkIndexCollection, targetID)
}

// inviteeTargetID / openTargetID are the deterministic index ids. The eventID
// is included so the same invitationID under different events can never collide
// (invitation ids are only unique within their event).
func inviteeTargetID(eventID, invitationID string) string {
	return "invitee|" + eventID + "|" + invitationID
}

func openTargetID(eventID string) string {
	return "open|" + eventID
}

type dalgoLinkStore struct {
	db dal.DB
}

// NewDalgoLinkStore returns a LinkStore backed by the given dalgo database.
func NewDalgoLinkStore(db dal.DB) LinkStore {
	return &dalgoLinkStore{db: db}
}

func (s *dalgoLinkStore) GetOrCreateInvitee(ctx context.Context, spaceID, eventID, invitationID, newToken string) (Link, error) {
	return s.getOrCreate(ctx, inviteeTargetID(eventID, invitationID), linkDBO{
		SpaceID:      spaceID,
		EventID:      eventID,
		InvitationID: invitationID,
		Kind:         LinkInvitee,
	}, newToken)
}

func (s *dalgoLinkStore) GetOrCreateOpen(ctx context.Context, spaceID, eventID, newToken string) (Link, error) {
	return s.getOrCreate(ctx, openTargetID(eventID), linkDBO{
		SpaceID: spaceID,
		EventID: eventID,
		Kind:    LinkOpen,
	}, newToken)
}

// getOrCreate looks up the index by targetID; if a token is already issued it
// returns that existing link, otherwise it writes both the index entry and the
// token record with newToken. The whole exchange runs in one transaction so a
// concurrent re-issue cannot mint two tokens for the same target.
func (s *dalgoLinkStore) getOrCreate(ctx context.Context, targetID string, dbo linkDBO, newToken string) (Link, error) {
	var result Link
	err := s.db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		var idx linkIndexDBO
		idxRec := record.NewRecordWithData(linkIndexKey(targetID), &idx)
		if err := tx.Get(ctx, idxRec); err != nil && !record.IsNotFound(err) {
			return fmt.Errorf("failed to read link index: %w", err)
		}
		if idxRec.Exists() {
			result = dbo.toLink(idx.Token)
			return nil
		}

		idx.Token = newToken
		if err := tx.Set(ctx, record.NewRecordWithData(linkIndexKey(targetID), &idx)); err != nil {
			return fmt.Errorf("failed to persist link index: %w", err)
		}
		linkData := dbo
		if err := tx.Set(ctx, record.NewRecordWithData(linkKey(newToken), &linkData)); err != nil {
			return fmt.Errorf("failed to persist link: %w", err)
		}
		result = dbo.toLink(newToken)
		return nil
	})
	if err != nil {
		return Link{}, err
	}
	return result, nil
}

func (s *dalgoLinkStore) Resolve(ctx context.Context, token string) (Link, error) {
	var dbo linkDBO
	err := s.db.RunReadonlyTransaction(ctx, func(ctx context.Context, tx dal.ReadTransaction) error {
		rec := record.NewRecordWithData(linkKey(token), &dbo)
		if err := tx.Get(ctx, rec); err != nil {
			if record.IsNotFound(err) {
				return ErrLinkNotFound
			}
			return fmt.Errorf("failed to read link: %w", err)
		}
		if !rec.Exists() {
			return ErrLinkNotFound
		}
		return nil
	})
	if err != nil {
		return Link{}, err
	}
	return dbo.toLink(token), nil
}
