package eventius_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/sneat-co/eventius/backend/eventius"
)

// AC: occasion-has-personal-label (personal-events)
//
// Creating a personal-events occasion with a birthday label carries the vertical
// and label onto the backing happening spec, and needs no fields beyond the
// standard create body.
func TestCreateEvent_CarriesVerticalAndLabel(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	srv, _, _, happenings := newTestServerWithHappenings(t, map[string]bool{host + "@" + space: true}, clk)

	resp := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/spaces/"+space+"/events", host, map[string]any{
		"title":    "Sophie's 10th Birthday",
		"start":    time.Date(2026, 7, 1, 17, 0, 0, 0, time.UTC).Format(time.RFC3339),
		"location": "123 Party Lane",
		"vertical": eventius.VerticalPersonalEvents,
		"label":    eventius.LabelBirthday,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create with vertical: expected 201, got %d", resp.StatusCode)
	}
	_ = resp.Body.Close()
	if len(happenings.calls) != 1 {
		t.Fatalf("expected 1 happening create, got %d", len(happenings.calls))
	}
	spec := happenings.calls[0]
	if spec.Vertical != eventius.VerticalPersonalEvents {
		t.Fatalf("happening spec vertical = %q, want %q", spec.Vertical, eventius.VerticalPersonalEvents)
	}
	if spec.Label != eventius.LabelBirthday {
		t.Fatalf("happening spec label = %q, want %q", spec.Label, eventius.LabelBirthday)
	}
}

// An unknown vertical is rejected with 400 (it would not route or select an
// identity mode).
func TestCreateEvent_RejectsUnknownVertical(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	srv, _ := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)

	resp := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/spaces/"+space+"/events", host, map[string]any{
		"title":    "x",
		"location": "y",
		"start":    time.Now().Format(time.RFC3339),
		"vertical": "no-such-vertical",
	})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("unknown vertical: expected 400, got %d", resp.StatusCode)
	}
	_ = resp.Body.Close()
}

// A create without a vertical is a plain engine event (allowed).
func TestCreateEvent_NoVerticalIsAllowed(t *testing.T) {
	const host, space = "hostA", "spaceA"
	clk := &fixedClock{t: time.Date(2026, 6, 18, 12, 0, 0, 0, time.UTC)}
	srv, _ := newTestServer(t, map[string]bool{host + "@" + space: true}, clk)

	resp := doReq(t, http.MethodPost, srv.URL+"/v0/api4eventius/spaces/"+space+"/events", host, map[string]any{
		"title":    "Plain Event",
		"location": "Somewhere",
		"start":    time.Now().Format(time.RFC3339),
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("no-vertical create: expected 201, got %d", resp.StatusCode)
	}
	_ = resp.Body.Close()
}

// AC: vertical-declares-identity-mode (rsvp-express umbrella)
//
// The personal-events vertical declares exactly the anonymous identity mode.
func TestVerticals_PersonalEventsIsAnonymous(t *testing.T) {
	mode, ok := eventius.IdentityModeOf(eventius.VerticalPersonalEvents)
	if !ok {
		t.Fatalf("personal-events must be a known vertical")
	}
	if mode != eventius.IdentityAnonymous {
		t.Fatalf("personal-events identity mode = %q, want anonymous", mode)
	}
}

// The personal-events note maps onto the engine's Comment field, leaving Dietary
// empty (the vertical collapses dietary/comment into one note).
func TestVerticals_PersonalEventsNoteMapsToComment(t *testing.T) {
	dietary, comment := eventius.PersonalEventsNote("bringing a gluten-free cake")
	if dietary != "" {
		t.Fatalf("personal-events note must leave dietary empty, got %q", dietary)
	}
	if comment != "bringing a gluten-free cake" {
		t.Fatalf("personal-events note must map to comment, got %q", comment)
	}
}

func TestVerticals_LookupUnknown(t *testing.T) {
	if eventius.IsKnownVertical("nope") {
		t.Fatal("unknown vertical must not be known")
	}
	if _, ok := eventius.LookupVertical("nope"); ok {
		t.Fatal("LookupVertical must report unknown vertical as not ok")
	}
	if _, ok := eventius.IdentityModeOf("nope"); ok {
		t.Fatal("IdentityModeOf must report unknown vertical as not ok")
	}
	v, ok := eventius.LookupVertical(eventius.VerticalPersonalEvents)
	if !ok || v.ID != eventius.VerticalPersonalEvents {
		t.Fatalf("LookupVertical(personal-events) = %+v, ok=%v", v, ok)
	}
	if len(v.KnownLabels) == 0 {
		t.Fatal("personal-events must declare known labels")
	}
}
