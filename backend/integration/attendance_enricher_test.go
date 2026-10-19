// Copyright 2026 Sneat.app

package integration

import (
	"context"
	"errors"
	"testing"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/dal-go/record/update"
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

	// Calling a second time produces 0 item updates (already recorded)
	if err := enricher.RecordAttendance(ctx, req); err != nil {
		t.Fatalf("second RecordAttendance() error = %v", err)
	}

	// Missing getDB
	unwired := NewAttendanceEnricher(nil, nil)
	if err := unwired.RecordAttendance(ctx, req); err == nil {
		t.Fatal("expected error for unwired DB")
	}

	// DB getter error
	errDB := errors.New("db error")
	failingDB := NewAttendanceEnricher(func(context.Context) (dal.DB, error) { return nil, errDB }, nil)
	if err := failingDB.RecordAttendance(ctx, req); !errors.Is(err, errDB) {
		t.Fatalf("expected db error, got %v", err)
	}

	// Missing event record in DB (tx.Get fails)
	reqMissing := req
	reqMissing.EventID = "nonexistent"
	if err := enricher.RecordAttendance(ctx, reqMissing); err == nil {
		t.Fatal("expected error for nonexistent event")
	}

	// Empty responder user ID causes SetRelated to fail
	reqBadResponder := req
	reqBadResponder.ResponderUserID = ""
	if err := enricher.RecordAttendance(ctx, reqBadResponder); err == nil {
		t.Fatal("expected error for empty responder user ID")
	}

	// tx.Update fails
	failingUpdateDB := updateFailDB{DB: db}
	enricherUpdateFail := NewAttendanceEnricher(func(context.Context) (dal.DB, error) { return failingUpdateDB, nil }, nil)
	reqNewUser := req
	reqNewUser.ResponderUserID = "brand-new-user"
	if err := enricherUpdateFail.RecordAttendance(ctx, reqNewUser); err == nil {
		t.Fatal("expected error when tx.Update fails")
	}

	// Publisher error is logged, not returned
	errPub := &errRSVPPublisher{err: errors.New("pub failed")}
	enricherErrPub := NewAttendanceEnricher(func(context.Context) (dal.DB, error) { return db, nil }, errPub)
	if err := enricherErrPub.RecordAttendance(ctx, req); err != nil {
		t.Fatalf("unexpected error when publisher fails: %v", err)
	}
}

type updateFailDB struct {
	dal.DB
}

func (db updateFailDB) RunReadwriteTransaction(ctx context.Context, f func(ctx context.Context, tx dal.ReadwriteTransaction) error, options ...dal.TransactionOption) error {
	return db.DB.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return f(ctx, updateFailTx{ReadwriteTransaction: tx})
	}, options...)
}

type updateFailTx struct {
	dal.ReadwriteTransaction
}

func (t updateFailTx) Update(ctx context.Context, key *record.Key, updates []update.Update, preconditions ...dal.Precondition) error {
	return errors.New("update error")
}

type errRSVPPublisher struct{ err error }

func (p *errRSVPPublisher) PublishHostRSVP(_ context.Context, _ RSVPNotification) error {
	return p.err
}
