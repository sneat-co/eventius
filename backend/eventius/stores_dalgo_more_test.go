package eventius

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/sneat-ext-contracts/eventius/facade4eventius"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
)

type storeHookDB struct {
	dal.DB
	onExecuteQuery func(ctx context.Context, q dal.Query) (dal.RecordsReader, error)
	txHook         func(tx dal.ReadwriteTransaction) dal.ReadwriteTransaction
	roTxHook       func(tx dal.ReadTransaction) dal.ReadTransaction
}

func (h storeHookDB) ExecuteQueryToRecordsReader(ctx context.Context, query dal.Query) (dal.RecordsReader, error) {
	if h.onExecuteQuery != nil {
		return h.onExecuteQuery(ctx, query)
	}
	return h.DB.ExecuteQueryToRecordsReader(ctx, query)
}

func (h storeHookDB) RunReadwriteTransaction(ctx context.Context, f func(ctx context.Context, tx dal.ReadwriteTransaction) error, options ...dal.TransactionOption) error {
	return h.DB.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		if h.txHook != nil {
			tx = h.txHook(tx)
		}
		return f(ctx, tx)
	}, options...)
}

func (h storeHookDB) RunReadonlyTransaction(ctx context.Context, f func(ctx context.Context, tx dal.ReadTransaction) error, options ...dal.TransactionOption) error {
	return h.DB.RunReadonlyTransaction(ctx, func(ctx context.Context, tx dal.ReadTransaction) error {
		if h.roTxHook != nil {
			tx = h.roTxHook(tx)
		}
		return f(ctx, tx)
	}, options...)
}

type storeHookTx struct {
	dal.ReadwriteTransaction
	onGet func(ctx context.Context, r record.Record) error
	onSet func(ctx context.Context, r record.Record) error
}

func (t storeHookTx) Get(ctx context.Context, r record.Record) error {
	if t.onGet != nil {
		return t.onGet(ctx, r)
	}
	return t.ReadwriteTransaction.Get(ctx, r)
}

func (t storeHookTx) Set(ctx context.Context, r record.Record) error {
	if t.onSet != nil {
		return t.onSet(ctx, r)
	}
	return t.ReadwriteTransaction.Set(ctx, r)
}

type storeHookROTx struct {
	dal.ReadTransaction
	onGet func(ctx context.Context, r record.Record) error
}

func (t storeHookROTx) Get(ctx context.Context, r record.Record) error {
	if t.onGet != nil {
		return t.onGet(ctx, r)
	}
	return t.ReadTransaction.Get(ctx, r)
}

