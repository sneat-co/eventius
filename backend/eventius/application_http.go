package eventius

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/sneat-co/ext-eventius/backend/facade4eventius"
)

// ApplicationHTTPHandler exposes the platform-neutral facade without
// reimplementing Eventius rules in HTTP handlers.
type ApplicationHTTPHandler struct {
	service  facade4eventius.Service
	identity UserIdentity
}

func NewApplicationHTTPHandler(service facade4eventius.Service, identity UserIdentity) *ApplicationHTTPHandler {
	if service == nil {
		panic("eventius.NewApplicationHTTPHandler: nil service")
	}
	if identity == nil {
		panic("eventius.NewApplicationHTTPHandler: nil identity")
	}
	return &ApplicationHTTPHandler{service: service, identity: identity}
}

func (h *ApplicationHTTPHandler) Register(mux *http.ServeMux) {
	// v1 is the facade-aligned Events vertical. v0 is intentionally reserved
	// for the frozen Eventius-MVP handlers, including their legacy-only routes
	// and event/invitation/RSVP persistence model.
	mux.HandleFunc("POST /v1/api4eventius/spaces/{spaceID}/events", h.createEvent)
	mux.HandleFunc("GET /v1/api4eventius/spaces/{spaceID}/events", h.listEvents)
	mux.HandleFunc("GET /v1/api4eventius/spaces/{spaceID}/events/{eventID}", h.getEvent)
	mux.HandleFunc("PUT /v1/api4eventius/spaces/{spaceID}/events/{eventID}", h.updateEvent)
	mux.HandleFunc("POST /v1/api4eventius/spaces/{spaceID}/events/{eventID}/invitations", h.createInvitation)
	mux.HandleFunc("GET /v1/api4eventius/spaces/{spaceID}/events/{eventID}/responses", h.listResponses)
	mux.HandleFunc("GET /v1/api4eventius/invitations/{inviteID}", h.getInvitation)
	mux.HandleFunc("POST /v1/api4eventius/invitations/{inviteID}/responses", h.respond)
}

func (h *ApplicationHTTPHandler) createEvent(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.caller(w, r)
	if !ok {
		return
	}
	var request facade4eventius.CreateEventRequest
	if !decodeApplicationRequest(w, r, &request) {
		return
	}
	request.RequestID = requestID(r, request.RequestID)
	request.SpaceID = r.PathValue("spaceID")
	event, err := h.service.CreateEvent(r.Context(), userID, request)
	if err != nil {
		writeApplicationError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, event)
}

func (h *ApplicationHTTPHandler) updateEvent(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.caller(w, r)
	if !ok {
		return
	}
	var request facade4eventius.UpdateEventRequest
	if !decodeApplicationRequest(w, r, &request) {
		return
	}
	request.RequestID = requestID(r, request.RequestID)
	request.SpaceID = r.PathValue("spaceID")
	request.EventID = r.PathValue("eventID")
	event, err := h.service.UpdateEvent(r.Context(), userID, request)
	if err != nil {
		writeApplicationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, event)
}

func (h *ApplicationHTTPHandler) getEvent(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.caller(w, r)
	if !ok {
		return
	}
	event, err := h.service.GetEvent(r.Context(), userID, r.PathValue("spaceID"), r.PathValue("eventID"))
	if err != nil {
		writeApplicationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, event)
}

func (h *ApplicationHTTPHandler) listEvents(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.caller(w, r)
	if !ok {
		return
	}
	events, err := h.service.ListEvents(r.Context(), userID, r.PathValue("spaceID"))
	if err != nil {
		writeApplicationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, events)
}

func (h *ApplicationHTTPHandler) createInvitation(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.caller(w, r)
	if !ok {
		return
	}
	var request facade4eventius.CreateInviteRequest
	if !decodeApplicationRequest(w, r, &request) {
		return
	}
	request.RequestID = requestID(r, request.RequestID)
	request.SpaceID = r.PathValue("spaceID")
	request.EventID = r.PathValue("eventID")
	invite, err := h.service.CreateInvite(r.Context(), userID, request)
	if err != nil {
		writeApplicationError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, invite)
}

func (h *ApplicationHTTPHandler) getInvitation(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.caller(w, r)
	if !ok {
		return
	}
	invitation, err := h.service.GetInvitation(r.Context(), userID, r.PathValue("inviteID"))
	if err != nil {
		writeApplicationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, invitation)
}

func (h *ApplicationHTTPHandler) respond(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.caller(w, r)
	if !ok {
		return
	}
	var request facade4eventius.RespondRequest
	if !decodeApplicationRequest(w, r, &request) {
		return
	}
	request.RequestID = requestID(r, request.RequestID)
	request.InviteID = r.PathValue("inviteID")
	response, err := h.service.Respond(r.Context(), userID, request)
	if err != nil {
		writeApplicationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func (h *ApplicationHTTPHandler) listResponses(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.caller(w, r)
	if !ok {
		return
	}
	responses, err := h.service.ListResponses(r.Context(), userID, r.PathValue("spaceID"), r.PathValue("eventID"))
	if err != nil {
		writeApplicationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, responses)
}

func (h *ApplicationHTTPHandler) caller(w http.ResponseWriter, r *http.Request) (string, bool) {
	authorization := strings.TrimSpace(r.Header.Get("Authorization"))
	if !strings.HasPrefix(authorization, "Bearer ") {
		writeError(w, http.StatusUnauthorized, "unauthorized", "a bearer token is required")
		return "", false
	}
	userID, ok := h.identity.UserID(r.Context(), strings.TrimSpace(strings.TrimPrefix(authorization, "Bearer ")))
	if !ok || strings.TrimSpace(userID) == "" {
		writeError(w, http.StatusUnauthorized, "unauthorized", "the bearer token is invalid")
		return "", false
	}
	return userID, true
}

func decodeApplicationRequest(w http.ResponseWriter, r *http.Request, value any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return false
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "bad_request", "the request body must contain exactly one JSON value")
		return false
	}
	return true
}

func requestID(r *http.Request, bodyRequestID string) string {
	if value := strings.TrimSpace(r.Header.Get("Idempotency-Key")); value != "" {
		return value
	}
	return strings.TrimSpace(bodyRequestID)
}

func writeApplicationError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrUnauthorized):
		writeError(w, http.StatusUnauthorized, "unauthorized", "authentication is required")
	case errors.Is(err, ErrForbidden):
		writeError(w, http.StatusForbidden, "forbidden", "the operation is not allowed")
	case errors.Is(err, ErrInvalidRequest):
		writeError(w, http.StatusBadRequest, "bad_request", err.Error())
	case errors.Is(err, ErrConflict):
		writeError(w, http.StatusConflict, "conflict", "the idempotency key was already used for another request")
	case errors.Is(err, ErrClosed):
		writeError(w, http.StatusConflict, "closed", "the event or invitation is closed")
	case errors.Is(err, ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "the requested resource was not found")
	default:
		writeError(w, http.StatusServiceUnavailable, "unavailable", "the event service is temporarily unavailable")
	}
}
