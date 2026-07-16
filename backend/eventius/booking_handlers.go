package eventius

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"
)

// BookingHandler wires the booking HTTP endpoints. It is registered alongside
// the main Handler. All operations require membership of the space.
type BookingHandler struct {
	bookings   BookingStore
	locks      ReservationLockStore
	contacts   ContactCreator
	expander   AvailabilityExpander
	membership Membership
	identity   UserIdentity
	now        Clock
	newID      IDGen
}

// NewBookingHandler builds a BookingHandler.
func NewBookingHandler(
	bookings BookingStore,
	locks ReservationLockStore,
	contacts ContactCreator,
	expander AvailabilityExpander,
	membership Membership,
	identity UserIdentity,
	now Clock,
	newID IDGen,
) *BookingHandler {
	if now == nil {
		now = time.Now
	}
	if newID == nil {
		newID = randomID
	}
	return &BookingHandler{
		bookings:   bookings,
		locks:      locks,
		contacts:   contacts,
		expander:   expander,
		membership: membership,
		identity:   identity,
		now:        now,
		newID:      newID,
	}
}

// Register mounts the booking routes onto mux.
func (h *BookingHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /v0/api4eventius/spaces/{spaceID}/bookings", h.createBooking)
	mux.HandleFunc("POST /v0/api4eventius/spaces/{spaceID}/bookings/{bookingID}/confirm", h.confirmBooking)
	mux.HandleFunc("POST /v0/api4eventius/spaces/{spaceID}/bookings/{bookingID}/cancel", h.cancelBooking)
	mux.HandleFunc("GET /v0/api4eventius/spaces/{spaceID}/assets/{assetID}/availability", h.queryAvailability)
}

type createBookingRequestBody struct {
	AssetID             string    `json:"assetID"`
	ScheduleHappeningID string    `json:"scheduleHappeningID"`
	OccurrenceStart     time.Time `json:"occurrenceStart"`
	CustomerContactID   string    `json:"customerContactID,omitempty"`
	WalkInName          string    `json:"walkInName,omitempty"`
	WalkInEmail         string    `json:"walkInEmail,omitempty"`
	PaymentTermsRef     string    `json:"paymentTermsRef,omitempty"`
	Capacity            int       `json:"capacity,omitempty"`
}

func (h *BookingHandler) requireBookingMember(w http.ResponseWriter, r *http.Request, spaceID string) bool {
	token := r.Header.Get("Authorization")
	if len(token) > 7 && token[:7] == "Bearer " {
		token = token[7:]
	}
	userID, ok := h.identity.UserID(r.Context(), token)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "missing or invalid bearer token")
		return false
	}
	member, err := h.membership.IsMember(r.Context(), userID, spaceID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "membership check failed")
		return false
	}
	if !member {
		writeError(w, http.StatusForbidden, "forbidden", "caller is not a member of the space")
		return false
	}
	return true
}

func (h *BookingHandler) createBooking(w http.ResponseWriter, r *http.Request) {
	spaceID := r.PathValue("spaceID")
	if !h.requireBookingMember(w, r, spaceID) {
		return
	}
	var body createBookingRequestBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	req := CreateBookingRequest{
		SpaceID:             spaceID,
		AssetID:             body.AssetID,
		ScheduleHappeningID: body.ScheduleHappeningID,
		OccurrenceStart:     body.OccurrenceStart,
		CustomerContactID:   body.CustomerContactID,
		PaymentTermsRef:     body.PaymentTermsRef,
		Capacity:            body.Capacity,
	}
	if body.WalkInName != "" {
		req.WalkInCustomer = &ContactSpec{Name: body.WalkInName, Email: body.WalkInEmail}
	}
	b, err := CreateBooking(r.Context(), req, h.newID, h.now, h.locks, h.bookings, h.contacts, nil, nil)
	if errors.Is(err, ErrCapacityExceeded) {
		writeError(w, http.StatusConflict, "capacity_exceeded", "slot is fully booked")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "failed to create booking")
		return
	}
	writeJSON(w, http.StatusCreated, b)
}

func (h *BookingHandler) confirmBooking(w http.ResponseWriter, r *http.Request) {
	spaceID := r.PathValue("spaceID")
	bookingID := r.PathValue("bookingID")
	if !h.requireBookingMember(w, r, spaceID) {
		return
	}
	b, err := ConfirmBooking(r.Context(), spaceID, bookingID, h.now, h.bookings, nil)
	if errors.Is(err, ErrBookingNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "booking not found")
		return
	}
	if errors.Is(err, ErrIllegalTransition) {
		writeError(w, http.StatusConflict, "illegal_transition", "booking cannot be confirmed from its current status")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "failed to confirm booking")
		return
	}
	writeJSON(w, http.StatusOK, b)
}

func (h *BookingHandler) cancelBooking(w http.ResponseWriter, r *http.Request) {
	spaceID := r.PathValue("spaceID")
	bookingID := r.PathValue("bookingID")
	if !h.requireBookingMember(w, r, spaceID) {
		return
	}
	b, err := CancelBooking(r.Context(), spaceID, bookingID, h.now, h.locks, h.bookings, nil, nil)
	if errors.Is(err, ErrBookingNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "booking not found")
		return
	}
	if errors.Is(err, ErrIllegalTransition) {
		writeError(w, http.StatusConflict, "illegal_transition", "booking cannot be cancelled from its current status")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "failed to cancel booking")
		return
	}
	writeJSON(w, http.StatusOK, b)
}

func (h *BookingHandler) queryAvailability(w http.ResponseWriter, r *http.Request) {
	spaceID := r.PathValue("spaceID")
	assetID := r.PathValue("assetID")
	if !h.requireBookingMember(w, r, spaceID) {
		return
	}
	fromStr := r.URL.Query().Get("from")
	toStr := r.URL.Query().Get("to")
	var from, to time.Time
	var err error
	if fromStr != "" {
		from, err = time.Parse(time.RFC3339, fromStr)
		if err != nil {
			writeError(w, http.StatusBadRequest, "bad_request", "invalid from date (RFC3339 required)")
			return
		}
	} else {
		from = h.now()
	}
	if toStr != "" {
		to, err = time.Parse(time.RFC3339, toStr)
		if err != nil {
			writeError(w, http.StatusBadRequest, "bad_request", "invalid to date (RFC3339 required)")
			return
		}
	} else {
		to = from.Add(30 * 24 * time.Hour)
	}
	results, err := QueryAvailability(r.Context(), spaceID, assetID, from, to, h.expander, h.locks)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "failed to query availability")
		return
	}
	writeJSON(w, http.StatusOK, results)
}
