package eventius

import (
	"context"
	"testing"
	"time"
)

// The TODO adapters are deliberate placeholders that gate the deferred
// membership / identity / linkage stacks behind their ports. Their behaviour is
// load-bearing: the membership adapter MUST deny, the identity adapter MUST
// report unauthenticated, and the enricher MUST be a no-op that never errors.
// These tests pin that contract so a future real adapter can't silently change
// the placeholder semantics without a failing test.

func TestNewMembershipTODO_DeniesAllAndNeverErrors(t *testing.T) {
	m := NewMembershipTODO()
	ok, err := m.IsMember(context.Background(), "user-1", "space-1")
	if err != nil {
		t.Fatalf("placeholder membership must not error, got %v", err)
	}
	if ok {
		t.Fatalf("placeholder membership must deny all, got member=true")
	}
}

func TestNewIdentityTODO_IsAlwaysUnauthenticated(t *testing.T) {
	id := NewIdentityTODO()
	userID, ok := id.UserID(context.Background(), "any-bearer-token")
	if ok {
		t.Fatalf("placeholder identity must report unauthenticated, got ok=true")
	}
	if userID != "" {
		t.Fatalf("placeholder identity must return empty userID, got %q", userID)
	}
}

func TestNewGraphEnricherTODO_RecordsNothingAndNeverErrors(t *testing.T) {
	e := NewGraphEnricherTODO()
	if err := e.RecordAttendance(context.Background(), RecordAttendanceRequest{HostSpaceID: "host-space", EventID: "event-1", ResponderUserID: "responder-1"}); err != nil {
		t.Fatalf("placeholder enricher must be a no-op, got %v", err)
	}
}

// NewHandler must substitute production defaults when now/newID are nil and the
// public base URL is empty, leaving caller-supplied values untouched otherwise.
func TestNewHandler_AppliesProductionDefaults(t *testing.T) {
	h := NewHandler(nil, nil, nil, nil, nil,
		NewMembershipTODO(), NewIdentityTODO(), NewGraphEnricherTODO(),
		NewHappeningCreatorTODO(),
		nil, nil, "")
	if h.now == nil {
		t.Fatalf("nil now must default to the wall clock")
	}
	if h.newID == nil {
		t.Fatalf("nil newID must default to randomID")
	}
	// The defaulted newID must produce a randomID-shaped value.
	if id := h.newID(); len(id) != 24 {
		t.Fatalf("defaulted newID = %q (len %d), want a 24-char hex id", id, len(id))
	}
	if h.publicBaseURL != defaultPublicBaseURL {
		t.Fatalf("empty publicBaseURL must default to %q, got %q", defaultPublicBaseURL, h.publicBaseURL)
	}
}

func TestNewHandler_KeepsSuppliedValues(t *testing.T) {
	const base = "https://custom.example"
	wantID := "fixed-id"
	h := NewHandler(nil, nil, nil, nil, nil,
		NewMembershipTODO(), NewIdentityTODO(), NewGraphEnricherTODO(),
		NewHappeningCreatorTODO(),
		func() time.Time { return time.Unix(0, 0) },
		func() string { return wantID },
		base)
	if h.publicBaseURL != base {
		t.Fatalf("supplied publicBaseURL must be kept, got %q", h.publicBaseURL)
	}
	if got := h.newID(); got != wantID {
		t.Fatalf("supplied newID must be kept, got %q want %q", got, wantID)
	}
	if !h.now().Equal(time.Unix(0, 0)) {
		t.Fatalf("supplied now must be kept")
	}
}

// randomID is the production IDGen used when NewHandler is given a nil newID. It
// must yield a 24-char hex string (12 random bytes) and not repeat across calls.
func TestRandomID_FormatAndUniqueness(t *testing.T) {
	const wantLen = 24 // 12 bytes hex-encoded
	seen := make(map[string]bool, 100)
	for i := 0; i < 100; i++ {
		id := randomID()
		if len(id) != wantLen {
			t.Fatalf("randomID length = %d, want %d (id=%q)", len(id), wantLen, id)
		}
		for _, c := range id {
			if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
				t.Fatalf("randomID has non-hex char %q in %q", c, id)
			}
		}
		if seen[id] {
			t.Fatalf("randomID returned a duplicate: %q", id)
		}
		seen[id] = true
	}
}
