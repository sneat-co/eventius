package eventius

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/sneat-co/sneat-ext-contracts/eventius/facade4eventius"
	"github.com/sneat-co/sneat-ext-contracts/eventius/participation"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
)

type staticCalendarVerifier struct{ err error }

func (v staticCalendarVerifier) VerifyCalendarEvent(_ context.Context, _ facade4eventius.CalendarEventRef) error {
	return v.err
}

func TestCompetiosAttendance_MoreBranches(t *testing.T) {
	ctx, db := sneatcoretesting.SetupMemoryDB(t)
	now := time.Date(2026, 8, 14, 12, 0, 0, 0, time.UTC)
	idCount := 0
	svc := NewCompetiosAttendance(db, staticCalendarVerifier{}, func() time.Time { return now }, func() string {
		idCount++
		return "id-" + formatInt(idCount)
	})

	principal := "competios"
	reqEvt1 := facade4eventius.EnsureAttendanceEventRequest{
		RequestID: "req-evt-1", CompetiosEventKey: "ck-1",
		CalendarEvent: facade4eventius.CalendarEventRef{SpaceID: "sp1", HappeningID: "hap-1"},
	}

	// 1. EnsureAttendanceEvent first time
	p1, err := svc.EnsureAttendanceEvent(ctx, principal, reqEvt1)
	if err != nil {
		t.Fatalf("EnsureAttendanceEvent 1: %v", err)
	}

	// 2. EnsureAttendanceEvent second time with DIFFERENT request ID but same keys (idempotent lookup) -> hits line 106
	reqEvt1DiffReq := reqEvt1
	reqEvt1DiffReq.RequestID = "req-evt-1-diff"
	p2, err := svc.EnsureAttendanceEvent(ctx, principal, reqEvt1DiffReq)
	if err != nil {
		t.Fatalf("EnsureAttendanceEvent 2: %v", err)
	}
	if p2.AttendanceEventID != p1.AttendanceEventID {
		t.Fatalf("expected same event ID, got %v vs %v", p2.AttendanceEventID, p1.AttendanceEventID)
	}

	// 3. EnsureAttendanceEvent with different CompetiosEventKey but SAME HappeningID -> hits line 116 (taken)
	reqEvtTaken := facade4eventius.EnsureAttendanceEventRequest{
		RequestID: "req-evt-taken", CompetiosEventKey: "ck-2",
		CalendarEvent: facade4eventius.CalendarEventRef{SpaceID: "sp1", HappeningID: "hap-1"},
	}
	if _, err := svc.EnsureAttendanceEvent(ctx, principal, reqEvtTaken); !errors.Is(err, facade4eventius.ErrInvalidCompetiosAttendanceRequest) {
		t.Fatalf("expected ErrInvalidCompetiosAttendanceRequest, got: %v", err)
	}

	makeReqInv := func(reqID string, evtID facade4eventius.AttendanceEventID, invKey string) facade4eventius.EnsureAttendanceInviteeInvitationRequest {
		return facade4eventius.EnsureAttendanceInviteeInvitationRequest{
			RequestID: reqID, AttendanceEventID: evtID,
			CompetiosEventKey: "ck-1", CompetiosTournamentKey: "tournament",
			CompetiosCompetitionKey: "competition", CompetiosEntryKey: "entry",
			CompetiosRegistrationKey: "registration", CompetiosInviteeKey: facade4eventius.CompetiosInviteeKey(invKey),
			CompetiosEntryLifecycleRevision: "revision-1",
			Responder:                       facade4eventius.AttendanceResponderRef{Kind: facade4eventius.AttendanceResponderAccount, AccountID: "acc-1"},
		}
	}

	// 4. EnsureAttendanceInviteeInvitation: missing AttendanceEventID -> hits line 154
	reqInvMissingEvt := makeReqInv("req-inv-missing", "no-such-evt", "inv-1")
	if _, err := svc.EnsureAttendanceInviteeInvitation(ctx, principal, reqInvMissingEvt); !errors.Is(err, ErrAttendanceNotFound) {
		t.Fatalf("expected ErrAttendanceNotFound, got: %v", err)
	}

	// 5. EnsureAttendanceInviteeInvitation happy path
	reqInv1 := makeReqInv("req-inv-1", p1.AttendanceEventID, "inv-1")
	pInv1, err := svc.EnsureAttendanceInviteeInvitation(ctx, principal, reqInv1)
	if err != nil {
		t.Fatalf("EnsureAttendanceInviteeInvitation 1: %v", err)
	}

	// 6. EnsureAttendanceInviteeInvitation called with DIFFERENT request ID but SAME invitee & responder -> hits line 174
	reqInv1DiffReq := reqInv1
	reqInv1DiffReq.RequestID = "req-inv-1-diff"
	pInv1Dup, err := svc.EnsureAttendanceInviteeInvitation(ctx, principal, reqInv1DiffReq)
	if err != nil {
		t.Fatalf("EnsureAttendanceInviteeInvitation dup: %v", err)
	}
	if pInv1Dup.AttendanceInvitationID != pInv1.AttendanceInvitationID {
		t.Fatalf("expected same invitation ID, got %v vs %v", pInv1Dup.AttendanceInvitationID, pInv1.AttendanceInvitationID)
	}

	// 7. EnsureAttendanceInviteeInvitation replay with SAME request ID -> hits line 197 (s.loadInvitation)
	pInv1Replay, err := svc.EnsureAttendanceInviteeInvitation(ctx, principal, reqInv1)
	if err != nil {
		t.Fatalf("EnsureAttendanceInviteeInvitation replay: %v", err)
	}
	if pInv1Replay.AttendanceInvitationID != pInv1.AttendanceInvitationID {
		t.Fatalf("expected same invitation ID on replay, got %v vs %v", pInv1Replay.AttendanceInvitationID, pInv1.AttendanceInvitationID)
	}

	// 8. SubmitCompetiosAttendanceResponse: invalid answer -> hits line 375
	if _, err := svc.SubmitCompetiosAttendanceResponse(ctx, pInv1.AttendanceInvitationID, "acc-1", participation.Coarse("invalid"), time.Time{}); !errors.Is(err, facade4eventius.ErrInvalidCompetiosAttendanceRequest) {
		t.Fatalf("expected ErrInvalidCompetiosAttendanceRequest, got: %v", err)
	}

	// 9. SubmitCompetiosAttendanceResponse: zero time -> hits line 384
	pResp1, err := svc.SubmitCompetiosAttendanceResponse(ctx, pInv1.AttendanceInvitationID, "acc-1", participation.CoarseYes, time.Time{})
	if err != nil {
		t.Fatalf("SubmitCompetiosAttendanceResponse: %v", err)
	}
	if pResp1.Response == nil || *pResp1.Response != participation.CoarseYes {
		t.Fatalf("expected CoarseYes response, got: %v", pResp1.Response)
	}

	// 10. SubmitCompetiosAttendanceResponse a second time (RSVP update path) -> hits line 395
	pResp2, err := svc.SubmitCompetiosAttendanceResponse(ctx, pInv1.AttendanceInvitationID, "acc-1", participation.CoarseNo, now)
	if err != nil {
		t.Fatalf("SubmitCompetiosAttendanceResponse update: %v", err)
	}
	if pResp2.Response == nil || *pResp2.Response != participation.CoarseNo {
		t.Fatalf("expected CoarseNo response, got: %v", pResp2.Response)
	}

	// 11. AuthorizeInvitationSubmission: spaceID/happeningID mismatch -> hits line 416
	if err := svc.AuthorizeInvitationSubmission(ctx, "wrong-space", "hap-1", string(pInv1.AttendanceInvitationID), "acc-1"); !errors.Is(err, ErrAttendanceNotFound) {
		t.Fatalf("expected ErrAttendanceNotFound on space mismatch, got: %v", err)
	}

	// 12. AuthorizeInvitationSubmission: matching space/happening, correct account -> succeeds
	if err := svc.AuthorizeInvitationSubmission(ctx, "sp1", "hap-1", string(pInv1.AttendanceInvitationID), "acc-1"); err != nil {
		t.Fatalf("expected auth success, got: %v", err)
	}

	// 13. AuthorizeInvitationSubmission: account mismatch -> hits line 435 (ErrAttendanceForbidden)
	if err := svc.AuthorizeInvitationSubmission(ctx, "sp1", "hap-1", string(pInv1.AttendanceInvitationID), "wrong-acc"); !errors.Is(err, ErrAttendanceForbidden) {
		t.Fatalf("expected ErrAttendanceForbidden on wrong account, got: %v", err)
	}

	// 14. RevokeAttendanceInvitationCommand: invitation not found -> hits line 307
	cmdRevokeMissing := facade4eventius.RevokeAttendanceInvitationCommand{
		RequestID: "cmd-rev-missing", AttendanceEventID: p1.AttendanceEventID,
		AttendanceInvitationID: "no-such-inv", CompetiosEventKey: "ck-1",
		CompetiosTournamentKey: "tournament", CompetiosCompetitionKey: "competition",
		CompetiosEntryKey: "entry", CompetiosRegistrationKey: "registration",
		CompetiosInviteeKey: facade4eventius.CompetiosInviteeKey("inv-1"), CompetiosEntryLifecycleRevision: "revision-1",
		Reason: "test",
	}
	if _, err := svc.RevokeAttendanceInvitationCommand(ctx, principal, cmdRevokeMissing); !errors.Is(err, ErrAttendanceNotFound) {
		t.Fatalf("expected ErrAttendanceNotFound on missing invitation, got: %v", err)
	}

	// 15. CancelAttendanceEventCommand: event not found -> hits line 341
	cmdCancelMissing := facade4eventius.CancelAttendanceEventCommand{
		RequestID: "cmd-can-missing", AttendanceEventID: "no-such-evt",
		CompetiosEventKey: "ck-1", Reason: "test",
	}
	if _, err := svc.CancelAttendanceEventCommand(ctx, principal, cmdCancelMissing); !errors.Is(err, ErrAttendanceNotFound) {
		t.Fatalf("expected ErrAttendanceNotFound on missing event, got: %v", err)
	}

	// 16. CancelAttendanceEventCommand: bad principal -> hits line 328
	if _, err := svc.CancelAttendanceEventCommand(ctx, "bad-principal", cmdCancelMissing); err == nil {
		t.Fatal("expected error on bad principal")
	}

	// 17. RevokeAttendanceInvitationCommand happy path -> revokes invitation
	cmdRevoke := facade4eventius.RevokeAttendanceInvitationCommand{
		RequestID: "cmd-rev-1", AttendanceEventID: p1.AttendanceEventID,
		AttendanceInvitationID: pInv1.AttendanceInvitationID, CompetiosEventKey: "ck-1",
		CompetiosTournamentKey: "tournament", CompetiosCompetitionKey: "competition",
		CompetiosEntryKey: "entry", CompetiosRegistrationKey: "registration",
		CompetiosInviteeKey: facade4eventius.CompetiosInviteeKey("inv-1"), CompetiosEntryLifecycleRevision: "revision-1",
		Reason: "withdrawn",
	}
	pRevoked, err := svc.RevokeAttendanceInvitationCommand(ctx, principal, cmdRevoke)
	if err != nil {
		t.Fatalf("RevokeAttendanceInvitationCommand: %v", err)
	}
	if pRevoked.InvitationState != facade4eventius.AttendanceInvitationRevoked {
		t.Fatalf("expected InvitationRevoked, got: %v", pRevoked.InvitationState)
	}

	// 18. authorize revoked invitation -> hits line 432
	if err := svc.AuthorizeInvitationSubmission(ctx, "sp1", "hap-1", string(pInv1.AttendanceInvitationID), "acc-1"); !errors.Is(err, ErrAttendanceNotFound) {
		t.Fatalf("expected ErrAttendanceNotFound for revoked invitation, got: %v", err)
	}

	// 19. loadInvitation direct: not found and event not found
	if _, _, err := svc.loadInvitation(ctx, "non-existent-inv"); !errors.Is(err, ErrAttendanceNotFound) {
		t.Fatalf("expected ErrAttendanceNotFound on loadInvitation, got: %v", err)
	}

	// 20. Mock-based tests for remaining store error paths in competios_attendance.go
	testErr := errors.New("simulated error")

	// 20a. ensureCanonicalInvitation: invitations.Get returns non-NotFound error (line 224)
	mockInvStore := mockAttendanceInvStore{getErr: testErr}
	svcWithInvErr := NewCompetiosAttendanceWithStores(
		svc.repository, staticCalendarVerifier{}, mockInvStore, svc.links, svc.rsvps,
		func() time.Time { return now }, func() string { return "id" },
	)
	evtRec := attendanceEventRecord{
		CompetiosEventKey: "ck-1",
		AttendanceEventID: p1.AttendanceEventID,
		CalendarEvent:     facade4eventius.CalendarEventRef{SpaceID: "sp1", HappeningID: "hap-1"},
	}
	invRec := attendanceInvitationRecord{
		InvitationID:      "inv-err",
		AttendanceEventID: p1.AttendanceEventID,
		Invitee: attendanceInviteeTuple{
			CompetiosTournamentKey:          "tournament",
			CompetiosCompetitionKey:         "competition",
			CompetiosEntryKey:               "entry",
			CompetiosRegistrationKey:        "registration",
			CompetiosInviteeKey:             "inv-1",
			CompetiosEntryLifecycleRevision: "revision-1",
		},
		Responder: facade4eventius.AttendanceResponderRef{AccountID: "acc-1"},
	}
	if err := svcWithInvErr.ensureCanonicalInvitation(ctx, evtRec, invRec); !errors.Is(err, testErr) {
		t.Fatalf("expected testErr from ensureCanonicalInvitation, got: %v", err)
	}

	// 20b. GetAttendanceInviteeStatus: repository.GetEvent error (line 271)
	mockRepo := &mockAttendanceRepo{getEventErr: testErr}
	svcWithRepoErr := NewCompetiosAttendanceWithStores(
		mockRepo, staticCalendarVerifier{}, svc.invitations, svc.links, svc.rsvps,
		func() time.Time { return now }, func() string { return "id" },
	)
	reqStatus := facade4eventius.GetAttendanceInviteeStatusRequest{
		CompetiosEventKey:               "ck-1",
		CompetiosTournamentKey:          "tournament",
		CompetiosCompetitionKey:         "competition",
		CompetiosEntryKey:               "entry",
		CompetiosRegistrationKey:        "registration",
		CompetiosInviteeKey:             "inv-1",
		CompetiosEntryLifecycleRevision: "revision-1",
	}
	if _, err := svcWithRepoErr.GetAttendanceInviteeStatus(ctx, "competios", reqStatus); !errors.Is(err, testErr) {
		t.Fatalf("expected testErr from GetAttendanceInviteeStatus, got: %v", err)
	}

	// 20c. replay: repository.GetCommandBinding returns non-NotFound error (line 365)
	mockRepo.getBindingErr = testErr
	if _, _, err := svcWithRepoErr.replay(ctx, "competios", "r", facade4eventius.AttendanceCommandEnsureEvent, "fp"); !errors.Is(err, testErr) {
		t.Fatalf("expected testErr from replay, got: %v", err)
	}

	// 20d. RevokeAttendanceInvitationCommand: tx errors (lines 304, 311, 314, 321)
	// Line 304: tx.GetInvitationByID error
	mockRepo.runCommandFn = func(ctx context.Context, principal, requestID string, op facade4eventius.AttendanceCommandOperation, fp facade4eventius.AttendanceCommandPayloadFingerprint, mutate attendanceMutation) (facade4eventius.AttendanceStatusProjection, error) {
		return mutate(ctx, mockAttendanceTx{getInvByIDErr: testErr})
	}
	if _, err := svcWithRepoErr.RevokeAttendanceInvitationCommand(ctx, "competios", cmdRevoke); !errors.Is(err, testErr) {
		t.Fatalf("expected getInvByIDErr, got: %v", err)
	}

	// Line 311: tx.GetEventByID error
	mockRepo.runCommandFn = func(ctx context.Context, principal, requestID string, op facade4eventius.AttendanceCommandOperation, fp facade4eventius.AttendanceCommandPayloadFingerprint, mutate attendanceMutation) (facade4eventius.AttendanceStatusProjection, error) {
		return mutate(ctx, mockAttendanceTx{
			getInvByIDRec:   invRec,
			getInvByIDFound: true,
			getEventByIDErr: testErr,
		})
	}
	if _, err := svcWithRepoErr.RevokeAttendanceInvitationCommand(ctx, "competios", cmdRevoke); !errors.Is(err, testErr) {
		t.Fatalf("expected getEventByIDErr, got: %v", err)
	}

	// Line 314: tx.GetEventByID not found
	mockRepo.runCommandFn = func(ctx context.Context, principal, requestID string, op facade4eventius.AttendanceCommandOperation, fp facade4eventius.AttendanceCommandPayloadFingerprint, mutate attendanceMutation) (facade4eventius.AttendanceStatusProjection, error) {
		return mutate(ctx, mockAttendanceTx{
			getInvByIDRec:     invRec,
			getInvByIDFound:   true,
			getEventByIDFound: false,
		})
	}
	if _, err := svcWithRepoErr.RevokeAttendanceInvitationCommand(ctx, "competios", cmdRevoke); !errors.Is(err, ErrAttendanceNotFound) {
		t.Fatalf("expected ErrAttendanceNotFound, got: %v", err)
	}

	// Line 321: tx.PutInvitation error
	invRecForRevoke := invRec
	invRecForRevoke.InvitationID = cmdRevoke.AttendanceInvitationID
	mockRepo.runCommandFn = func(ctx context.Context, principal, requestID string, op facade4eventius.AttendanceCommandOperation, fp facade4eventius.AttendanceCommandPayloadFingerprint, mutate attendanceMutation) (facade4eventius.AttendanceStatusProjection, error) {
		return mutate(ctx, mockAttendanceTx{
			getInvByIDRec:     invRecForRevoke,
			getInvByIDFound:   true,
			getEventByIDRec:   evtRec,
			getEventByIDFound: true,
			putInvErr:         testErr,
		})
	}
	if _, err := svcWithRepoErr.RevokeAttendanceInvitationCommand(ctx, "competios", cmdRevoke); !errors.Is(err, testErr) {
		t.Fatalf("expected putInvErr, got: %v", err)
	}

	// 20e. CancelAttendanceEventCommand: tx errors (lines 338, 350)
	cmdCancel := facade4eventius.CancelAttendanceEventCommand{
		RequestID: "cmd-can-1", AttendanceEventID: p1.AttendanceEventID,
		CompetiosEventKey: "ck-1", Reason: "cancelled",
	}
	// Line 338: tx.GetEventByID error
	mockRepo.runCommandFn = func(ctx context.Context, principal, requestID string, op facade4eventius.AttendanceCommandOperation, fp facade4eventius.AttendanceCommandPayloadFingerprint, mutate attendanceMutation) (facade4eventius.AttendanceStatusProjection, error) {
		return mutate(ctx, mockAttendanceTx{getEventByIDErr: testErr})
	}
	if _, err := svcWithRepoErr.CancelAttendanceEventCommand(ctx, "competios", cmdCancel); !errors.Is(err, testErr) {
		t.Fatalf("expected getEventByIDErr, got: %v", err)
	}

	// Line 350: tx.PutEvent error
	mockRepo.runCommandFn = func(ctx context.Context, principal, requestID string, op facade4eventius.AttendanceCommandOperation, fp facade4eventius.AttendanceCommandPayloadFingerprint, mutate attendanceMutation) (facade4eventius.AttendanceStatusProjection, error) {
		return mutate(ctx, mockAttendanceTx{
			getEventByIDRec:   evtRec,
			getEventByIDFound: true,
			putEventErr:       testErr,
		})
	}
	if _, err := svcWithRepoErr.CancelAttendanceEventCommand(ctx, "competios", cmdCancel); !errors.Is(err, testErr) {
		t.Fatalf("expected putEventErr, got: %v", err)
	}

	// 20f. SubmitCompetiosAttendanceResponse: rsvps.Get error, rsvps.Create error, rsvps.Update error (lines 389, 392, 395)
	reqInv2 := makeReqInv("req-inv-2", p1.AttendanceEventID, "inv-2")
	pInv2, err := svc.EnsureAttendanceInviteeInvitation(ctx, principal, reqInv2)
	if err != nil {
		t.Fatalf("EnsureAttendanceInviteeInvitation 2: %v", err)
	}

	mockRsvps := &mockAttendanceRsvpStore{getErr: testErr}
	svcWithRsvpErr := NewCompetiosAttendanceWithStores(
		svc.repository, staticCalendarVerifier{}, svc.invitations, svc.links, mockRsvps,
		func() time.Time { return now }, func() string { return "id" },
	)
	if _, err := svcWithRsvpErr.SubmitCompetiosAttendanceResponse(ctx, pInv2.AttendanceInvitationID, "acc-1", participation.CoarseYes, now); !errors.Is(err, testErr) {
		t.Fatalf("expected testErr from rsvps.Get, got: %v", err)
	}

	// rsvps.Get returns ErrRsvpNotFound, rsvps.Create fails (line 392)
	mockRsvps.getErr = ErrRsvpNotFound
	mockRsvps.createErr = testErr
	if _, err := svcWithRsvpErr.SubmitCompetiosAttendanceResponse(ctx, pInv2.AttendanceInvitationID, "acc-1", participation.CoarseYes, now); !errors.Is(err, testErr) {
		t.Fatalf("expected createErr from rsvps.Create, got: %v", err)
	}

	// rsvps.Get returns nil, rsvps.Update fails (line 395)
	mockRsvps.getErr = nil
	mockRsvps.updateErr = testErr
	if _, err := svcWithRsvpErr.SubmitCompetiosAttendanceResponse(ctx, pInv2.AttendanceInvitationID, "acc-1", participation.CoarseYes, now); !errors.Is(err, testErr) {
		t.Fatalf("expected updateErr from rsvps.Update, got: %v", err)
	}

	// 20g. AuthorizeInvitationSubmission and authorize: repo errors (lines 409, 413, 425, 429)
	mockRepo.getInvByIDErr = testErr
	if err := svcWithRepoErr.AuthorizeInvitationSubmission(ctx, "sp1", "hap-1", "inv-id", "acc-1"); !errors.Is(err, testErr) {
		t.Fatalf("expected getInvByIDErr, got: %v", err)
	}

	mockRepo.getInvByIDErr = nil
	mockRepo.getInvByIDRec = invRec
	mockRepo.getEventByIDErr = testErr
	if err := svcWithRepoErr.AuthorizeInvitationSubmission(ctx, "sp1", "hap-1", "inv-id", "acc-1"); !errors.Is(err, testErr) {
		t.Fatalf("expected getEventByIDErr, got: %v", err)
	}

	if _, _, err := svcWithRepoErr.authorize(ctx, "inv-id", "acc-1"); !errors.Is(err, testErr) {
		t.Fatalf("expected getEventByIDErr in authorize, got: %v", err)
	}

	mockRepo.getInvByIDErr = testErr
	if _, _, err := svcWithRepoErr.authorize(ctx, "inv-id", "acc-1"); !errors.Is(err, testErr) {
		t.Fatalf("expected getInvByIDErr in authorize, got: %v", err)
	}

	// 20i. invitationProjection: rsvps.Get returns non-NotFound error (line 499)
	mockRsvps.getErr = testErr
	if _, err := svcWithRsvpErr.invitationProjection(ctx, evtRec, invRec); !errors.Is(err, testErr) {
		t.Fatalf("expected testErr from invitationProjection, got: %v", err)
	}

	// Clear binding and inv errors so replay doesn't short-circuit
	mockRepo.getBindingErr = nil
	mockRepo.getInvByIDErr = nil

	// 20j. EnsureAttendanceEvent tx errors (lines 100, 114)
	mockRepo.runCommandFn = func(ctx context.Context, principal, requestID string, op facade4eventius.AttendanceCommandOperation, fp facade4eventius.AttendanceCommandPayloadFingerprint, mutate attendanceMutation) (facade4eventius.AttendanceStatusProjection, error) {
		return mutate(ctx, mockAttendanceTx{getEventErr: testErr})
	}
	if _, err := svcWithRepoErr.EnsureAttendanceEvent(ctx, "competios", reqEvt1); !errors.Is(err, testErr) {
		t.Fatalf("expected getEventErr in EnsureAttendanceEvent, got: %v", err)
	}

	mockRepo.runCommandFn = func(ctx context.Context, principal, requestID string, op facade4eventius.AttendanceCommandOperation, fp facade4eventius.AttendanceCommandPayloadFingerprint, mutate attendanceMutation) (facade4eventius.AttendanceStatusProjection, error) {
		return mutate(ctx, mockAttendanceTx{getEventByIDErr: testErr})
	}
	if _, err := svcWithRepoErr.EnsureAttendanceEvent(ctx, "competios", reqEvt1); !errors.Is(err, testErr) {
		t.Fatalf("expected getEventByIDErr in EnsureAttendanceEvent, got: %v", err)
	}

	// 20k. EnsureAttendanceInviteeInvitation tx errors & taken (lines 151, 177, 179, 183)
	// Line 151: tx.GetEventByID error
	mockRepo.runCommandFn = func(ctx context.Context, principal, requestID string, op facade4eventius.AttendanceCommandOperation, fp facade4eventius.AttendanceCommandPayloadFingerprint, mutate attendanceMutation) (facade4eventius.AttendanceStatusProjection, error) {
		return mutate(ctx, mockAttendanceTx{getEventByIDErr: testErr})
	}
	if _, err := svcWithRepoErr.EnsureAttendanceInviteeInvitation(ctx, "competios", reqInv1); !errors.Is(err, testErr) {
		t.Fatalf("expected getEventByIDErr in EnsureAttendanceInviteeInvitation, got: %v", err)
	}

	// Line 167: tx.GetInvitation error
	mockRepo.runCommandFn = func(ctx context.Context, principal, requestID string, op facade4eventius.AttendanceCommandOperation, fp facade4eventius.AttendanceCommandPayloadFingerprint, mutate attendanceMutation) (facade4eventius.AttendanceStatusProjection, error) {
		return mutate(ctx, mockAttendanceTx{
			getEventByIDRec:   evtRec,
			getEventByIDFound: true,
			getInvErr:         testErr,
		})
	}
	if _, err := svcWithRepoErr.EnsureAttendanceInviteeInvitation(ctx, "competios", reqInv1); !errors.Is(err, testErr) {
		t.Fatalf("expected getInvErr in EnsureAttendanceInviteeInvitation, got: %v", err)
	}

	// Line 177: tx.GetInvitationByID error
	mockRepo.runCommandFn = func(ctx context.Context, principal, requestID string, op facade4eventius.AttendanceCommandOperation, fp facade4eventius.AttendanceCommandPayloadFingerprint, mutate attendanceMutation) (facade4eventius.AttendanceStatusProjection, error) {
		return mutate(ctx, mockAttendanceTx{
			getEventByIDRec:   evtRec,
			getEventByIDFound: true,
			getInvByIDErr:     testErr,
		})
	}
	if _, err := svcWithRepoErr.EnsureAttendanceInviteeInvitation(ctx, "competios", reqInv1); !errors.Is(err, testErr) {
		t.Fatalf("expected getInvByIDErr in EnsureAttendanceInviteeInvitation, got: %v", err)
	}

	// Line 179: candidate taken
	mockRepo.runCommandFn = func(ctx context.Context, principal, requestID string, op facade4eventius.AttendanceCommandOperation, fp facade4eventius.AttendanceCommandPayloadFingerprint, mutate attendanceMutation) (facade4eventius.AttendanceStatusProjection, error) {
		return mutate(ctx, mockAttendanceTx{
			getEventByIDRec:   evtRec,
			getEventByIDFound: true,
			getInvByIDFound:   true,
		})
	}
	if _, err := svcWithRepoErr.EnsureAttendanceInviteeInvitation(ctx, "competios", reqInv1); !errors.Is(err, facade4eventius.ErrInvalidCompetiosAttendanceRequest) {
		t.Fatalf("expected ErrInvalidCompetiosAttendanceRequest when candidate taken, got: %v", err)
	}

	// Line 183: tx.PutInvitation error
	mockRepo.runCommandFn = func(ctx context.Context, principal, requestID string, op facade4eventius.AttendanceCommandOperation, fp facade4eventius.AttendanceCommandPayloadFingerprint, mutate attendanceMutation) (facade4eventius.AttendanceStatusProjection, error) {
		return mutate(ctx, mockAttendanceTx{
			getEventByIDRec:   evtRec,
			getEventByIDFound: true,
			putInvErr:         testErr,
		})
	}
	if _, err := svcWithRepoErr.EnsureAttendanceInviteeInvitation(ctx, "competios", reqInv1); !errors.Is(err, testErr) {
		t.Fatalf("expected putInvErr in EnsureAttendanceInviteeInvitation, got: %v", err)
	}

	// 20l. loadInvitation error on replay (lines 197, 213)
	mockRepo.getInvByIDErr = nil
	mockRepo.getInvByIDRec = invRec
	mockRepo.getEventByIDErr = testErr
	if _, _, err := svcWithRepoErr.loadInvitation(ctx, "inv-id"); !errors.Is(err, testErr) {
		t.Fatalf("expected getEventByIDErr in loadInvitation, got: %v", err)
	}

	// Replay where command binding exists, so RunCommand returns projection without calling mutate -> hits line 197
	mockRepo.runCommandFn = func(ctx context.Context, principal, requestID string, op facade4eventius.AttendanceCommandOperation, fp facade4eventius.AttendanceCommandPayloadFingerprint, mutate attendanceMutation) (facade4eventius.AttendanceStatusProjection, error) {
		return facade4eventius.AttendanceStatusProjection{AttendanceInvitationID: "inv-id"}, nil
	}
	if _, err := svcWithRepoErr.EnsureAttendanceInviteeInvitation(ctx, "competios", reqInv1); !errors.Is(err, testErr) {
		t.Fatalf("expected testErr on replay loadInvitation failure, got: %v", err)
	}

	// 20m. CancelAttendanceEventCommand: empty principal (line 329)
	if _, err := svc.CancelAttendanceEventCommand(ctx, "", cmdCancel); err == nil {
		t.Fatalf("expected error on empty principal in CancelAttendanceEventCommand")
	}
}

