// Copyright 2026 Sneat.app

package integration

import (
	"context"
	"testing"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/eventius/backend/eventius"
	"github.com/sneat-co/sneat-core-modules/linkage/dbo4linkage"
	"github.com/sneat-co/sneat-core-modules/spaceus/dbo4spaceus"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
)

type recordingRSVPPublisher struct{ notifications []RSVPNotification }

func (p *recordingRSVPPublisher) PublishHostRSVP(_ context.Context, notification RSVPNotification) error {
	p.notifications = append(p.notifications, notification)
	return nil
}

func TestAttendanceEnricherRecordsEdgeAndPublishesRSVP(t *testing.T) {
	ctx, db := sneatcoretesting.SetupMemoryDB(t)
	key := dbo4spaceus.NewSpaceModuleItemKey(coretypes.SpaceID("hostspace"), eventiusExtensionID, eventiusEventsCollection, "event1")
	seedDBO := &dbo4linkage.WithRelatedAndIDsAndUserID{WithRelatedAndIDs: new(dbo4linkage.WithRelatedAndIDs)}
	// A record with no related items yet must carry the canonical
	// placeholder relatedIDs=['-'] rather than an empty/nil slice.
	seedDBO.RelatedIDs = []string{dbo4linkage.NoRelatedID}
	entry := record.NewRecordWithData(key, seedDBO)
	if err := db.(dal.Setter).Set(ctx, entry); err != nil {
		t.Fatalf("seed event: %v", err)
	}
	publisher := new(recordingRSVPPublisher)
	enricher := NewAttendanceEnricher(func(context.Context) (dal.DB, error) { return db, nil }, publisher)
	req := eventius.RecordAttendanceRequest{
		HostSpaceID: "hostspace", EventID: "event1", ResponderUserID: "guest1",
		GuestDisplayName: "Jordan", Answer: eventius.RsvpYes,
	}
	if err := enricher.RecordAttendance(ctx, req); err != nil {
		t.Fatalf("RecordAttendance() error = %v", err)
	}
	if len(publisher.notifications) != 1 || publisher.notifications[0].EventID != "event1" || publisher.notifications[0].GuestName != "Jordan" {
		t.Fatalf("notifications = %+v, want one RSVP notification", publisher.notifications)
	}

	stored := record.NewRecordWithData(key, &dbo4linkage.WithRelatedAndIDsAndUserID{WithRelatedAndIDs: new(dbo4linkage.WithRelatedAndIDs)})
	if err := db.Get(ctx, stored); err != nil {
		t.Fatalf("load enriched event: %v", err)
	}
	if len(stored.Data().(*dbo4linkage.WithRelatedAndIDsAndUserID).Related) == 0 {
		t.Fatal("attendance relationship was not persisted")
	}
}
