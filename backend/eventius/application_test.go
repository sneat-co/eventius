package eventius

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/sneat-co/ext-eventius/backend/facade4eventius"
	"github.com/sneat-co/ext-eventius/backend/participation"
)

type applicationMembership struct {
	member bool
	err    error
}

func (m applicationMembership) IsMember(context.Context, string, string) (bool, error) {
	return m.member, m.err
}

type applicationEventPort struct {
	create func(context.Context, string, facade4eventius.CreateEventRequest) (EventMutation, error)
	update func(context.Context, string, facade4eventius.UpdateEventRequest) (EventMutation, error)
	get    func(context.Context, string, string) (facade4eventius.Event, error)
	list   func(context.Context, string) ([]facade4eventius.Event, error)
}

func (p applicationEventPort) CreateEvent(ctx context.Context, actor string, request facade4eventius.CreateEventRequest) (EventMutation, error) {
	if p.create != nil {
		return p.create(ctx, actor, request)
	}
	return EventMutation{Event: facade4eventius.Event{
		ID:          "event-1",
		SpaceID:     request.SpaceID,
		Title:       request.Title,
		Date:        request.Date,
		Time:        request.Time,
		Location:    request.Location,
		Description: request.Description,
		CreatedBy:   actor,
		CreatedAt:   time.Date(2026, 7, 25, 9, 0, 0, 0, time.UTC),
		Status:      facade4eventius.EventStatusActive,
	}, Disposition: MutationCreated}, nil
}

func (p applicationEventPort) UpdateEvent(ctx context.Context, actor string, request facade4eventius.UpdateEventRequest) (EventMutation, error) {
	if p.update != nil {
		return p.update(ctx, actor, request)
	}
	return EventMutation{Event: facade4eventius.Event{
		ID: request.EventID, SpaceID: request.SpaceID, CreatedBy: actor,
		CreatedAt: time.Date(2026, 7, 25, 9, 0, 0, 0, time.UTC), Status: facade4eventius.EventStatusActive,
	}, Disposition: MutationChanged}, nil
}

func (p applicationEventPort) GetEvent(ctx context.Context, _ string, spaceID, eventID string) (facade4eventius.Event, error) {
	if p.get != nil {
		return p.get(ctx, spaceID, eventID)
	}
	return facade4eventius.Event{
		ID: eventID, SpaceID: spaceID, Title: "Picnic", CreatedBy: "creator",
		CreatedAt: time.Date(2026, 7, 25, 9, 0, 0, 0, time.UTC), Status: facade4eventius.EventStatusActive,
	}, nil
}

func (p applicationEventPort) ListEvents(ctx context.Context, _ string, spaceID string) ([]facade4eventius.Event, error) {
	if p.list != nil {
		return p.list(ctx, spaceID)
	}
	return []facade4eventius.Event{{
		ID: "event-1", SpaceID: spaceID, Title: "Picnic", CreatedBy: "creator",
		CreatedAt: time.Date(2026, 7, 25, 9, 0, 0, 0, time.UTC), Status: facade4eventius.EventStatusActive,
	}}, nil
}

type applicationInvitationPort struct {
	create    func(context.Context, string, facade4eventius.CreateInviteRequest) (InviteMutation, error)
	get       func(context.Context, string, string) (facade4eventius.InvitationContext, error)
	respond   func(context.Context, string, facade4eventius.RespondRequest) (ResponseMutation, error)
	responses func(context.Context, string, string) ([]facade4eventius.Response, error)
}

func (p applicationInvitationPort) CreateInvite(ctx context.Context, actor string, request facade4eventius.CreateInviteRequest) (InviteMutation, error) {
	if p.create != nil {
		return p.create(ctx, actor, request)
	}
	return InviteMutation{Invite: facade4eventius.Invite{
		ID: "invite-1", SpaceID: request.SpaceID, EventID: request.EventID, CreatedBy: actor,
		Kind: facade4eventius.InviteKindOpen,
	}, Disposition: MutationCreated}, nil
}

