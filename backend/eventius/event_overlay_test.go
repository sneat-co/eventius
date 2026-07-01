package eventius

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

func TestCreateEvent(t *testing.T) {
	ctx := context.Background()
	spec := HappeningSpec{
		Title:    "Party",
		Start:    time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC),
		Location: "Home",
	}

	t.Run("creates the happening and returns its id", func(t *testing.T) {
		hc := &fakeHappeningCreator{id: "h1"}

		id, err := CreateEvent(ctx, fakeMembership{member: true}, hc, "u1", "sp1", spec)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if id != "h1" {
			t.Fatalf("want happeningID h1, got %q", id)
		}
		if hc.gotUserID != "u1" || hc.gotSpaceID != "sp1" || hc.gotSpec.Title != "Party" || hc.gotSpec.Location != "Home" || !hc.gotSpec.Start.Equal(spec.Start) {
			t.Fatalf("happening creator received wrong args: %+v", hc)
		}
	})

	t.Run("rejects an empty userID", func(t *testing.T) {
		hc := &fakeHappeningCreator{id: "h1"}
		_, err := CreateEvent(ctx, fakeMembership{member: true}, hc, "", "sp1", spec)
		if !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("want ErrUnauthorized, got %v", err)
		}
		if hc.gotUserID != "" {
			t.Fatal("nothing should be created for an unauthenticated caller")
		}
	})

	t.Run("rejects a non-member", func(t *testing.T) {
		hc := &fakeHappeningCreator{id: "h1"}
		_, err := CreateEvent(ctx, fakeMembership{member: false}, hc, "u1", "sp1", spec)
		if !errors.Is(err, ErrForbidden) {
			t.Fatalf("want ErrForbidden, got %v", err)
		}
		if hc.gotUserID != "" {
			t.Fatal("nothing should be created for a non-member")
		}
	})

	t.Run("propagates a happening creation error", func(t *testing.T) {
		hc := &fakeHappeningCreator{err: errors.New("boom")}
		_, err := CreateEvent(ctx, fakeMembership{member: true}, hc, "u1", "sp1", spec)
		if err == nil {
			t.Fatal("want an error when happening creation fails")
		}
	})
}
