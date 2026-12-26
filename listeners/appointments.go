package listeners

import (
	"context"
	"log/slog"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/events"
	"app/locales"
	"app/mails"
	"app/models"
)

// NotifyBooked tells the vendor that a user booked them.
func NotifyBooked(ctx context.Context, e events.AppointmentBooked) error {
	notify(ctx, e.AppointmentID, models.NotificationBooked, models.ByUser, nil)

	return nil
}

// NotifyRescheduled tells the other party that an appointment was moved.
func NotifyRescheduled(ctx context.Context, e events.AppointmentRescheduled) error {
	notify(ctx, e.AppointmentID, models.NotificationRescheduled, e.By, &e.OldStartsAt)

	return nil
}

// NotifyCancelled tells the other party that an appointment was cancelled.
func NotifyCancelled(ctx context.Context, e events.AppointmentCancelled) error {
	notify(ctx, e.AppointmentID, models.NotificationCancelled, e.By, nil)

	return nil
}

// notify records the notification for the party who did not act, then queues
// their email. The appointment change is already saved, so failures are logged
// and never returned: the in-app notification comes first because it needs no worker.
func notify(ctx context.Context, appointmentID int64, kind, by string, oldStartsAt *time.Time) {
	appointment, err := model.Query[models.Appointment]().
		WhereEq("id", appointmentID).
		With("vendor", "user").
		First(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "notification skipped: appointment not found", "appointment", appointmentID, "error", err)
		return
	}

	data := models.NotificationData{
		CustomerName: appointment.User.Name,
		VendorName:   appointment.Vendor.Name,
		StartsAt:     appointment.StartsAt.UTC(),
		Timezone:     zoneOf(*appointment.Vendor),
		Note:         noteFor(kind, appointment.Note),
	}
	if oldStartsAt != nil {
		old := oldStartsAt.UTC()
		data.OldStartsAt = &old
	}

	// The vendor's side is told about what the user did, the user's side about what the vendor did.
	audience, recipientID, to := models.AudienceVendor, appointment.Vendor.UserID, mail.To(*appointment.Vendor)
	if by == models.ByVendor {
		audience, recipientID, to = models.AudienceCustomer, appointment.UserID, mail.To(*appointment.User)
	}

	err = model.Create(ctx, &models.Notification{
		UserID:        recipientID,
		Type:          kind,
		Audience:      audience,
		AppointmentID: &appointment.ID,
		Data:          db.NewJSON(data),
	})
	if err != nil {
		slog.ErrorContext(ctx, "notification not saved", "appointment", appointmentID, "error", err)
	}

	// The request belongs to whoever acted, so the email is worded in the recipient's language.
	code, err := locales.Preferred(ctx, recipientID)
	if err != nil {
		slog.ErrorContext(ctx, "recipient language not found", "user", recipientID, "error", err)
	}

	err = to.Queue(ctx, appointmentNotice(lang.WithLocale(ctx, code), kind, audience, data))
	if err != nil {
		slog.ErrorContext(ctx, "notification email not queued", "appointment", appointmentID, "error", err)
	}
}

func appointmentNotice(ctx context.Context, kind, audience string, data models.NotificationData) mails.AppointmentNotice {
	when := moment(data.StartsAt, data.Timezone)

	// who is the other party: the customer for a vendor, the vendor for a customer.
	who, subject, line := data.CustomerName, "", ""
	if audience == models.AudienceCustomer {
		who = data.VendorName
	}

	notice := mails.AppointmentNotice{Button: lang.Get(ctx, "View my appointments")}
	if data.Note != nil {
		notice.Note = *data.Note
	}

	switch {
	case kind == models.NotificationBooked:
		notice.Heading = lang.Get(ctx, "New appointment")
		subject = lang.Get(ctx, "New appointment: :name, :when", "name", who, "when", when)
		line = lang.Get(ctx, ":name booked :when.", "name", who, "when", when)
	case kind == models.NotificationRescheduled:
		old := moment(*data.OldStartsAt, data.Timezone)
		notice.Heading = lang.Get(ctx, "Appointment rescheduled")

		if audience == models.AudienceVendor {
			subject = lang.Get(ctx, "Appointment moved: :name, :when", "name", who, "when", when)
			line = lang.Get(ctx, ":name moved their appointment from :old to :when.", "name", who, "old", old, "when", when)
		} else {
			subject = lang.Get(ctx, "Your appointment with :name was moved to :when", "name", who, "when", when)
			line = lang.Get(ctx, ":name moved your appointment from :old to :when.", "name", who, "old", old, "when", when)
		}
	default:
		notice.Heading = lang.Get(ctx, "Appointment cancelled")

		if audience == models.AudienceVendor {
			subject = lang.Get(ctx, "Appointment cancelled: :name, :when", "name", who, "when", when)
			line = lang.Get(ctx, ":name cancelled their appointment on :when.", "name", who, "when", when)
		} else {
			subject = lang.Get(ctx, "Your appointment with :name was cancelled", "name", who)
			line = lang.Get(ctx, ":name cancelled your appointment on :when.", "name", who, "when", when)
		}
	}

	notice.Subject, notice.Line = subject, line

	return notice
}

// noteFor keeps the customer's note only for a booking, the one notice that carries it.
func noteFor(kind string, note *string) *string {
	if kind != models.NotificationBooked || note == nil || *note == "" {
		return nil
	}

	return note
}

func zoneOf(vendor models.Vendor) string {
	if vendor.Timezone != nil {
		return *vendor.Timezone
	}

	return "UTC"
}

// moment is a time in the vendor's zone, such as "2027-03-08 09:00 (Europe/Athens)".
// It has no month names, so it reads the same in every language.
func moment(at time.Time, zone string) string {
	location, err := time.LoadLocation(zone)
	if err != nil {
		location, zone = time.UTC, "UTC"
	}

	return at.In(location).Format("2006-01-02 15:04") + " (" + zone + ")"
}