func (p applicationInvitationPort) GetInvitation(ctx context.Context, actor, inviteID string) (facade4eventius.InvitationContext, error) {
	if p.get != nil {
		return p.get(ctx, actor, inviteID)
	}
	return facade4eventius.InvitationContext{
		Invite: facade4eventius.Invite{ID: inviteID, SpaceID: "space-1", EventID: "event-1"},
		Event: facade4eventius.Event{
			ID: "event-1", SpaceID: "space-1", Title: "Picnic",
			CreatedBy: "creator", CreatedAt: time.Date(2026, 7, 25, 9, 0, 0, 0, time.UTC),
			Status: facade4eventius.EventStatusActive,
		},
	}, nil
}

func (p applicationInvitationPort) Respond(ctx context.Context, actor string, request facade4eventius.RespondRequest) (ResponseMutation, error) {
	if p.respond != nil {
		return p.respond(ctx, actor, request)
	}
	return ResponseMutation{Response: facade4eventius.Response{
		ID: "response-1", InviteID: request.InviteID, EventID: "event-1", UserID: actor, Answer: request.Answer,
	}, Disposition: MutationCreated}, nil
}

func (p applicationInvitationPort) ListResponses(ctx context.Context, _ string, spaceID, eventID string) ([]facade4eventius.Response, error) {
	if p.responses != nil {
		return p.responses(ctx, spaceID, eventID)
	}
	return []facade4eventius.Response{{
		ID: "response-1", InviteID: "invite-1", EventID: eventID, UserID: "guest", Answer: participation.CoarseYes,
	}}, nil
}

type applicationObserver struct {
	observations []Observation
}

func (o *applicationObserver) ObserveEventius(_ context.Context, observation Observation) {
	o.observations = append(o.observations, observation)
}

func newTestApplication(membership Membership, events EventHappeningPort, invitations InvitationPort, options ...ApplicationOption) *Application {
	if membership == nil {
		membership = applicationMembership{member: true}
	}
	if events == nil {
		events = applicationEventPort{}
	}
	if invitations == nil {
		invitations = applicationInvitationPort{}
	}
	return NewApplication(membership, events, invitations, options...)
}

func TestApplicationHappyPathAndObservability(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	observer := new(applicationObserver)
	now := time.Date(2026, 7, 25, 12, 0, 0, 0, time.UTC)
	clockCalls := 0
	clock := func() time.Time {
		result := now.Add(time.Duration(clockCalls) * 5 * time.Millisecond)
		clockCalls++
		return result
	}
	application := newTestApplication(nil, nil, nil, WithApplicationObserver(observer), WithApplicationClock(clock))

	event, err := application.CreateEvent(ctx, "user-1", facade4eventius.CreateEventRequest{
		RequestID: "create-1", SpaceID: "space-1", Title: "  Picnic  ", Date: "2026-08-12",
		Location: "  Park  ", Description: "  Bring food  ",
	})
	if err != nil {
		t.Fatalf("CreateEvent() error = %v", err)
	}
	if event.ID != "event-1" || event.Title != "Picnic" || event.Location != "Park" || event.Description != "Bring food" {
		t.Fatalf("CreateEvent() = %#v", event)
	}

	title, empty := "Updated", ""
	event, err = application.UpdateEvent(ctx, "user-1", facade4eventius.UpdateEventRequest{
		RequestID: "update-1", SpaceID: "space-1", EventID: event.ID, Title: &title, Location: &empty,
	})
	if err != nil || event.ID != "event-1" {
		t.Fatalf("UpdateEvent() = %#v, %v", event, err)
	}
	if _, err = application.GetEvent(ctx, "user-1", "space-1", "event-1"); err != nil {
		t.Fatalf("GetEvent() error = %v", err)
	}
	if events, listErr := application.ListEvents(ctx, "user-1", "space-1"); listErr != nil || len(events) != 1 {
		t.Fatalf("ListEvents() = %#v, %v", events, listErr)
	}

	invite, err := application.CreateInvite(ctx, "user-2", facade4eventius.CreateInviteRequest{
		RequestID: "invite-1", SpaceID: "space-1", EventID: "event-1",
	})
	if err != nil || invite.ID != "invite-1" {
		t.Fatalf("CreateInvite() = %#v, %v", invite, err)
	}
	invitation, err := application.GetInvitation(ctx, "guest-1", invite.ID)
	if err != nil || invitation.Event.ID != "event-1" {
		t.Fatalf("GetInvitation() = %#v, %v", invitation, err)
	}
	response, err := application.Respond(ctx, "guest-1", facade4eventius.RespondRequest{
		RequestID: "respond-1", InviteID: invite.ID, Answer: participation.CoarseMaybe,
	})
	if err != nil || response.Answer != participation.CoarseMaybe {
		t.Fatalf("Respond() = %#v, %v", response, err)
	}
	if responses, listErr := application.ListResponses(ctx, "user-1", "space-1", "event-1"); listErr != nil || len(responses) != 1 {
		t.Fatalf("ListResponses() = %#v, %v", responses, listErr)
	}

	if len(observer.observations) != 8 {
		t.Fatalf("observations = %d, want 8: %#v", len(observer.observations), observer.observations)
	}
	for _, observation := range observer.observations {
		if observation.Outcome != "succeeded" || observation.Duration != 5*time.Millisecond {
			t.Errorf("observation = %#v", observation)
		}
	}
	if observer.observations[0].Disposition != MutationCreated || observer.observations[4].EventID != "event-1" {
		t.Fatalf("mutation observations = %#v", observer.observations)
	}
}

