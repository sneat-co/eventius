// Copyright 2026 Sneat.app

package integration

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dal-go/dalgo/adapters/dalgo2memory"
	"github.com/sneat-co/eventius/backend/eventius"
	"github.com/sneat-co/ext-eventius/backend/facade4eventius"
)

type httpHandlerMembership struct{}

func (httpHandlerMembership) IsMember(context.Context, string, string) (bool, error) {
	return true, nil
}

type httpHandlerIdentity struct{}

func (httpHandlerIdentity) UserID(_ context.Context, token string) (string, bool) {
	return token, token != ""
}

type httpHandlerApplication struct {
	createRequest facade4eventius.CreateEventRequest
}

func (a *httpHandlerApplication) CreateEvent(_ context.Context, _ string, request facade4eventius.CreateEventRequest) (facade4eventius.Event, error) {
	a.createRequest = request
	return facade4eventius.Event{ID: "canonical-happening", SpaceID: request.SpaceID, Title: request.Title}, nil
}

func (*httpHandlerApplication) UpdateEvent(context.Context, string, facade4eventius.UpdateEventRequest) (facade4eventius.Event, error) {
	return facade4eventius.Event{}, nil
}
func (*httpHandlerApplication) GetEvent(context.Context, string, string, string) (facade4eventius.Event, error) {
	return facade4eventius.Event{}, nil
}
func (*httpHandlerApplication) ListEvents(context.Context, string, string) ([]facade4eventius.Event, error) {
	return nil, nil
}
func (*httpHandlerApplication) CreateInvite(context.Context, string, facade4eventius.CreateInviteRequest) (facade4eventius.Invite, error) {
	return facade4eventius.Invite{}, nil
}
func (*httpHandlerApplication) GetInvitation(context.Context, string, string) (facade4eventius.InvitationContext, error) {
	return facade4eventius.InvitationContext{}, nil
}
func (*httpHandlerApplication) Respond(context.Context, string, facade4eventius.RespondRequest) (facade4eventius.Response, error) {
	return facade4eventius.Response{}, nil
}
func (*httpHandlerApplication) ListResponses(context.Context, string, string, string) ([]facade4eventius.Response, error) {
	return nil, nil
}

// TestNewHTTPHandlerKeepsV0AndAddsV1 proves that installing the canonical
// facade does not replace the frozen Eventius-MVP surface. Slots are a
// representative legacy-only endpoint; v1 creation demonstrates the new
// facade receives the same path-derived identity and idempotency semantics.
func TestNewHTTPHandlerKeepsV0AndAddsV1(t *testing.T) {
	db := dalgo2memory.NewDB()
	application := new(httpHandlerApplication)
	mux := NewHTTPHandler(db, HTTPDeps{
		Membership:  httpHandlerMembership{},
		Identity:    httpHandlerIdentity{},
		Application: application,
	})

	legacySlots := httptest.NewRequest(http.MethodGet,
		"/v0/api4eventius/spaces/space1/events/legacy-event/slots", nil)
	legacySlots.Header.Set("Authorization", "Bearer legacy-member")
	legacyResponse := httptest.NewRecorder()
	mux.ServeHTTP(legacyResponse, legacySlots)
	if legacyResponse.Code != http.StatusOK {
		t.Fatalf("legacy v0 slots status = %d, body=%s", legacyResponse.Code, legacyResponse.Body)
	}

	canonicalCreate := httptest.NewRequest(http.MethodPost,
		"/v1/api4eventius/spaces/space1/events",
		strings.NewReader(`{"requestID":"create-1","title":"Planning picnic"}`))
	canonicalCreate.Header.Set("Authorization", "Bearer canonical-member")
	canonicalResponse := httptest.NewRecorder()
	mux.ServeHTTP(canonicalResponse, canonicalCreate)
	if canonicalResponse.Code != http.StatusCreated {
		t.Fatalf("canonical v1 create status = %d, body=%s", canonicalResponse.Code, canonicalResponse.Body)
	}
	if application.createRequest.SpaceID != "space1" || application.createRequest.RequestID != "create-1" || application.createRequest.Title != "Planning picnic" {
		t.Fatalf("canonical facade request = %+v", application.createRequest)
	}
	if !strings.Contains(canonicalResponse.Body.String(), `"id":"canonical-happening"`) {
		t.Fatalf("canonical v1 response = %s", canonicalResponse.Body)
	}
}

var _ eventius.Membership = httpHandlerMembership{}
var _ eventius.UserIdentity = httpHandlerIdentity{}
var _ facade4eventius.Service = (*httpHandlerApplication)(nil)
