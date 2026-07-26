package eventius

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sneat-co/ext-eventius/backend/facade4eventius"
)

type applicationHTTPIdentity struct{}

func (applicationHTTPIdentity) UserID(_ context.Context, token string) (string, bool) {
	return token, token != ""
}

type applicationHTTPService struct {
	createEventRequest  facade4eventius.CreateEventRequest
	createInviteRequest facade4eventius.CreateInviteRequest
	respondRequest      facade4eventius.RespondRequest
	actor               string
	err                 error
}

func (s *applicationHTTPService) CreateEvent(_ context.Context, actor string, request facade4eventius.CreateEventRequest) (facade4eventius.Event, error) {
	s.actor, s.createEventRequest = actor, request
	return facade4eventius.Event{ID: "event-1", SpaceID: request.SpaceID, Title: request.Title}, s.err
}

func (s *applicationHTTPService) UpdateEvent(_ context.Context, actor string, request facade4eventius.UpdateEventRequest) (facade4eventius.Event, error) {
	s.actor = actor
	return facade4eventius.Event{ID: request.EventID, SpaceID: request.SpaceID}, s.err
}

func (s *applicationHTTPService) GetEvent(_ context.Context, actor, spaceID, eventID string) (facade4eventius.Event, error) {
	s.actor = actor
	return facade4eventius.Event{ID: eventID, SpaceID: spaceID}, s.err
}

func (s *applicationHTTPService) ListEvents(_ context.Context, actor, spaceID string) ([]facade4eventius.Event, error) {
	s.actor = actor
	return []facade4eventius.Event{{ID: "event-1", SpaceID: spaceID}}, s.err
}

func (s *applicationHTTPService) CreateInvite(_ context.Context, actor string, request facade4eventius.CreateInviteRequest) (facade4eventius.Invite, error) {
	s.actor, s.createInviteRequest = actor, request
	return facade4eventius.Invite{ID: "invite-1", SpaceID: request.SpaceID, EventID: request.EventID}, s.err
}

func (s *applicationHTTPService) GetInvitation(_ context.Context, actor, inviteID string) (facade4eventius.InvitationContext, error) {
	s.actor = actor
	return facade4eventius.InvitationContext{Invite: facade4eventius.Invite{ID: inviteID}}, s.err
}

func (s *applicationHTTPService) Respond(_ context.Context, actor string, request facade4eventius.RespondRequest) (facade4eventius.Response, error) {
	s.actor, s.respondRequest = actor, request
	return facade4eventius.Response{ID: "response-1", InviteID: request.InviteID, UserID: actor, Answer: request.Answer}, s.err
}

func (s *applicationHTTPService) ListResponses(_ context.Context, actor, _, _ string) ([]facade4eventius.Response, error) {
	s.actor = actor
	return []facade4eventius.Response{}, s.err
}

func TestApplicationHTTPHandlerCreateUsesPathActorAndIdempotencyHeader(t *testing.T) {
	service := new(applicationHTTPService)
	handler := NewApplicationHTTPHandler(service, applicationHTTPIdentity{})
	mux := http.NewServeMux()
	handler.Register(mux)
	request := httptest.NewRequest(
		http.MethodPost,
		"/v1/api4eventius/spaces/space-1/events",
		strings.NewReader(`{"requestID":"body","title":"Planning picnic"}`),
	)
	request.Header.Set("Authorization", "Bearer user-1")
	request.Header.Set("Idempotency-Key", "header-request")
	response := httptest.NewRecorder()

	mux.ServeHTTP(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, body=%s", response.Code, response.Body)
	}
	if service.actor != "user-1" || service.createEventRequest.SpaceID != "space-1" ||
		service.createEventRequest.RequestID != "header-request" ||
		service.createEventRequest.Title != "Planning picnic" {
		t.Fatalf("facade request = actor=%q request=%+v", service.actor, service.createEventRequest)
	}
	if !strings.Contains(response.Body.String(), `"id":"event-1"`) {
		t.Fatalf("response does not use JSON contract tags: %s", response.Body)
	}
}