type mockAttendanceInvStore struct {
	InvitationStore
	getErr error
}

func (m mockAttendanceInvStore) Get(ctx context.Context, spaceID, happeningID, invitationID string) (Invitation, error) {
	if m.getErr != nil {
		return Invitation{}, m.getErr
	}
	return m.InvitationStore.Get(ctx, spaceID, happeningID, invitationID)
}

type mockAttendanceRsvpStore struct {
	RsvpStore
	getErr    error
	createErr error
	updateErr error
}

func (m *mockAttendanceRsvpStore) Get(ctx context.Context, spaceID, happeningID, rsvpID string) (Rsvp, error) {
	if m.getErr != nil {
		return Rsvp{}, m.getErr
	}
	return Rsvp{}, nil
}

func (m *mockAttendanceRsvpStore) Create(ctx context.Context, spaceID, happeningID string, rsvp Rsvp) error {
	if m.createErr != nil {
		return m.createErr
	}
	return nil
}

func (m *mockAttendanceRsvpStore) Update(ctx context.Context, spaceID, happeningID string, rsvp Rsvp) error {
	if m.updateErr != nil {
		return m.updateErr
	}
	return nil
}

type mockAttendanceRepo struct {
	getBindingErr   error
	getEventErr     error
	getEventByIDErr error
	getEventByIDRec attendanceEventRecord
	getInvErr       error
	getInvByIDErr   error
	getInvByIDRec   attendanceInvitationRecord
	runCommandFn    func(ctx context.Context, principal, requestID string, op facade4eventius.AttendanceCommandOperation, fp facade4eventius.AttendanceCommandPayloadFingerprint, mutate attendanceMutation) (facade4eventius.AttendanceStatusProjection, error)
}