func TestDalgoStores_ErrorBranches(t *testing.T) {
	ctx, rawDB := sneatcoretesting.SetupMemoryDB(t)
	dbErr := errors.New("dalgo db error")
	hdb := &storeHookDB{DB: rawDB}

	// 1. store_dalgo.go
	store := NewDalgoStore(hdb)
	evt := Event{ID: "e1", SpaceID: "sp1", Title: "Evt", Start: time.Now()}

	// set error (tx.Set)
	hdb.txHook = func(tx dal.ReadwriteTransaction) dal.ReadwriteTransaction {
		return storeHookTx{ReadwriteTransaction: tx, onSet: func(ctx context.Context, r record.Record) error {
			return dbErr
		}}
	}
	if err := store.Create(ctx, evt); !errors.Is(err, dbErr) {
		t.Fatalf("expected tx.Set error on Create, got %v", err)
	}
	hdb.txHook = nil

	// Get error (tx.Get not not-found)
	hdb.roTxHook = func(tx dal.ReadTransaction) dal.ReadTransaction {
		return storeHookROTx{ReadTransaction: tx, onGet: func(ctx context.Context, r record.Record) error {
			return dbErr
		}}
	}
	if _, err := store.Get(ctx, "sp1", "e1"); !errors.Is(err, dbErr) {
		t.Fatalf("expected tx.Get error on Get, got %v", err)
	}
	hdb.roTxHook = nil

	// ListBySpace query error
	hdb.onExecuteQuery = func(ctx context.Context, q dal.Query) (dal.RecordsReader, error) {
		return nil, dbErr
	}
	if _, err := store.ListBySpace(ctx, "sp1"); !errors.Is(err, dbErr) {
		t.Fatalf("expected query error on ListBySpace, got %v", err)
	}
	if _, err := store.ListUpcoming(ctx, "sp1", time.Now(), time.Hour); !errors.Is(err, dbErr) {
		t.Fatalf("expected query error on ListUpcoming, got %v", err)
	}
	hdb.onExecuteQuery = nil

	// 2. invitation_store_dalgo.go
	invStore := NewDalgoInvitationStore(hdb)
	inv := Invitation{ID: "inv1", CreatedAt: time.Now()}

	hdb.txHook = func(tx dal.ReadwriteTransaction) dal.ReadwriteTransaction {
		return storeHookTx{ReadwriteTransaction: tx, onSet: func(ctx context.Context, r record.Record) error {
			return dbErr
		}}
	}
	if err := invStore.Create(ctx, "sp1", "e1", inv); !errors.Is(err, dbErr) {
		t.Fatalf("expected tx.Set error on invStore.Create, got %v", err)
	}
	hdb.txHook = nil

	hdb.roTxHook = func(tx dal.ReadTransaction) dal.ReadTransaction {
		return storeHookROTx{ReadTransaction: tx, onGet: func(ctx context.Context, r record.Record) error {
			return dbErr
		}}
	}
	if _, err := invStore.Get(ctx, "sp1", "e1", "inv1"); !errors.Is(err, dbErr) {
		t.Fatalf("expected tx.Get error on invStore.Get, got %v", err)
	}
	hdb.roTxHook = nil

	hdb.onExecuteQuery = func(ctx context.Context, q dal.Query) (dal.RecordsReader, error) {
		return nil, dbErr
	}
	if _, err := invStore.ListByEvent(ctx, "sp1", "e1"); !errors.Is(err, dbErr) {
		t.Fatalf("expected query error on invStore.ListByEvent, got %v", err)
	}
	hdb.onExecuteQuery = nil

	// 3. link_store_dalgo.go
	linkStore := NewDalgoLinkStore(hdb)
	hdb.txHook = func(tx dal.ReadwriteTransaction) dal.ReadwriteTransaction {
		return storeHookTx{ReadwriteTransaction: tx, onGet: func(ctx context.Context, r record.Record) error {
			return dbErr
		}}
	}
	if _, err := linkStore.GetOrCreateOpen(ctx, "sp1", "e1", "tok1"); !errors.Is(err, dbErr) {
		t.Fatalf("expected tx.Get error on GetOrCreateOpen, got %v", err)
	}
	hdb.txHook = nil

	hdb.roTxHook = func(tx dal.ReadTransaction) dal.ReadTransaction {
		return storeHookROTx{ReadTransaction: tx, onGet: func(ctx context.Context, r record.Record) error {
			return dbErr
		}}
	}
	if _, err := linkStore.Resolve(ctx, "tok1"); !errors.Is(err, dbErr) {
		t.Fatalf("expected tx.Get error on Resolve, got %v", err)
	}
	hdb.roTxHook = nil

	hdb.txHook = func(tx dal.ReadwriteTransaction) dal.ReadwriteTransaction {
		return storeHookTx{ReadwriteTransaction: tx, onSet: func(ctx context.Context, r record.Record) error {
			return dbErr
		}}
	}
	if _, err := linkStore.GetOrCreateOpen(ctx, "sp1", "e1", "tok1"); !errors.Is(err, dbErr) {
		t.Fatalf("expected tx.Set error on GetOrCreateOpen, got %v", err)
	}
	hdb.txHook = nil

	// 4. rsvp_store_dalgo.go
	rsvpStore := NewDalgoRsvpStore(hdb)
	rsvp := Rsvp{ID: "r1", Status: RsvpYes}

	hdb.txHook = func(tx dal.ReadwriteTransaction) dal.ReadwriteTransaction {
		return storeHookTx{ReadwriteTransaction: tx, onSet: func(ctx context.Context, r record.Record) error {
			return dbErr
		}}
	}
	if err := rsvpStore.Create(ctx, "sp1", "e1", rsvp); !errors.Is(err, dbErr) {
		t.Fatalf("expected tx.Set error on rsvpStore.Create, got %v", err)
	}
	hdb.txHook = nil

	hdb.roTxHook = func(tx dal.ReadTransaction) dal.ReadTransaction {
		return storeHookROTx{ReadTransaction: tx, onGet: func(ctx context.Context, r record.Record) error {
			return dbErr
		}}
	}
	if _, err := rsvpStore.Get(ctx, "sp1", "e1", "r1"); !errors.Is(err, dbErr) {
		t.Fatalf("expected tx.Get error on rsvpStore.Get, got %v", err)
	}
	hdb.roTxHook = nil

	// Update with non-not-found get error
	hdb.txHook = func(tx dal.ReadwriteTransaction) dal.ReadwriteTransaction {
		return storeHookTx{ReadwriteTransaction: tx, onGet: func(ctx context.Context, r record.Record) error {
			return dbErr
		}}
	}
	if err := rsvpStore.Update(ctx, "sp1", "e1", rsvp); !errors.Is(err, dbErr) {
		t.Fatalf("expected tx.Get error on rsvpStore.Update, got %v", err)
	}
	hdb.txHook = nil

	// Update when not found
	if err := rsvpStore.Update(ctx, "sp1", "e1", rsvp); !errors.Is(err, ErrRsvpNotFound) {
		t.Fatalf("expected ErrRsvpNotFound on Update, got %v", err)
	}

	// Update when tx.Set fails
	if err := rsvpStore.Create(ctx, "sp1", "e1", rsvp); err != nil {
		t.Fatal(err)
	}
	hdb.txHook = func(tx dal.ReadwriteTransaction) dal.ReadwriteTransaction {
		return storeHookTx{ReadwriteTransaction: tx, onSet: func(ctx context.Context, r record.Record) error {
			return dbErr
		}}
	}
	if err := rsvpStore.Update(ctx, "sp1", "e1", rsvp); !errors.Is(err, dbErr) {
		t.Fatalf("expected tx.Set error on rsvpStore.Update, got %v", err)
	}
	hdb.txHook = nil

	hdb.onExecuteQuery = func(ctx context.Context, q dal.Query) (dal.RecordsReader, error) {
		return nil, dbErr
	}
	if _, err := rsvpStore.ListByEvent(ctx, "sp1", "e1"); !errors.Is(err, dbErr) {
		t.Fatalf("expected query error on rsvpStore.ListByEvent, got %v", err)
	}
	hdb.onExecuteQuery = nil

	// 5. slot_store_dalgo.go
	slotStore := NewDalgoSlotStore(hdb)
	slot := BringAlongSlot{ID: "sl1", Label: "Snack"}
	claimant := SlotClaimant{Ref: "ref1", Label: "user1"}

	hdb.txHook = func(tx dal.ReadwriteTransaction) dal.ReadwriteTransaction {
		return storeHookTx{ReadwriteTransaction: tx, onSet: func(ctx context.Context, r record.Record) error {
			return dbErr
		}}
	}
	if err := slotStore.Create(ctx, "sp1", "e1", slot); !errors.Is(err, dbErr) {
		t.Fatalf("expected tx.Set error on slotStore.Create, got %v", err)
	}
	hdb.txHook = nil

	hdb.onExecuteQuery = func(ctx context.Context, q dal.Query) (dal.RecordsReader, error) {
		return nil, dbErr
	}
	if _, err := slotStore.ListByEvent(ctx, "sp1", "e1"); !errors.Is(err, dbErr) {
		t.Fatalf("expected query error on slotStore.ListByEvent, got %v", err)
	}
	hdb.onExecuteQuery = nil

	// Claim tx.Get error
	hdb.txHook = func(tx dal.ReadwriteTransaction) dal.ReadwriteTransaction {
		return storeHookTx{ReadwriteTransaction: tx, onGet: func(ctx context.Context, r record.Record) error {
			return dbErr
		}}
	}
	if _, err := slotStore.Claim(ctx, "sp1", "e1", "sl1", claimant); !errors.Is(err, dbErr) {
		t.Fatalf("expected tx.Get error on slotStore.Claim, got %v", err)
	}
	// Release tx.Get error
	if _, err := slotStore.Release(ctx, "sp1", "e1", "sl1", "claim1"); !errors.Is(err, dbErr) {
		t.Fatalf("expected tx.Get error on slotStore.Release, got %v", err)
	}
	hdb.txHook = nil

	// Release not found
	if _, err := slotStore.Release(ctx, "sp1", "e1", "sl1", "claim1"); !errors.Is(err, ErrSlotNotFound) {
		t.Fatalf("expected ErrSlotNotFound on Release, got %v", err)
	}

	// Claim tx.Set error
	if err := slotStore.Create(ctx, "sp1", "e1", slot); err != nil {
		t.Fatal(err)
	}
	hdb.txHook = func(tx dal.ReadwriteTransaction) dal.ReadwriteTransaction {
		return storeHookTx{ReadwriteTransaction: tx, onSet: func(ctx context.Context, r record.Record) error {
			return dbErr
		}}
	}
	if _, err := slotStore.Claim(ctx, "sp1", "e1", "sl1", claimant); !errors.Is(err, dbErr) {
		t.Fatalf("expected tx.Set error on slotStore.Claim, got %v", err)
	}
	hdb.txHook = nil

	// Release tx.Set error
	if _, err := slotStore.Claim(ctx, "sp1", "e1", "sl1", claimant); err != nil {
		t.Fatal(err)
	}
	// Release with wrong ref
	if _, err := slotStore.Release(ctx, "sp1", "e1", "sl1", "wrong-ref"); err == nil {
		t.Fatal("expected error on wrong claim ref")
	}

	hdb.txHook = func(tx dal.ReadwriteTransaction) dal.ReadwriteTransaction {
		return storeHookTx{ReadwriteTransaction: tx, onSet: func(ctx context.Context, r record.Record) error {
			return dbErr
		}}
	}
	if _, err := slotStore.Release(ctx, "sp1", "e1", "sl1", "ref1"); !errors.Is(err, dbErr) {
		t.Fatalf("expected tx.Set error on slotStore.Release, got %v", err)
	}
	hdb.txHook = nil

	// 6. attention_store_dalgo.go
	attStore := NewDalgoAttentionStore(hdb)
	attItem := AttentionItem{ID: "att1", SpaceID: "sp1", EventID: "e1", Kind: AttentionBelowMinimum, At: time.Now()}

	hdb.txHook = func(tx dal.ReadwriteTransaction) dal.ReadwriteTransaction {
		return storeHookTx{ReadwriteTransaction: tx, onSet: func(ctx context.Context, r record.Record) error {
			return dbErr
		}}
	}
	if err := attStore.CreateAttention(ctx, attItem); !errors.Is(err, dbErr) {
		t.Fatalf("expected tx.Set error on CreateAttention, got %v", err)
	}
	hdb.txHook = nil

	// Create item successfully
	if err := attStore.CreateAttention(ctx, attItem); err != nil {
		t.Fatal(err)
	}

	// ResolveAttention: listAll query error
	hdb.onExecuteQuery = func(ctx context.Context, q dal.Query) (dal.RecordsReader, error) {
		return nil, dbErr
	}
	if err := attStore.ResolveAttention(ctx, "sp1", "e1", AttentionBelowMinimum, time.Now()); !errors.Is(err, dbErr) {
		t.Fatalf("expected query error on ResolveAttention, got %v", err)
	}
	if _, err := attStore.ListByEvent(ctx, "sp1", "e1"); !errors.Is(err, dbErr) {
		t.Fatalf("expected query error on ListByEvent, got %v", err)
	}
	if _, err := attStore.ListOpenBySpace(ctx, "sp1"); !errors.Is(err, dbErr) {
		t.Fatalf("expected query error on ListOpenBySpace, got %v", err)
	}
	hdb.onExecuteQuery = nil

	// ResolveAttention: tx.Set error
	hdb.txHook = func(tx dal.ReadwriteTransaction) dal.ReadwriteTransaction {
		return storeHookTx{ReadwriteTransaction: tx, onSet: func(ctx context.Context, r record.Record) error {
			return dbErr
		}}
	}
	if err := attStore.ResolveAttention(ctx, "sp1", "e1", AttentionBelowMinimum, time.Now()); !errors.Is(err, dbErr) {
		t.Fatalf("expected tx.Set error on ResolveAttention, got %v", err)
	}
	hdb.txHook = nil

	// 7. competios_attendance_store_dalgo.go
	competiosRepo := NewDalgoCompetiosAttendanceRepository(hdb)
	compSvc := NewCompetiosAttendance(hdb, staticCalendarVerifier{}, func() time.Time { return time.Now() }, func() string { return "id-1" })
	reqEvt := facade4eventius.EnsureAttendanceEventRequest{
		RequestID: "req-evt-err", CompetiosEventKey: "ck-err",
		CalendarEvent: facade4eventius.CalendarEventRef{SpaceID: "sp1", HappeningID: "hap-1"},
	}

	// RunCommand: tx.Get error on command binding
	hdb.txHook = func(tx dal.ReadwriteTransaction) dal.ReadwriteTransaction {
		return storeHookTx{ReadwriteTransaction: tx, onGet: func(ctx context.Context, r record.Record) error {
			return dbErr
		}}
	}
	if _, err := compSvc.EnsureAttendanceEvent(ctx, "competios", reqEvt); !errors.Is(err, dbErr) {
		t.Fatalf("expected tx.Get error on RunCommand, got %v", err)
	}
	hdb.txHook = nil

	// RunCommand: tx.Set error on command binding
	hdb.txHook = func(tx dal.ReadwriteTransaction) dal.ReadwriteTransaction {
		return storeHookTx{ReadwriteTransaction: tx, onSet: func(ctx context.Context, r record.Record) error {
			return dbErr
		}}
	}
	if _, err := compSvc.EnsureAttendanceEvent(ctx, "competios", reqEvt); !errors.Is(err, dbErr) {
		t.Fatalf("expected tx.Set error on RunCommand, got %v", err)
	}
	hdb.txHook = nil

	// GetCommandBinding: tx.Get error
	hdb.roTxHook = func(tx dal.ReadTransaction) dal.ReadTransaction {
		return storeHookROTx{ReadTransaction: tx, onGet: func(ctx context.Context, r record.Record) error {
			return dbErr
		}}
	}
	if _, err := competiosRepo.GetCommandBinding(ctx, "competios", "req1"); !errors.Is(err, dbErr) {
		t.Fatalf("expected tx.Get error on GetCommandBinding, got %v", err)
	}
	if _, err := competiosRepo.GetInvitation(ctx, "e1", attendanceInviteeTuple{}); !errors.Is(err, dbErr) {
		t.Fatalf("expected ro tx.Get error on GetInvitation, got %v", err)
	}
	hdb.roTxHook = nil

	// attendanceDalgoTx: getEvent, getInvitation, PutEvent, PutInvitation errors
	hdb.txHook = func(tx dal.ReadwriteTransaction) dal.ReadwriteTransaction {
		getCount := 0
		return storeHookTx{
			ReadwriteTransaction: tx,
			onGet: func(ctx context.Context, r record.Record) error {
				getCount++
				if getCount == 1 {
					r.SetError(record.ErrRecordNotFound)
					return record.ErrRecordNotFound
				}
				return dbErr
			},
			onSet: func(ctx context.Context, r record.Record) error {
				return dbErr
			},
		}
	}
	_, _ = competiosRepo.RunCommand(ctx, "p", "r2", facade4eventius.AttendanceCommandEnsureEvent, "fp2", func(ctx context.Context, tx attendanceTx) (facade4eventius.AttendanceStatusProjection, error) {
		// Test tx.GetEvent error
		if _, _, err := tx.GetEvent(ctx, "ck"); !errors.Is(err, dbErr) {
			t.Fatalf("expected getEvent error, got %v", err)
		}
		// Test tx.GetInvitation error
		if _, _, err := tx.GetInvitation(ctx, "e", attendanceInviteeTuple{}); !errors.Is(err, dbErr) {
			t.Fatalf("expected getInvitation error, got %v", err)
		}
		// Test tx.PutEvent error
		if err := tx.PutEvent(ctx, attendanceEventRecord{}); !errors.Is(err, dbErr) {
			t.Fatalf("expected PutEvent error, got %v", err)
		}
		// Test tx.PutInvitation error
		if err := tx.PutInvitation(ctx, attendanceInvitationRecord{}); !errors.Is(err, dbErr) {
			t.Fatalf("expected PutInvitation error, got %v", err)
		}
		return facade4eventius.AttendanceStatusProjection{}, errors.New("abort")
	})
	hdb.txHook = nil

	// Test second tx.Set failure in PutEvent and PutInvitation
	hdb.txHook = func(tx dal.ReadwriteTransaction) dal.ReadwriteTransaction {
		count := 0
		return storeHookTx{
			ReadwriteTransaction: tx,
			onSet: func(ctx context.Context, r record.Record) error {
				count++
				if count%2 == 0 {
					return dbErr
				}
				return tx.Set(ctx, r)
			},
		}
	}
	_, _ = competiosRepo.RunCommand(ctx, "p", "r3", facade4eventius.AttendanceCommandEnsureEvent, "fp3", func(ctx context.Context, tx attendanceTx) (facade4eventius.AttendanceStatusProjection, error) {
		if err := tx.PutEvent(ctx, attendanceEventRecord{}); !errors.Is(err, dbErr) {
			t.Fatalf("expected PutEvent second Set error, got %v", err)
		}
		if err := tx.PutInvitation(ctx, attendanceInvitationRecord{}); !errors.Is(err, dbErr) {
			t.Fatalf("expected PutInvitation second Set error, got %v", err)
		}
		return facade4eventius.AttendanceStatusProjection{}, errors.New("abort")
	})
	hdb.txHook = nil

	// RunCommand: NewAttendanceCommandBinding error and tx.Set error
	if _, err := competiosRepo.RunCommand(ctx, "p", "r4", "INVALID_OP", "fp", func(ctx context.Context, tx attendanceTx) (facade4eventius.AttendanceStatusProjection, error) {
		return facade4eventius.AttendanceStatusProjection{}, nil
	}); err == nil {
		t.Fatalf("expected NewAttendanceCommandBinding error for invalid op")
	}

	hdb.txHook = func(tx dal.ReadwriteTransaction) dal.ReadwriteTransaction {
		return storeHookTx{
			ReadwriteTransaction: tx,
			onSet: func(ctx context.Context, r record.Record) error {
				return dbErr
			},
		}
	}
	req5 := facade4eventius.EnsureAttendanceEventRequest{
		RequestID:         "r5",
		CompetiosEventKey: "k",
		CalendarEvent:     facade4eventius.CalendarEventRef{SpaceID: "space", HappeningID: "happening"},
	}
	fp5, _ := facade4eventius.FingerprintEnsureAttendanceEventRequest(req5)
	if _, err := competiosRepo.RunCommand(ctx, "competios", "r5", facade4eventius.AttendanceCommandEnsureEvent, fp5, func(ctx context.Context, tx attendanceTx) (facade4eventius.AttendanceStatusProjection, error) {
		return facade4eventius.AttendanceStatusProjection{
			CompetiosEventKey: "k",
			AttendanceEventID: "e",
			EventState:        facade4eventius.AttendanceEventActive,
		}, nil
	}); !errors.Is(err, dbErr) {
		t.Fatalf("expected Set error in RunCommand binding, got %v", err)
	}
	hdb.txHook = nil

	// Readonly GetEventByID error
	hdb.roTxHook = func(tx dal.ReadTransaction) dal.ReadTransaction {
		return storeHookROTx{ReadTransaction: tx, onGet: func(ctx context.Context, r record.Record) error {
			return dbErr
		}}
	}
	if _, err := competiosRepo.GetEventByID(ctx, "e1"); !errors.Is(err, dbErr) {
		t.Fatalf("expected ro tx.Get error on GetEventByID, got %v", err)
	}
	hdb.roTxHook = nil

	// Test second tx.Set failure in linkStore.GetOrCreateOpen
	hdb.txHook = func(tx dal.ReadwriteTransaction) dal.ReadwriteTransaction {
		count := 0
		return storeHookTx{
			ReadwriteTransaction: tx,
			onSet: func(ctx context.Context, r record.Record) error {
				count++
				if count == 2 {
					return dbErr
				}
				return tx.Set(ctx, r)
			},
		}
	}
	if _, err := linkStore.GetOrCreateOpen(ctx, "s1", "e1", "t1"); !errors.Is(err, dbErr) {
		t.Fatalf("expected second Set error in GetOrCreateOpen, got %v", err)
	}
	hdb.txHook = nil

	// Test !rec.Exists() branches when tx.Get returns nil error but record doesn't exist
	hdb.roTxHook = func(tx dal.ReadTransaction) dal.ReadTransaction {
		return storeHookROTx{ReadTransaction: tx, onGet: func(ctx context.Context, r record.Record) error {
			r.SetError(record.ErrRecordNotFound)
			return nil
		}}
	}
	if _, err := store.Get(ctx, "s", "e"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound for !rec.Exists(), got %v", err)
	}
	if _, err := invStore.Get(ctx, "s", "e", "i"); !errors.Is(err, ErrInvitationNotFound) {
		t.Fatalf("expected ErrInvitationNotFound for !rec.Exists(), got %v", err)
	}
	if _, err := rsvpStore.Get(ctx, "s", "e", "r"); !errors.Is(err, ErrRsvpNotFound) {
		t.Fatalf("expected ErrRsvpNotFound for !rec.Exists(), got %v", err)
	}
	if _, err := linkStore.Resolve(ctx, "tok"); !errors.Is(err, ErrLinkNotFound) {
		t.Fatalf("expected ErrLinkNotFound for !rec.Exists(), got %v", err)
	}
	hdb.roTxHook = nil

	hdb.txHook = func(tx dal.ReadwriteTransaction) dal.ReadwriteTransaction {
		return storeHookTx{ReadwriteTransaction: tx, onGet: func(ctx context.Context, r record.Record) error {
			r.SetError(record.ErrRecordNotFound)
			return nil
		}}
	}
	if _, err := slotStore.Claim(ctx, "s", "e", "sl", SlotClaimant{Ref: "r"}); !errors.Is(err, ErrSlotNotFound) {
		t.Fatalf("expected ErrSlotNotFound for !rec.Exists(), got %v", err)
	}
	if _, err := slotStore.Release(ctx, "s", "e", "sl", "r"); !errors.Is(err, ErrSlotNotFound) {
		t.Fatalf("expected ErrSlotNotFound for !rec.Exists(), got %v", err)
	}
	if err := rsvpStore.Update(ctx, "s", "e", Rsvp{ID: "r"}); !errors.Is(err, ErrRsvpNotFound) {
		t.Fatalf("expected ErrRsvpNotFound for !rec.Exists() in Update, got %v", err)
	}
	hdb.txHook = nil

	// ListUpcoming sort comparator: multiple upcoming events
	now := time.Now()
	_ = store.Create(ctx, Event{ID: "e_early", SpaceID: "s_sort", Start: now.Add(1 * time.Hour), CreatedAt: now})
	_ = store.Create(ctx, Event{ID: "e_late", SpaceID: "s_sort", Start: now.Add(2 * time.Hour), CreatedAt: now})
	upcoming, err := store.ListUpcoming(ctx, "s_sort", now, 5*time.Hour)
	if err != nil || len(upcoming) != 2 || !upcoming[0].Start.Before(upcoming[1].Start) {
		t.Fatalf("expected sorted upcoming events, got %v, err=%v", upcoming, err)
	}
}