func TestApplicationCreateEventValidationAndFailures(t *testing.T) {
	t.Parallel()
	valid := facade4eventius.CreateEventRequest{RequestID: "request", SpaceID: "space", Title: "Title"}
	dependencyErr := errors.New("database offline")
	tests := []struct {
		name       string
		actor      string
		request    facade4eventius.CreateEventRequest
		membership Membership
		events     EventHappeningPort
		want       error
	}{
		{name: "unauthorized", request: valid, want: ErrUnauthorized},
		{name: "request id", actor: "user", request: facade4eventius.CreateEventRequest{SpaceID: "space", Title: "Title"}, want: ErrInvalidRequest},
		{name: "space", actor: "user", request: facade4eventius.CreateEventRequest{RequestID: "request", Title: "Title"}, want: ErrInvalidRequest},
		{name: "title", actor: "user", request: facade4eventius.CreateEventRequest{RequestID: "request", SpaceID: "space", Title: "  "}, want: ErrInvalidRequest},
		{name: "long title", actor: "user", request: facade4eventius.CreateEventRequest{RequestID: "request", SpaceID: "space", Title: strings.Repeat("x", 101)}, want: ErrInvalidRequest},
		{name: "date", actor: "user", request: facade4eventius.CreateEventRequest{RequestID: "request", SpaceID: "space", Title: "Title", Date: "12-08-2026"}, want: ErrInvalidRequest},
		{name: "time", actor: "user", request: facade4eventius.CreateEventRequest{RequestID: "request", SpaceID: "space", Title: "Title", Time: "7pm"}, want: ErrInvalidRequest},
		{name: "forbidden", actor: "user", request: valid, membership: applicationMembership{}, want: ErrForbidden},
		{name: "membership failure", actor: "user", request: valid, membership: applicationMembership{err: dependencyErr}, want: ErrDependencyUnavailable},
		{
			name: "event port failure", actor: "user", request: valid, want: ErrDependencyUnavailable,
			events: applicationEventPort{create: func(context.Context, string, facade4eventius.CreateEventRequest) (EventMutation, error) {
				return EventMutation{}, dependencyErr
			}},
		},
		{
			name: "inconsistent event identity", actor: "user", request: valid, want: ErrDependencyUnavailable,
			events: applicationEventPort{create: func(context.Context, string, facade4eventius.CreateEventRequest) (EventMutation, error) {
				return EventMutation{Event: facade4eventius.Event{ID: "event", SpaceID: "other"}}, nil
			}},
		},
	}
	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			observer := new(applicationObserver)
			application := newTestApplication(test.membership, test.events, nil, WithApplicationObserver(observer))
			_, err := application.CreateEvent(context.Background(), test.actor, test.request)
			if !errors.Is(err, test.want) {
				t.Fatalf("CreateEvent() error = %v, want %v", err, test.want)
			}
			if len(observer.observations) != 1 || observer.observations[0].Outcome == "" {
				t.Fatalf("observation = %#v", observer.observations)
			}
		})
	}
}