func (m *mockAttendanceRepo) RunCommand(ctx context.Context, principal, requestID string, op facade4eventius.AttendanceCommandOperation, fp facade4eventius.AttendanceCommandPayloadFingerprint, mutate attendanceMutation) (facade4eventius.AttendanceStatusProjection, error) {
	if m.runCommandFn != nil {
		return m.runCommandFn(ctx, principal, requestID, op, fp, mutate)
	}
	return facade4eventius.AttendanceStatusProjection{}, nil
}

func (m *mockAttendanceRepo) GetCommandBinding(ctx context.Context, principal, requestID string) (facade4eventius.AttendanceCommandBinding, error) {
	if m.getBindingErr != nil {
		return facade4eventius.AttendanceCommandBinding{}, m.getBindingErr
	}
	return facade4eventius.AttendanceCommandBinding{}, ErrAttendanceNotFound
}

func (m *mockAttendanceRepo) GetEvent(ctx context.Context, key facade4eventius.CompetiosEventKey) (attendanceEventRecord, error) {
	if m.getEventErr != nil {
		return attendanceEventRecord{}, m.getEventErr
	}
	return attendanceEventRecord{}, nil
}

func (m *mockAttendanceRepo) GetEventByID(ctx context.Context, id facade4eventius.AttendanceEventID) (attendanceEventRecord, error) {
	if m.getEventByIDErr != nil {
		return attendanceEventRecord{}, m.getEventByIDErr
	}
	return m.getEventByIDRec, nil
}

