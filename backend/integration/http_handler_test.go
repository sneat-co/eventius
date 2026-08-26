package integration

import (
	"context"
	"testing"

	"github.com/sneat-co/sneat-ext-contracts/eventius/facade4eventius"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
)

type scheduledEventVerifier struct{}

func (scheduledEventVerifier) VerifyCalendarEvent(context.Context, facade4eventius.CalendarEventRef) error {
	return nil
}

func TestNewCompetiosAttendanceServiceUsesHostCalendarVerifier(t *testing.T) {
	service := NewCompetiosAttendanceService(sneatcoretesting.NewMemoryDB(), HTTPDeps{CalendarEvents: scheduledEventVerifier{}})
	status, err := service.EnsureAttendanceEvent(context.Background(), "competios-provider", facade4eventius.EnsureAttendanceEventRequest{
		RequestID: "outbox-1", CompetiosEventKey: "event-1",
		CalendarEvent: facade4eventius.CalendarEventRef{SpaceID: "space-1", HappeningID: "happening-1"},
	})
	if err != nil || status.AttendanceEventID != "happening-1" {
		t.Fatalf("production provider wiring = %#v, %v", status, err)
	}
}

func TestNewHTTPHandlerWiresCompetiosInvitationAuthorization(t *testing.T) {
	if handler := NewHTTPHandler(sneatcoretesting.NewMemoryDB(), HTTPDeps{CalendarEvents: scheduledEventVerifier{}}); handler == nil {
		t.Fatal("expected HTTP handler")
	}
}
