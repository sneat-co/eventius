// Copyright 2026 Sneat.app

package integration

import (
	"context"
	"fmt"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/eventius/backend/eventius"
	"github.com/sneat-co/sneat-core-modules/linkage/dbo4linkage"
	"github.com/sneat-co/sneat-core-modules/linkage/facade4linkage"
	"github.com/sneat-co/sneat-core-modules/spaceus/dbo4spaceus"
	"github.com/sneat-co/sneat-core-modules/userus/const4userus"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/strongo/logus"
)

// RSVPNotificationPublisher is the one host-owned delivery join required by
// attendance enrichment. Eventius owns what an RSVP notification means; the
// executable host decides which notification infrastructure delivers it.
type RSVPNotificationPublisher interface {
	PublishHostRSVP(ctx context.Context, notification RSVPNotification) error
}

// AttendanceEnricher persists Eventius attendance relationships using shared
// Sneat platform contracts, then emits the Eventius host-RSVP business event.
// It deliberately imports no concrete sibling extension implementation.
type AttendanceEnricher struct {
	getDB     DBGetter
	publisher RSVPNotificationPublisher
}

var _ eventius.GraphEnricher = (*AttendanceEnricher)(nil)

func NewAttendanceEnricher(getDB DBGetter, publisher RSVPNotificationPublisher) *AttendanceEnricher {
	return &AttendanceEnricher{getDB: getDB, publisher: publisher}
}

func (e *AttendanceEnricher) RecordAttendance(ctx context.Context, req eventius.RecordAttendanceRequest) error {
	if e.getDB == nil {
		return fmt.Errorf("eventius attendance enrichment DB is not wired")
	}
	db, err := e.getDB(ctx)
	if err != nil {
		return fmt.Errorf("get DB: %w", err)
	}

	spaceID := coretypes.SpaceID(req.HostSpaceID)
	eventRef := dbo4linkage.ItemRef{ExtID: eventiusExtensionID, Collection: eventiusEventsCollection, ItemID: req.EventID}
	responderRef := dbo4linkage.ItemRef{ExtID: const4userus.ExtensionID, Collection: eventiusUsersCollection, ItemID: req.ResponderUserID}
	command := dbo4linkage.RelationshipItemRolesCommand{
		ItemRef: responderRef,
		Add: &dbo4linkage.RolesCommand{
			RolesOfItem: []string{eventius.RoleHost},
			RolesToItem: []string{eventius.RoleAttendee},
		},
	}

	err = db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		key := dbo4spaceus.NewSpaceModuleItemKey(spaceID, eventiusExtensionID, eventiusEventsCollection, req.EventID)
		dbo := &dbo4linkage.WithRelatedAndIDsAndUserID{WithRelatedAndIDs: new(dbo4linkage.WithRelatedAndIDs)}
		rec := record.NewRecordWithData(key, dbo)
		if err := tx.Get(ctx, rec); err != nil {
			return fmt.Errorf("load event record for attendance edge: %w", err)
		}

		result, err := facade4linkage.SetRelated(time.Now(), req.ResponderUserID, spaceID, dbo, eventRef, command)
		if err != nil {
			return fmt.Errorf("compute attendance edge: %w", err)
		}
		if len(result.ItemUpdates) == 0 {
			return nil
		}
		if err := tx.Update(ctx, key, result.ItemUpdates); err != nil {
			return fmt.Errorf("persist attendance edge: %w", err)
		}
		return nil
	})
	if err != nil {
		return err
	}

	if e.publisher != nil {
		notification := RSVPNotification{
			HostSpaceID:     req.HostSpaceID,
			EventID:         req.EventID,
			ResponderUserID: req.ResponderUserID,
			GuestName:       req.GuestDisplayName,
			Answer:          req.Answer,
		}
		if err := e.publisher.PublishHostRSVP(ctx, notification); err != nil {
			logus.Warningf(ctx, "eventius: failed to notify host of RSVP for event %q responder %q: %v", req.EventID, req.ResponderUserID, err)
		}
	}
	return nil
}

const (
	eventiusExtensionID      = coretypes.ExtID("eventius")
	eventiusEventsCollection = "events"
	eventiusUsersCollection  = "users"
)