func TestApplicationHTTPHandlerInvitationAndResponseUseDistinctIDs(t *testing.T) {
	service := new(applicationHTTPService)
	handler := NewApplicationHTTPHandler(service, applicationHTTPIdentity{})
	mux := http.NewServeMux()
	handler.Register(mux)

	inviteRequest := httptest.NewRequest(
		http.MethodPost,
		"/v1/api4eventius/spaces/space-1/events/event-1/invitations",
		strings.NewReader(`{"requestID":"invite-request"}`),
	)
	inviteRequest.Header.Set("Authorization", "Bearer user-1")
	inviteResponse := httptest.NewRecorder()
	mux.ServeHTTP(inviteResponse, inviteRequest)
	if inviteResponse.Code != http.StatusCreated ||
		service.createInviteRequest.EventID != "event-1" ||
		service.createInviteRequest.RequestID != "invite-request" {
		t.Fatalf("invite status=%d request=%+v", inviteResponse.Code, service.createInviteRequest)
	}

	rsvpRequest := httptest.NewRequest(
		http.MethodPost,
		"/v1/api4eventius/invitations/invite-1/responses",
		strings.NewReader(`{"requestID":"response-request","answer":"maybe"}`),
	)
	rsvpRequest.Header.Set("Authorization", "Bearer user-2")
	rsvpResponse := httptest.NewRecorder()
	mux.ServeHTTP(rsvpResponse, rsvpRequest)
	if rsvpResponse.Code != http.StatusOK ||
		service.respondRequest.InviteID != "invite-1" ||
		service.respondRequest.RequestID != "response-request" ||
		service.actor != "user-2" {
		t.Fatalf("response status=%d request=%+v actor=%q", rsvpResponse.Code, service.respondRequest, service.actor)
	}
	if strings.Contains(rsvpResponse.Body.String(), `"id":"event-1"`) ||
		!strings.Contains(rsvpResponse.Body.String(), `"id":"response-1"`) {
		t.Fatalf("response identity was overloaded: %s", rsvpResponse.Body)
	}
}

func TestApplicationHTTPHandlerRejectsAuthMalformedJSONAndMapsErrors(t *testing.T) {
	tests := []struct {
		name       string
		authorized bool
		body       string
		serviceErr error
		wantStatus int
	}{
		{name: "missing auth", body: `{}`, wantStatus: http.StatusUnauthorized},
		{name: "malformed JSON", authorized: true, body: `{`, wantStatus: http.StatusBadRequest},
		{name: "multiple JSON values", authorized: true, body: `{}` + `{}`, wantStatus: http.StatusBadRequest},
		{name: "unknown field", authorized: true, body: `{"unexpected":true}`, wantStatus: http.StatusBadRequest},
		{name: "invalid", authorized: true, body: `{}`, serviceErr: ErrInvalidRequest, wantStatus: http.StatusBadRequest},
		{name: "forbidden", authorized: true, body: `{}`, serviceErr: ErrForbidden, wantStatus: http.StatusForbidden},
		{name: "not found", authorized: true, body: `{}`, serviceErr: ErrNotFound, wantStatus: http.StatusNotFound},
		{name: "closed", authorized: true, body: `{}`, serviceErr: ErrClosed, wantStatus: http.StatusConflict},
		{name: "dependency", authorized: true, body: `{}`, serviceErr: errors.New("down"), wantStatus: http.StatusServiceUnavailable},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service := &applicationHTTPService{err: test.serviceErr}
			handler := NewApplicationHTTPHandler(service, applicationHTTPIdentity{})
			mux := http.NewServeMux()
			handler.Register(mux)
			request := httptest.NewRequest(
				http.MethodPost,
				"/v1/api4eventius/spaces/space-1/events",
				strings.NewReader(test.body),
			)
			if test.authorized {
				request.Header.Set("Authorization", "Bearer user-1")
			}
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)
			if response.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d, body=%s", response.Code, test.wantStatus, response.Body)
			}
		})
	}
}
