package eventius

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/sneat-co/ext-eventius/backend/facade4eventius"
)

var (
	// ErrInvalidRequest identifies malformed application commands.
	ErrInvalidRequest = errors.New("invalid eventius request")
	// ErrDependencyUnavailable identifies a required application port that could
	// not complete an operation.
	ErrDependencyUnavailable = errors.New("eventius dependency unavailable")
	// ErrConflict identifies reuse of an idempotency key with different intent.
	ErrConflict = errors.New("eventius request conflict")
	// ErrClosed identifies an event or invitation whose response lifecycle has
	// ended.
	ErrClosed = errors.New("eventius resource is closed")
)

// MutationDisposition describes whether an idempotent write created state,
// changed existing state, or reused the already-committed result.
type MutationDisposition string

const (
	MutationCreated   MutationDisposition = "created"
	MutationChanged   MutationDisposition = "changed"
	MutationUnchanged MutationDisposition = "unchanged"
	MutationReused    MutationDisposition = "reused"
)

// EventMutation is returned by the canonical Happening port.
type EventMutation struct {
	Event       facade4eventius.Event
	Disposition MutationDisposition
}

// InviteMutation is returned by the canonical Invitus invitation port.
type InviteMutation struct {
	Invite      facade4eventius.Invite
	Disposition MutationDisposition
}

// ResponseMutation is returned by the canonical Invitus response port.
type ResponseMutation struct {
	Response    facade4eventius.Response
	Disposition MutationDisposition
}

// EventHappeningPort is Eventius's consumer-owned boundary to canonical
// Calendarius Happenings. Implementations must operate only on kind=event
// Happenings and must never create a second Event record.
type EventHappeningPort interface {
	CreateEvent(ctx context.Context, actorUserID string, request facade4eventius.CreateEventRequest) (EventMutation, error)
	UpdateEvent(ctx context.Context, actorUserID string, request facade4eventius.UpdateEventRequest) (EventMutation, error)
	GetEvent(ctx context.Context, actorUserID, spaceID, eventID string) (facade4eventius.Event, error)
	ListEvents(ctx context.Context, actorUserID, spaceID string) ([]facade4eventius.Event, error)
}

// InvitationPort is Eventius's consumer-owned boundary to canonical Invitus
// Invite and InviteResponse records.
type InvitationPort interface {
	CreateInvite(ctx context.Context, actorUserID string, request facade4eventius.CreateInviteRequest) (InviteMutation, error)
	GetInvitation(ctx context.Context, actorUserID, inviteID string) (facade4eventius.InvitationContext, error)
	Respond(ctx context.Context, actorUserID string, request facade4eventius.RespondRequest) (ResponseMutation, error)
	ListResponses(ctx context.Context, actorUserID, spaceID, eventID string) ([]facade4eventius.Response, error)
}

// Observation is a privacy-safe application-operation measurement.
type Observation struct {
	Operation   string
	Outcome     string
	SpaceID     string
	EventID     string
	Disposition MutationDisposition
	Duration    time.Duration
}

// Observer receives Eventius application measurements. Implementations must
// not block or alter the operation result.
type Observer interface {
	ObserveEventius(context.Context, Observation)
}

type noopObserver struct{}

func (noopObserver) ObserveEventius(context.Context, Observation) {}

// Application implements the platform-neutral Eventius facade.
type Application struct {
	membership  Membership
	events      EventHappeningPort
	invitations InvitationPort
	observer    Observer
	now         func() time.Time
}

var _ facade4eventius.Service = (*Application)(nil)

// ApplicationOption configures an Application.
type ApplicationOption func(*Application)

// WithApplicationObserver adds operation-level observability.
func WithApplicationObserver(observer Observer) ApplicationOption {
	if observer == nil {
		panic("eventius.WithApplicationObserver: nil observer")
	}
	return func(application *Application) {
		application.observer = observer
	}
}

// WithApplicationClock supplies a deterministic clock for tests and latency
// observations.
func WithApplicationClock(now func() time.Time) ApplicationOption {
	if now == nil {
		panic("eventius.WithApplicationClock: nil clock")
	}
	return func(application *Application) {
		application.now = now
	}
}

