package eventus

import (
	"context"
	"errors"
	"testing"
	"time"
)

type fakeMembership struct {
	member bool
	err    error
}

func (f fakeMembership) IsMember(_ context.Context, _, _ string) (bool, error) {
	return f.member, f.err
}

type fakeHappeningCreator struct {
	id                    string
	err                   error
	gotUserID, gotSpaceID string
	gotSpec               HappeningSpec
}

func (f *fakeHappeningCreator) CreateHappening(_ context.Context, userID, spaceID string, spec HappeningSpec) (string, error) {
	f.gotUserID, f.gotSpaceID, f.gotSpec = userID, spaceID, spec
	return f.id, f.err
}

type fakeOverlayStore struct {
	created        bool
	gotHappeningID string
	got            EventOverlay
	err            error
}

func (f *fakeOverlayStore) Create(_ context.Context, happeningID string, o EventOverlay) error {
	f.created, f.gotHappeningID, f.got = true, happeningID, o
	return f.err
}

func fixedClock(t time.Time) Clock { return func() time.Time { return t } }

func TestCreateEvent(t *testing.T) {
	ctx := context.Background()
	spec := HappeningSpec{
		Title:    "Party",
		Start:    time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC),
		Location: "Home",
	}

	t.Run("creates the happening then the overlay", func(t *testing.T) {
		hc := &fakeHappeningCreator{id: "h1"}
		os := &fakeOverlayStore{}
		now := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)

		id, err := CreateEvent(ctx, fakeMembership{member: true}, hc, os, fixedClock(now), "u1", "sp1", spec)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if id != "h1" {
			t.Fatalf("want happeningID h1, got %q", id)
		}
		if hc.gotUserID != "u1" || hc.gotSpaceID != "sp1" || hc.gotSpec.Title != "Party" || hc.gotSpec.Location != "Home" || !hc.gotSpec.Start.Equal(spec.Start) {
			t.Fatalf("happening creator received wrong args: %+v", hc)
		}
		if !os.created || os.gotHappeningID != "h1" {
			t.Fatalf("overlay not created for happening h1: %+v", os)
		}
		if os.got.SpaceID != "sp1" || os.got.CreatedBy != "u1" || !os.got.CreatedAt.Equal(now) {
			t.Fatalf("overlay fields wrong: %+v", os.got)
		}
	})

	t.Run("rejects an empty userID", func(t *testing.T) {
		hc := &fakeHappeningCreator{id: "h1"}
		os := &fakeOverlayStore{}
		_, err := CreateEvent(ctx, fakeMembership{member: true}, hc, os, fixedClock(time.Time{}), "", "sp1", spec)
		if !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("want ErrUnauthorized, got %v", err)
		}
		if hc.gotUserID != "" || os.created {
			t.Fatal("nothing should be created for an unauthenticated caller")
		}
	})

	t.Run("rejects a non-member", func(t *testing.T) {
		hc := &fakeHappeningCreator{id: "h1"}
		os := &fakeOverlayStore{}
		_, err := CreateEvent(ctx, fakeMembership{member: false}, hc, os, fixedClock(time.Time{}), "u1", "sp1", spec)
		if !errors.Is(err, ErrForbidden) {
			t.Fatalf("want ErrForbidden, got %v", err)
		}
		if hc.gotUserID != "" || os.created {
			t.Fatal("nothing should be created for a non-member")
		}
	})

	t.Run("does not write the overlay if happening creation fails", func(t *testing.T) {
		hc := &fakeHappeningCreator{err: errors.New("boom")}
		os := &fakeOverlayStore{}
		_, err := CreateEvent(ctx, fakeMembership{member: true}, hc, os, fixedClock(time.Time{}), "u1", "sp1", spec)
		if err == nil {
			t.Fatal("want an error when happening creation fails")
		}
		if os.created {
			t.Fatal("overlay must not be written when happening creation fails")
		}
	})
}