func TestApplicationUpdateEventValidationAndFailures(t *testing.T) {
	t.Parallel()
	empty, badDate, badTime := "", "2026/08/12", "25:00"
	valid := facade4eventius.UpdateEventRequest{
		RequestID: "request", SpaceID: "space", EventID: "event", Location: &empty,
	}
	dependencyErr := errors.New("offline")
	tests := []struct {
		name       string
		actor      string
		request    facade4eventius.UpdateEventRequest
		membership Membership
		events     EventHappeningPort
		want       error
	}{
		{name: "unauthorized", request: valid, want: ErrUnauthorized},
		{name: "request id", actor: "user", request: facade4eventius.UpdateEventRequest{SpaceID: "space", EventID: "event", Location: &empty}, want: ErrInvalidRequest},
		{name: "identity", actor: "user", request: facade4eventius.UpdateEventRequest{RequestID: "request", Location: &empty}, want: ErrInvalidRequest},
		{name: "empty patch", actor: "user", request: facade4eventius.UpdateEventRequest{RequestID: "request", SpaceID: "space", EventID: "event"}, want: ErrInvalidRequest},
		{name: "empty title", actor: "user", request: facade4eventius.UpdateEventRequest{RequestID: "request", SpaceID: "space", EventID: "event", Title: &empty}, want: ErrInvalidRequest},
		{name: "date", actor: "user", request: facade4eventius.UpdateEventRequest{RequestID: "request", SpaceID: "space", EventID: "event", Date: &badDate}, want: ErrInvalidRequest},
		{name: "time", actor: "user", request: facade4eventius.UpdateEventRequest{RequestID: "request", SpaceID: "space", EventID: "event", Time: &badTime}, want: ErrInvalidRequest},
		{name: "forbidden", actor: "user", request: valid, membership: applicationMembership{}, want: ErrForbidden},
		{
			name: "port failure", actor: "user", request: valid, want: ErrDependencyUnavailable,
			events: applicationEventPort{update: func(context.Context, string, facade4eventius.UpdateEventRequest) (EventMutation, error) {
				return EventMutation{}, dependencyErr
			}},
		},
	}
	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			_, err := newTestApplication(test.membership, test.events, nil).UpdateEvent(context.Background(), test.actor, test.request)
			if !errors.Is(err, test.want) {
				t.Fatalf("UpdateEvent() error = %v, want %v", err, test.want)
			}
		})
	}
}

func TestApplicationQueryFailuresAndEmptyLists(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dependencyErr := errors.New("offline")
	application := newTestApplication(nil, applicationEventPort{
		get: func(context.Context, string, string) (facade4eventius.Event, error) {
			return facade4eventius.Event{}, ErrNotFound
		},
		list: func(context.Context, string) ([]facade4eventius.Event, error) {
			return nil, nil
		},
	}, applicationInvitationPort{
		responses: func(context.Context, string, string) ([]facade4eventius.Response, error) {
			return nil, nil
		},
	})
	if _, err := application.GetEvent(ctx, "", "space", "event"); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("GetEvent unauthorized = %v", err)
	}
	if _, err := application.GetEvent(ctx, "user", "", ""); !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("GetEvent invalid = %v", err)
	}
	if _, err := application.GetEvent(ctx, "user", "space", "event"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("GetEvent not found = %v", err)
	}
	if _, err := application.ListEvents(ctx, "", "space"); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("ListEvents unauthorized = %v", err)
	}
	if _, err := application.ListEvents(ctx, "user", ""); !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("ListEvents invalid = %v", err)
	}
	if events, err := application.ListEvents(ctx, "user", "space"); err != nil || events == nil || len(events) != 0 {
		t.Fatalf("ListEvents empty = %#v, %v", events, err)
	}
	if responses, err := application.ListResponses(ctx, "user", "space", "event"); err != nil || responses == nil || len(responses) != 0 {
		t.Fatalf("ListResponses empty = %#v, %v", responses, err)
	}

	failing := newTestApplication(nil, applicationEventPort{
		list: func(context.Context, string) ([]facade4eventius.Event, error) { return nil, dependencyErr },
	}, applicationInvitationPort{
		responses: func(context.Context, string, string) ([]facade4eventius.Response, error) { return nil, dependencyErr },
	})
	if _, err := failing.ListEvents(ctx, "user", "space"); !errors.Is(err, ErrDependencyUnavailable) {
		t.Fatalf("ListEvents dependency = %v", err)
	}
	if _, err := failing.ListResponses(ctx, "", "space", "event"); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("ListResponses unauthorized = %v", err)
	}
	if _, err := failing.ListResponses(ctx, "user", "", ""); !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("ListResponses invalid = %v", err)
	}
	if _, err := failing.ListResponses(ctx, "user", "space", "event"); !errors.Is(err, ErrDependencyUnavailable) {
		t.Fatalf("ListResponses dependency = %v", err)
	}
}