// NewApplication constructs the Eventius application facade.
func NewApplication(membership Membership, events EventHappeningPort, invitations InvitationPort, options ...ApplicationOption) *Application {
	if membership == nil {
		panic("eventius.NewApplication: nil membership")
	}
	if events == nil {
		panic("eventius.NewApplication: nil event port")
	}
	if invitations == nil {
		panic("eventius.NewApplication: nil invitation port")
	}
	application := &Application{
		membership:  membership,
		events:      events,
		invitations: invitations,
		observer:    noopObserver{},
		now:         time.Now,
	}
	for _, option := range options {
		if option == nil {
			panic("eventius.NewApplication: nil option")
		}
		option(application)
	}
	return application
}

func (a *Application) CreateEvent(ctx context.Context, actorUserID string, request facade4eventius.CreateEventRequest) (event facade4eventius.Event, err error) {
	started := a.now()
	observation := Observation{Operation: "event.create", SpaceID: request.SpaceID}
	defer a.finishObservation(ctx, started, &observation, &err)

	if err = validateActorAndRequestID(actorUserID, request.RequestID); err != nil {
		return
	}
	if request.SpaceID == "" {
		err = invalidField("spaceID", "is required")
		return
	}
	request.Title = strings.TrimSpace(request.Title)
	request.Location = strings.TrimSpace(request.Location)
	request.Description = strings.TrimSpace(request.Description)
	if err = validateEventFields(request.Title, request.Date, request.Time); err != nil {
		return
	}
	if err = a.requireMember(ctx, actorUserID, request.SpaceID); err != nil {
		return
	}
	var mutation EventMutation
	if mutation, err = a.events.CreateEvent(ctx, actorUserID, request); err != nil {
		err = portError("create event happening", err)
		return
	}
	event = mutation.Event
	observation.EventID = event.ID
	observation.Disposition = mutation.Disposition
	if !eventIdentityIsConsistent(event, request.SpaceID, event.ID) || event.CreatedBy != actorUserID {
		err = fmt.Errorf("%w: event port returned inconsistent identity", ErrDependencyUnavailable)
	}
	return
}

func (a *Application) UpdateEvent(ctx context.Context, actorUserID string, request facade4eventius.UpdateEventRequest) (event facade4eventius.Event, err error) {
	started := a.now()
	observation := Observation{Operation: "event.update", SpaceID: request.SpaceID, EventID: request.EventID}
	defer a.finishObservation(ctx, started, &observation, &err)

	if err = validateActorAndRequestID(actorUserID, request.RequestID); err != nil {
		return
	}
	if request.SpaceID == "" || request.EventID == "" {
		err = invalidField("spaceID|eventID", "both are required")
		return
	}
	if request.Title == nil && request.Date == nil && request.Time == nil && request.Location == nil && request.Description == nil {
		err = invalidField("patch", "at least one field is required")
		return
	}
	normalizeOptional(&request.Title)
	normalizeOptional(&request.Location)
	normalizeOptional(&request.Description)
	title, date, timeOfDay := "unchanged", "", ""
	if request.Title != nil {
		title = *request.Title
		if title == "" {
			err = invalidField("title", "must not be empty")
			return
		}
		if len([]rune(title)) > 100 {
			err = invalidField("title", "must be at most 100 characters")
			return
		}
	}
	if request.Date != nil {
		date = *request.Date
	}
	if request.Time != nil {
		timeOfDay = *request.Time
	}
	if err = validateOptionalSchedule(date, timeOfDay); err != nil {
		return
	}
	if err = a.requireMember(ctx, actorUserID, request.SpaceID); err != nil {
		return
	}
	current, loadErr := a.events.GetEvent(ctx, actorUserID, request.SpaceID, request.EventID)
	if loadErr != nil {
		err = portError("get event before update", loadErr)
		return
	}
	if !eventIdentityIsConsistent(current, request.SpaceID, request.EventID) {
		err = fmt.Errorf("%w: event port returned inconsistent identity", ErrDependencyUnavailable)
		return
	}
	if current.Status != facade4eventius.EventStatusActive {
		err = ErrClosed
		return
	}
	var mutation EventMutation
	if mutation, err = a.events.UpdateEvent(ctx, actorUserID, request); err != nil {
		err = portError("update event happening", err)
		return
	}
	event = mutation.Event
	observation.Disposition = mutation.Disposition
	if !eventIdentityIsConsistent(event, request.SpaceID, request.EventID) {
		err = fmt.Errorf("%w: event port returned inconsistent identity", ErrDependencyUnavailable)
	}
	return
}

