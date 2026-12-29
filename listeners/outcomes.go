package listeners

import (
	"context"
	"log/slog"

	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/events"
	"app/locales"
	"app/mails"
	"app/models"
)

// NotifyClosed tells the customer how their appointment was closed, on the website and by email.
// "Done" asks for a review of the vendor. "Not shown up" says how many of those the customer has,
// and that their account is blocked when this one reached the limit.
func NotifyClosed(ctx context.Context, e events.AppointmentClosed) error {
	appointment, err := model.Query[models.Appointment]().
		WhereEq("id", e.AppointmentID).
		With("vendor", "user").
		First(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "closing notice skipped: appointment not found", "appointment", e.AppointmentID, "error", err)
		return nil
	}

	// A customer of the vendor who has no account has no one to tell.
	if !appointment.User.Reachable() {
		return nil
	}

	data := models.NotificationData{
		CustomerName: appointment.User.Name,
		VendorName:   appointment.Vendor.Name,
		VendorID:     appointment.VendorID,
		StartsAt:     appointment.StartsAt.UTC(),
		Timezone:     zoneOf(*appointment.Vendor),
		Blocked:      e.Blocked,
	}

	kind := models.NotificationCompleted
	if e.Outcome == models.AppointmentNoShow {
		kind = models.NotificationNoShow

		data.NoShows, err = model.Query[models.Appointment]().
			WhereEq("user_id", appointment.User.ID).
			WhereEq("status", models.AppointmentNoShow).
			Count(ctx)
		if err != nil {
			slog.ErrorContext(ctx, "no-show count failed", "user", appointment.User.ID, "error", err)
		}
	}

	err = model.Create(ctx, &models.Notification{
		UserID:        appointment.User.ID,
		Type:          kind,
		Audience:      models.AudienceCustomer,
		AppointmentID: &appointment.ID,
		Data:          db.NewJSON(data),
	})
	if err != nil {
		slog.ErrorContext(ctx, "closing notification not saved", "appointment", appointment.ID, "error", err)
	}

	code, err := locales.Preferred(ctx, appointment.User.ID)
	if err != nil {
		slog.ErrorContext(ctx, "customer language not found", "user", appointment.User.ID, "error", err)
	}
	ctx = lang.WithLocale(ctx, code)

	if err := mail.To(*appointment.User).Queue(ctx, closingNotice(ctx, kind, appointment.ID, data)); err != nil {
		slog.ErrorContext(ctx, "closing email not queued", "appointment", appointment.ID, "error", err)
	}

	return nil
}

func closingNotice(ctx context.Context, kind string, appointmentID int64, data models.NotificationData) mails.AppointmentNotice {
	when := moment(data.StartsAt, data.Timezone)

	if kind == models.NotificationCompleted {
		return mails.AppointmentNotice{
			Subject:             lang.Get(ctx, "How was your appointment with :name?", "name", data.VendorName),
			Heading:             lang.Get(ctx, "Tell us how it went"),
			Line:                lang.Get(ctx, "Your appointment with :name on :when is done. Please submit a review about the service you got.", "name", data.VendorName, "when", when),
			Button:              lang.Get(ctx, "Review :name", "name", data.VendorName),
			ReviewAppointmentID: appointmentID,
		}
	}

	line := lang.Get(ctx, "Your appointment with :name on :when was closed because you did not show up. That is :count of :limit, and your account is blocked after :limit.", "name", data.VendorName, "when", when, "count", data.NoShows, "limit", models.NoShowLimit)
	if data.Blocked {
		line = lang.Get(ctx, "Your appointment with :name on :when was closed because you did not show up. You have not shown up to :limit appointments, so your account has been blocked.", "name", data.VendorName, "when", when, "limit", models.NoShowLimit)
	}

	return mails.AppointmentNotice{
		Subject: lang.Get(ctx, "Your appointment with :name was closed: not shown up", "name", data.VendorName),
		Heading: lang.Get(ctx, "Appointment closed"),
		Line:    line,
		Button:  lang.Get(ctx, "View my appointments"),
	}
}