func TestApplicationInvitationAndResponseFailures(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dependencyErr := errors.New("offline")
	validInvite := facade4eventius.CreateInviteRequest{RequestID: "request", SpaceID: "space", EventID: "event"}
	validResponse := facade4eventius.RespondRequest{RequestID: "request", InviteID: "invite", Answer: participation.CoarseYes}

	if _, err := newTestApplication(nil, nil, nil).CreateInvite(ctx, "", validInvite); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("CreateInvite unauthorized = %v", err)
	}
	if _, err := newTestApplication(nil, nil, nil).CreateInvite(ctx, "user", facade4eventius.CreateInviteRequest{}); !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("CreateInvite invalid = %v", err)
	}
	if _, err := newTestApplication(applicationMembership{}, nil, nil).CreateInvite(ctx, "user", validInvite); !errors.Is(err, ErrForbidden) {
		t.Fatalf("CreateInvite forbidden = %v", err)
	}
	missingEvent := applicationEventPort{get: func(context.Context, string, string) (facade4eventius.Event, error) {
		return facade4eventius.Event{}, ErrNotFound
	}}
	if _, err := newTestApplication(nil, missingEvent, nil).CreateInvite(ctx, "user", validInvite); !errors.Is(err, ErrNotFound) {
		t.Fatalf("CreateInvite missing target = %v", err)
	}
	failingInvite := applicationInvitationPort{create: func(context.Context, string, facade4eventius.CreateInviteRequest) (InviteMutation, error) {
		return InviteMutation{}, dependencyErr
	}}
	if _, err := newTestApplication(nil, nil, failingInvite).CreateInvite(ctx, "user", validInvite); !errors.Is(err, ErrDependencyUnavailable) {
		t.Fatalf("CreateInvite dependency = %v", err)
	}
	badInvite := applicationInvitationPort{create: func(context.Context, string, facade4eventius.CreateInviteRequest) (InviteMutation, error) {
		return InviteMutation{Invite: facade4eventius.Invite{ID: "invite", EventID: "other"}}, nil
	}}
	if _, err := newTestApplication(nil, nil, badInvite).CreateInvite(ctx, "user", validInvite); !errors.Is(err, ErrDependencyUnavailable) {
		t.Fatalf("CreateInvite identity = %v", err)
	}

	application := newTestApplication(nil, nil, nil)
	if _, err := application.GetInvitation(ctx, "", "invite"); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("GetInvitation unauthorized = %v", err)
	}
	if _, err := application.GetInvitation(ctx, "user", ""); !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("GetInvitation invalid = %v", err)
	}
	inviteForbidden := applicationInvitationPort{get: func(context.Context, string, string) (facade4eventius.InvitationContext, error) {
		return facade4eventius.InvitationContext{}, ErrForbidden
	}}
	if _, err := newTestApplication(nil, nil, inviteForbidden).GetInvitation(ctx, "user", "invite"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("GetInvitation forbidden = %v", err)
	}
	inconsistentContext := applicationInvitationPort{get: func(context.Context, string, string) (facade4eventius.InvitationContext, error) {
		return facade4eventius.InvitationContext{
			Invite: facade4eventius.Invite{ID: "other", EventID: "event"},
			Event:  facade4eventius.Event{ID: "different"},
		}, nil
	}}
	if _, err := newTestApplication(nil, nil, inconsistentContext).GetInvitation(ctx, "user", "invite"); !errors.Is(err, ErrDependencyUnavailable) {
		t.Fatalf("GetInvitation identity = %v", err)
	}

	if _, err := application.Respond(ctx, "", validResponse); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("Respond unauthorized = %v", err)
	}
	if _, err := application.Respond(ctx, "user", facade4eventius.RespondRequest{}); !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("Respond invalid = %v", err)
	}
	invalidAnswer := validResponse
	invalidAnswer.Answer = participation.Coarse("later")
	if _, err := application.Respond(ctx, "user", invalidAnswer); !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("Respond answer = %v", err)
	}
	failingResponse := applicationInvitationPort{respond: func(context.Context, string, facade4eventius.RespondRequest) (ResponseMutation, error) {
		return ResponseMutation{}, dependencyErr
	}}
	if _, err := newTestApplication(nil, nil, failingResponse).Respond(ctx, "user", validResponse); !errors.Is(err, ErrDependencyUnavailable) {
		t.Fatalf("Respond dependency = %v", err)
	}
	badResponse := applicationInvitationPort{respond: func(context.Context, string, facade4eventius.RespondRequest) (ResponseMutation, error) {
		return ResponseMutation{Response: facade4eventius.Response{ID: "response", InviteID: "other", UserID: "user"}}, nil
	}}
	if _, err := newTestApplication(nil, nil, badResponse).Respond(ctx, "user", validResponse); !errors.Is(err, ErrDependencyUnavailable) {
		t.Fatalf("Respond identity = %v", err)
	}

	respondCalled := false
	closedEvent := applicationInvitationPort{
		get: func(context.Context, string, string) (facade4eventius.InvitationContext, error) {
			return facade4eventius.InvitationContext{
				Invite: facade4eventius.Invite{ID: "invite", SpaceID: "space", EventID: "event"},
				Event: facade4eventius.Event{
					ID: "event", SpaceID: "space", CreatedBy: "host",
					CreatedAt: time.Date(2026, 7, 25, 9, 0, 0, 0, time.UTC),
					Status:    facade4eventius.EventStatusCancelled,
				},
			}, nil
		},
		respond: func(context.Context, string, facade4eventius.RespondRequest) (ResponseMutation, error) {
			respondCalled = true
			return ResponseMutation{}, nil
		},
	}
	if _, err := newTestApplication(nil, nil, closedEvent).Respond(ctx, "user", validResponse); !errors.Is(err, ErrClosed) {
		t.Fatalf("Respond closed event = %v, want ErrClosed", err)
	}
	if respondCalled {
		t.Fatal("closed event reached response mutation port")
	}
}