func (a *Application) GetEvent(ctx context.Context, actorUserID, spaceID, eventID string) (event facade4eventius.Event, err error) {
	started := a.now()
	observation := Observation{Operation: "event.get", SpaceID: spaceID, EventID: eventID}
	defer a.finishObservation(ctx, started, &observation, &err)

	if actorUserID == "" {
		err = ErrUnauthorized
		return
	}
	if spaceID == "" || eventID == "" {
		err = invalidField("spaceID|eventID", "both are required")
		return
	}
	if err = a.requireMember(ctx, actorUserID, spaceID); err != nil {
		return
	}
	event, err = a.events.GetEvent(ctx, actorUserID, spaceID, eventID)
	if err != nil {
		err = portError("get event happening", err)
	} else if !eventIdentityIsConsistent(event, spaceID, eventID) {
		err = fmt.Errorf("%w: event port returned inconsistent identity", ErrDependencyUnavailable)
	}
	return
}

func (a *Application) ListEvents(ctx context.Context, actorUserID, spaceID string) (events []facade4eventius.Event, err error) {
	started := a.now()
	observation := Observation{Operation: "event.list", SpaceID: spaceID}
	defer a.finishObservation(ctx, started, &observation, &err)

	if actorUserID == "" {
		err = ErrUnauthorized
		return
	}
	if spaceID == "" {
		err = invalidField("spaceID", "is required")
		return
	}
	if err = a.requireMember(ctx, actorUserID, spaceID); err != nil {
		return
	}
	events, err = a.events.ListEvents(ctx, actorUserID, spaceID)
	if err != nil {
		err = portError("list event happenings", err)
	}
	if events == nil {
		events = []facade4eventius.Event{}
	}
	for _, event := range events {
		if !eventIdentityIsConsistent(event, spaceID, event.ID) {
			err = fmt.Errorf("%w: event port returned inconsistent list identity", ErrDependencyUnavailable)
			return
		}
	}
	return
}

func (a *Application) CreateInvite(ctx context.Context, actorUserID string, request facade4eventius.CreateInviteRequest) (invite facade4eventius.Invite, err error) {
	started := a.now()
	observation := Observation{Operation: "invite.create", SpaceID: request.SpaceID, EventID: request.EventID}
	defer a.finishObservation(ctx, started, &observation, &err)

	if err = validateActorAndRequestID(actorUserID, request.RequestID); err != nil {
		return
	}
	if request.SpaceID == "" || request.EventID == "" {
		err = invalidField("spaceID|eventID", "both are required")
		return
	}
	request.InviteeUserID = strings.TrimSpace(request.InviteeUserID)
	if err = a.requireMember(ctx, actorUserID, request.SpaceID); err != nil {
		return
	}
	targetEvent, targetErr := a.events.GetEvent(ctx, actorUserID, request.SpaceID, request.EventID)
	if targetErr != nil {
		err = portError("get invite target event", targetErr)
		return
	}
	if !eventIdentityIsConsistent(targetEvent, request.SpaceID, request.EventID) {
		err = fmt.Errorf("%w: event port returned inconsistent identity", ErrDependencyUnavailable)
		return
	}
	if targetEvent.Status != facade4eventius.EventStatusActive {
		err = ErrClosed
		return
	}
	var mutation InviteMutation
	if mutation, err = a.invitations.CreateInvite(ctx, actorUserID, request); err != nil {
		err = portError("create invitation", err)
		return
	}
	invite = mutation.Invite
	observation.Disposition = mutation.Disposition
	expectedKind := facade4eventius.InviteKindOpen
	if request.InviteeUserID != "" {
		expectedKind = facade4eventius.InviteKindPersonal
	}
	if invite.ID == "" ||
		invite.SpaceID != request.SpaceID ||
		invite.EventID != request.EventID ||
		invite.CreatedBy != actorUserID ||
		invite.Kind != expectedKind ||
		invite.InviteeUserID != request.InviteeUserID {
		err = fmt.Errorf("%w: invitation port returned inconsistent identity", ErrDependencyUnavailable)
	}
	return
}