func (m *mockAttendanceRepo) GetInvitation(ctx context.Context, eventID facade4eventius.AttendanceEventID, invitee attendanceInviteeTuple) (attendanceInvitationRecord, error) {
	if m.getInvErr != nil {
		return attendanceInvitationRecord{}, m.getInvErr
	}
	return attendanceInvitationRecord{}, nil
}

func (m *mockAttendanceRepo) GetInvitationByID(ctx context.Context, id facade4eventius.AttendanceInvitationID) (attendanceInvitationRecord, error) {
	if m.getInvByIDErr != nil {
		return attendanceInvitationRecord{}, m.getInvByIDErr
	}
	return m.getInvByIDRec, nil
}

type mockAttendanceTx struct {
	getEventErr       error
	getEventByIDRec   attendanceEventRecord
	getEventByIDFound bool
	getEventByIDErr   error
	putEventErr       error
	getInvErr         error
	getInvByIDRec     attendanceInvitationRecord
	getInvByIDFound   bool
	getInvByIDErr     error
	putInvErr         error
}

func (t mockAttendanceTx) GetEvent(ctx context.Context, key facade4eventius.CompetiosEventKey) (attendanceEventRecord, bool, error) {
	return attendanceEventRecord{}, false, t.getEventErr
}

func (t mockAttendanceTx) GetEventByID(ctx context.Context, id facade4eventius.AttendanceEventID) (attendanceEventRecord, bool, error) {
	return t.getEventByIDRec, t.getEventByIDFound, t.getEventByIDErr
}

func (t mockAttendanceTx) PutEvent(ctx context.Context, value attendanceEventRecord) error {
	return t.putEventErr
}

func (t mockAttendanceTx) GetInvitation(ctx context.Context, eventID facade4eventius.AttendanceEventID, invitee attendanceInviteeTuple) (attendanceInvitationRecord, bool, error) {
	return attendanceInvitationRecord{}, false, t.getInvErr
}

func (t mockAttendanceTx) GetInvitationByID(ctx context.Context, id facade4eventius.AttendanceInvitationID) (attendanceInvitationRecord, bool, error) {
	return t.getInvByIDRec, t.getInvByIDFound, t.getInvByIDErr
}

func (t mockAttendanceTx) PutInvitation(ctx context.Context, value attendanceInvitationRecord) error {
	return t.putInvErr
}
