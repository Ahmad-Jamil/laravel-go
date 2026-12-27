package actions

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

// reminderHorizon is the longest reminder a customer can ask for, which bounds the appointments worth looking at.
var reminderHorizon = time.Duration(models.ReminderChoices[len(models.ReminderChoices)-1]) * time.Minute

// reminderHandled is the RemindedAt of an appointment that is booked or moved to startsAt: now, when the
// reminder time has already passed, so that no reminder arrives right after the customer made the booking.
func reminderHandled(ctx context.Context, startsAt time.Time, minutes *int) *time.Time {
	if minutes == nil {
		return nil
	}

	now := date.Now(ctx)
	if startsAt.Add(-time.Duration(*minutes) * time.Minute).After(now) {
		return nil
	}

	return &now
}

// SendDueReminders raises AppointmentReminderDue for each booked appointment whose reminder time has come
// and which has not started, and returns how many. An appointment is claimed with RemindedAt before its
// event is raised, so overlapping runs never remind a customer twice.
func SendDueReminders(ctx context.Context) (int, error) {
	now := date.Now(ctx)

	candidates, err := model.Query[models.Appointment]().
		WhereEq("status", models.AppointmentBooked).
		WhereNotNull("reminder_minutes").
		WhereNull("reminded_at").
		WhereGt("starts_at", now).
		WhereLe("starts_at", now.Add(reminderHorizon)).
		Get(ctx)
	if err != nil {
		return 0, err
	}

	sent := 0
	for _, appointment := range candidates {
		if appointment.StartsAt.Add(-time.Duration(*appointment.ReminderMinutes) * time.Minute).After(now) {
			continue
		}

		claimed, err := model.Query[models.Appointment]().
			WhereEq("id", appointment.ID).
			WhereNull("reminded_at").
			Update(ctx, db.Values{"reminded_at": now})
		if err != nil {
			return sent, err
		}
		if claimed == 0 {
			continue
		}

		announce(ctx, events.AppointmentReminderDue{AppointmentID: appointment.ID})
		sent++
	}

	return sent, nil
}