func (a *Application) GetInvitation(ctx context.Context, actorUserID, inviteID string) (invitation facade4eventius.InvitationContext, err error) {
	started := a.now()
	observation := Observation{Operation: "invite.get"}
	defer a.finishObservation(ctx, started, &observation, &err)

	if actorUserID == "" {
		err = ErrUnauthorized
		return
	}
	if inviteID == "" {
		err = invalidField("inviteID", "is required")
		return
	}
	invitation, err = a.invitations.GetInvitation(ctx, actorUserID, inviteID)
	if err != nil {
		err = portError("get invitation", err)
		return
	}
	observation.SpaceID = invitation.Invite.SpaceID
	observation.EventID = invitation.Invite.EventID
	err = validateInvitationContext(invitation, actorUserID, inviteID)
	return
}

func (a *Application) Respond(ctx context.Context, actorUserID string, request facade4eventius.RespondRequest) (response facade4eventius.Response, err error) {
	started := a.now()
	observation := Observation{Operation: "rsvp.respond"}
	defer a.finishObservation(ctx, started, &observation, &err)

	if err = validateActorAndRequestID(actorUserID, request.RequestID); err != nil {
		return
	}
	if request.InviteID == "" {
		err = invalidField("inviteID", "is required")
		return
	}
	if !request.Answer.IsValid() {
		err = invalidField("answer", "must be yes, maybe, or no")
		return
	}
	invitation, resolveErr := a.invitations.GetInvitation(ctx, actorUserID, request.InviteID)
	if resolveErr != nil {
		err = portError("resolve invitation before response", resolveErr)
		return
	}
	if err = validateInvitationContext(invitation, actorUserID, request.InviteID); err != nil {
		return
	}
	observation.SpaceID = invitation.Event.SpaceID
	observation.EventID = invitation.Event.ID
	if invitation.Event.Status != facade4eventius.EventStatusActive {
		err = ErrClosed
		return
	}
	var mutation ResponseMutation
	if mutation, err = a.invitations.Respond(ctx, actorUserID, request); err != nil {
		err = portError("record invitation response", err)
		return
	}
	response = mutation.Response
	observation.EventID = response.EventID
	observation.Disposition = mutation.Disposition
	if response.ID == "" ||
		response.InviteID != request.InviteID ||
		response.EventID == "" ||
		response.UserID != actorUserID ||
		response.Answer != request.Answer {
		err = fmt.Errorf("%w: response port returned inconsistent identity", ErrDependencyUnavailable)
	}
	return
}

func (a *Application) ListResponses(ctx context.Context, actorUserID, spaceID, eventID string) (responses []facade4eventius.Response, err error) {
	started := a.now()
	observation := Observation{Operation: "rsvp.list", SpaceID: spaceID, EventID: eventID}
	defer a.finishObservation(ctx, started, &observation, &err)

	if actorUserID == "" {
		err = ErrUnauthorized
		return
	}
	if spaceID == "" || eventID == "" {
		err = invalidField("spaceID|eventID", "both are required")
		return
	}
	if err = a.requireMember(ctx, actorUserID, spaceID); err != nil {
		return
	}
	responses, err = a.invitations.ListResponses(ctx, actorUserID, spaceID, eventID)
	if err != nil {
		err = portError("list invitation responses", err)
	}
	if responses == nil {
		responses = []facade4eventius.Response{}
	}
	for _, response := range responses {
		if response.ID == "" ||
			response.InviteID == "" ||
			response.EventID != eventID ||
			response.UserID == "" ||
			!response.Answer.IsValid() {
			err = fmt.Errorf("%w: response port returned inconsistent list identity", ErrDependencyUnavailable)
			return
		}
	}
	return
}

func eventIdentityIsConsistent(event facade4eventius.Event, spaceID, eventID string) bool {
	return event.ID != "" &&
		event.ID == eventID &&
		event.SpaceID == spaceID &&
		event.CreatedBy != "" &&
		!event.CreatedAt.IsZero() &&
		eventStatusIsValid(event.Status)
}