func TestApplicationConstructorAndHelpers(t *testing.T) {
	t.Parallel()
	assertPanic := func(name string, fn func()) {
		t.Helper()
		t.Run(name, func(t *testing.T) {
			t.Helper()
			defer func() {
				if recover() == nil {
					t.Fatal("expected panic")
				}
			}()
			fn()
		})
	}
	assertPanic("membership", func() { NewApplication(nil, applicationEventPort{}, applicationInvitationPort{}) })
	assertPanic("events", func() { NewApplication(applicationMembership{}, nil, applicationInvitationPort{}) })
	assertPanic("invitations", func() { NewApplication(applicationMembership{}, applicationEventPort{}, nil) })
	assertPanic("option", func() {
		NewApplication(applicationMembership{}, applicationEventPort{}, applicationInvitationPort{}, nil)
	})
	assertPanic("observer", func() { WithApplicationObserver(nil) })
	assertPanic("clock", func() { WithApplicationClock(nil) })

	if err := portError("read", ErrForbidden); !errors.Is(err, ErrForbidden) {
		t.Fatalf("portError forbidden = %v", err)
	}
	dependencyErr := errors.New("offline")
	if err := portError("read", dependencyErr); !errors.Is(err, ErrDependencyUnavailable) || !errors.Is(err, dependencyErr) {
		t.Fatalf("portError dependency = %v", err)
	}
}
