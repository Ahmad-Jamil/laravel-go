package listeners

import (
	"context"
	"log/slog"

	"go.laravel.com/lang"
	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/events"
	"app/locales"
	"app/mails"
	"app/models"
)

// RemindCustomer emails the customer a reminder of their appointment, in their language,
// with the time in the vendor's zone. A failure is logged: the reminder is already claimed and is not retried.
func RemindCustomer(ctx context.Context, e events.AppointmentReminderDue) error {
	appointment, err := model.Query[models.Appointment]().
		WhereEq("id", e.AppointmentID).
		With("vendor", "user").
		First(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "reminder skipped: appointment not found", "appointment", e.AppointmentID, "error", err)
		return nil
	}

	if !appointment.User.Reachable() {
		return nil
	}

	code, err := locales.Preferred(ctx, appointment.User.ID)
	if err != nil {
		slog.ErrorContext(ctx, "customer language not found", "user", appointment.User.ID, "error", err)
	}
	ctx = lang.WithLocale(ctx, code)

	when := moment(appointment.StartsAt.UTC(), zoneOf(*appointment.Vendor))
	name := appointment.Vendor.Name

	reminder := mails.AppointmentNotice{
		Subject: lang.Get(ctx, "Reminder: :name, :when", "name", name, "when", when),
		Heading: lang.Get(ctx, "Appointment reminder"),
		Line:    lang.Get(ctx, "You have an appointment with :name on :when.", "name", name, "when", when),
		Button:  lang.Get(ctx, "View my appointments"),
	}
	if appointment.Note != nil {
		reminder.Note = *appointment.Note
	}
	withEmailLinks(ctx, &reminder, appointment, *appointment.Vendor)

	if err := mail.To(*appointment.User).Queue(ctx, reminder); err != nil {
		slog.ErrorContext(ctx, "reminder email not queued", "appointment", e.AppointmentID, "error", err)
	}

	return nil
}