func eventStatusIsValid(status facade4eventius.EventStatus) bool {
	switch status {
	case facade4eventius.EventStatusActive,
		facade4eventius.EventStatusArchived,
		facade4eventius.EventStatusCancelled:
		return true
	default:
		return false
	}
}

func (a *Application) requireMember(ctx context.Context, actorUserID, spaceID string) error {
	member, err := a.membership.IsMember(ctx, actorUserID, spaceID)
	if err != nil {
		return fmt.Errorf("%w: check space membership: %v", ErrDependencyUnavailable, err)
	}
	if !member {
		return ErrForbidden
	}
	return nil
}

func (a *Application) finishObservation(ctx context.Context, started time.Time, observation *Observation, operationErr *error) {
	observation.Duration = a.now().Sub(started)
	switch {
	case *operationErr == nil:
		observation.Outcome = "succeeded"
	case errors.Is(*operationErr, ErrUnauthorized):
		observation.Outcome = "unauthorized"
	case errors.Is(*operationErr, ErrForbidden):
		observation.Outcome = "forbidden"
	case errors.Is(*operationErr, ErrInvalidRequest):
		observation.Outcome = "invalid"
	case errors.Is(*operationErr, ErrConflict):
		observation.Outcome = "conflict"
	case errors.Is(*operationErr, ErrClosed):
		observation.Outcome = "closed"
	default:
		observation.Outcome = "failed"
	}
	a.observer.ObserveEventius(ctx, *observation)
}

func validateActorAndRequestID(actorUserID, requestID string) error {
	if actorUserID == "" {
		return ErrUnauthorized
	}
	if strings.TrimSpace(requestID) == "" {
		return invalidField("requestID", "is required")
	}
	return nil
}

func validateEventFields(title, date, timeOfDay string) error {
	if title == "" {
		return invalidField("title", "is required")
	}
	if len([]rune(title)) > 100 {
		return invalidField("title", "must be at most 100 characters")
	}
	return validateOptionalSchedule(date, timeOfDay)
}

func validateOptionalSchedule(date, timeOfDay string) error {
	if date != "" {
		parsed, err := time.Parse("2006-01-02", date)
		if err != nil || parsed.Format("2006-01-02") != date {
			return invalidField("date", "must use YYYY-MM-DD")
		}
	}
	if timeOfDay != "" {
		parsed, err := time.Parse("15:04", timeOfDay)
		if err != nil || parsed.Format("15:04") != timeOfDay {
			return invalidField("time", "must use HH:MM")
		}
	}
	return nil
}

func normalizeOptional(value **string) {
	if *value == nil {
		return
	}
	normalized := strings.TrimSpace(**value)
	*value = &normalized
}

func invalidField(field, message string) error {
	return fmt.Errorf("%w: %s %s", ErrInvalidRequest, field, message)
}

func portError(operation string, err error) error {
	switch {
	case errors.Is(err, ErrUnauthorized),
		errors.Is(err, ErrForbidden),
		errors.Is(err, ErrInvalidRequest),
		errors.Is(err, ErrConflict),
		errors.Is(err, ErrClosed),
		errors.Is(err, ErrNotFound):
		return fmt.Errorf("%s: %w", operation, err)
	default:
		return fmt.Errorf("%w: %s: %w", ErrDependencyUnavailable, operation, err)
	}
}

func validateInvitationContext(
	invitation facade4eventius.InvitationContext,
	actorUserID, inviteID string,
) error {
	if invitation.Invite.ID != inviteID ||
		!eventIdentityIsConsistent(invitation.Event, invitation.Invite.SpaceID, invitation.Invite.EventID) {
		return fmt.Errorf("%w: invitation context has inconsistent identity", ErrDependencyUnavailable)
	}
	if invitation.Response != nil &&
		(invitation.Response.ID == "" ||
			invitation.Response.InviteID != inviteID ||
			invitation.Response.EventID != invitation.Event.ID ||
			invitation.Response.UserID != actorUserID ||
			!invitation.Response.Answer.IsValid()) {
		return fmt.Errorf("%w: invitation response has inconsistent identity", ErrDependencyUnavailable)
	}
	return nil
}
