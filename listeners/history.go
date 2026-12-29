package listeners

import (
	"context"
	"log/slog"
	"time"

	"go.laravel.com/model"

	"app/events"
	"app/models"
)

// remember adds to an appointment's history. The change it describes is already saved, so a failure is only logged.
func remember(ctx context.Context, appointmentID int64, actor, action string, oldStartsAt, newStartsAt *time.Time) {
	if err := models.RecordEvent(ctx, appointmentID, actor, action, oldStartsAt, newStartsAt); err != nil {
		slog.ErrorContext(ctx, "appointment history not saved", "appointment", appointmentID, "action", action, "error", err)
	}
}

// startsAt is when the appointment is now, in UTC, or nil when it cannot be read.
func startsAt(ctx context.Context, appointmentID int64) *time.Time {
	appointment, err := model.Find[models.Appointment](ctx, appointmentID)
	if err != nil {
		slog.ErrorContext(ctx, "appointment history skipped: appointment not found", "appointment", appointmentID, "error", err)
		return nil
	}

	at := appointment.StartsAt.UTC()

	return &at
}

// RememberBooked adds a customer's online booking to the history.
func RememberBooked(ctx context.Context, e events.AppointmentBooked) error {
	remember(ctx, e.AppointmentID, models.ActorUser, models.EventBooked, nil, startsAt(ctx, e.AppointmentID))

	return nil
}

// RememberBookedByVendor adds a booking the vendor made for a customer who phoned.
func RememberBookedByVendor(ctx context.Context, e events.AppointmentBookedByVendor) error {
	remember(ctx, e.AppointmentID, models.ActorVendor, models.EventBooked, nil, startsAt(ctx, e.AppointmentID))

	return nil
}

// RememberRequested adds a customer's request to a vendor who approves bookings.
func RememberRequested(ctx context.Context, e events.AppointmentRequested) error {
	remember(ctx, e.AppointmentID, models.ActorUser, models.EventRequested, nil, startsAt(ctx, e.AppointmentID))

	return nil
}

// RememberAccepted adds the vendor's acceptance of a request.
func RememberAccepted(ctx context.Context, e events.AppointmentAccepted) error {
	remember(ctx, e.AppointmentID, models.ActorVendor, models.EventAccepted, nil, nil)

	return nil
}

// RememberRequestEnded adds a request the vendor declined, or one that lapsed unanswered.
func RememberRequestEnded(ctx context.Context, e events.RequestEnded) error {
	actor, action := models.ActorVendor, models.EventDeclined
	if e.Outcome == models.RequestExpired {
		actor, action = models.ActorSystem, models.EventExpired
	}
	at := e.StartsAt
	remember(ctx, e.AppointmentID, actor, action, &at, nil)

	return nil
}

// RememberRescheduled adds a move to the history, with where it was and where it went.
func RememberRescheduled(ctx context.Context, e events.AppointmentRescheduled) error {
	old := e.OldStartsAt.UTC()
	remember(ctx, e.AppointmentID, e.By, models.EventRescheduled, &old, startsAt(ctx, e.AppointmentID))

	return nil
}

// RememberCancelled adds a cancellation, with the time that was given up.
func RememberCancelled(ctx context.Context, e events.AppointmentCancelled) error {
	remember(ctx, e.AppointmentID, e.By, models.EventCancelled, startsAt(ctx, e.AppointmentID), nil)

	return nil
}

// RememberClosed adds the vendor's record of what happened at the appointment.
func RememberClosed(ctx context.Context, e events.AppointmentClosed) error {
	remember(ctx, e.AppointmentID, models.ActorVendor, e.Outcome, startsAt(ctx, e.AppointmentID), nil)

	return nil
}

// RememberReminder adds the reminder the customer asked for.
func RememberReminder(ctx context.Context, e events.AppointmentReminderDue) error {
	remember(ctx, e.AppointmentID, models.ActorSystem, models.EventReminded, startsAt(ctx, e.AppointmentID), nil)

	return nil
}
