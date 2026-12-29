package listeners

import (
	"context"
	"log/slog"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/actions"
	"app/events"
	"app/locales"
	"app/mails"
	"app/models"
)

// NotifyBooked tells the vendor that a user booked them, and confirms the booking to the user by email.
func NotifyBooked(ctx context.Context, e events.AppointmentBooked) error {
	notify(ctx, e.AppointmentID, models.NotificationBooked, models.ByUser, nil)
	confirmBooking(ctx, e.AppointmentID)

	return nil
}

// NotifyRequested tells a vendor who approves bookings that a customer asked for a time.
func NotifyRequested(ctx context.Context, e events.AppointmentRequested) error {
	notify(ctx, e.AppointmentID, models.NotificationRequested, models.ByUser, nil)

	return nil
}

// NotifyAccepted tells the customer that the vendor accepted their request. The email carries the calendar
// links, so it is the confirmation of the booking.
func NotifyAccepted(ctx context.Context, e events.AppointmentAccepted) error {
	notify(ctx, e.AppointmentID, models.NotificationAccepted, models.ByVendor, nil)

	return nil
}

// NotifyRequestEnded tells the customer that their request was declined, or lapsed unanswered.
func NotifyRequestEnded(ctx context.Context, e events.RequestEnded) error {
	kind := models.NotificationDeclined
	if e.Outcome == models.RequestExpired {
		kind = models.NotificationExpired
	}
	notify(ctx, e.AppointmentID, kind, models.ByVendor, nil)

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

// notify records the notification for the party who did not act, then queues their
// email or SMS as they chose. The appointment change is already saved, so failures are
// logged and never returned: the in-app notification comes first because it needs no worker.
func notify(ctx context.Context, appointmentID int64, kind, by string, oldStartsAt *time.Time) {
	appointment, err := model.Query[models.Appointment]().
		WhereEq("id", appointmentID).
		With("vendor", "user", "vendor_customer").
		First(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "notification skipped: appointment not found", "appointment", appointmentID, "error", err)
		return
	}

	data := models.NotificationData{
		CustomerName: appointment.CustomerName(),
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
		// A customer of the vendor who has no account, or who deleted it, has no one to tell.
		if !appointment.User.Reachable() {
			return
		}

		audience, recipientID, to = models.AudienceCustomer, appointment.User.ID, mail.To(*appointment.User)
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

	// The request belongs to whoever acted, so the messages are worded in the recipient's language.
	code, err := locales.Preferred(ctx, recipientID)
	if err != nil {
		slog.ErrorContext(ctx, "recipient language not found", "user", recipientID, "error", err)
	}
	ctx = lang.WithLocale(ctx, code)

	notice := appointmentNotice(ctx, kind, audience, data)
	if audience == models.AudienceCustomer && (kind == models.NotificationRescheduled || kind == models.NotificationAccepted) {
		withCalendar(ctx, &notice, appointment)
	}
	email, smsNumber := channels(ctx, audience, *appointment.Vendor)

	if email {
		if err := to.Queue(ctx, notice); err != nil {
			slog.ErrorContext(ctx, "notification email not queued", "appointment", appointmentID, "error", err)
		}
	}

	if smsNumber != "" {
		actions.SendSMS(ctx, smsNumber, config.From(ctx).App.Name+": "+notice.Line)
	}
}

// channels says how the recipient is told besides the website, which is always on:
// whether to send an email, and the number to text, if any. Customers get an email only.
// A vendor who chose SMS but cannot be texted, because there is no SMS provider yet or
// no usable number, gets the email as well or instead, so no notice is lost.
func channels(ctx context.Context, audience string, vendor models.Vendor) (email bool, smsNumber string) {
	if audience == models.AudienceCustomer {
		return true, ""
	}

	email = vendor.UsesEmail()

	if vendor.UsesSMS() {
		number, err := vendor.SMSNumber(ctx)
		if err != nil || number == "" {
			slog.WarnContext(ctx, "vendor chose SMS but has no usable number, sending email instead", "vendor", vendor.ID, "error", err)

			return true, ""
		}

		smsNumber = number

		// The text is still handed to SendSMS, which only logs it until a provider is set up.
		if !actions.SMSProviderReady(ctx) {
			email = true
		}
	}

	return email, smsNumber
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
	case kind == models.NotificationRequested:
		notice.Heading = lang.Get(ctx, "New booking request")
		subject = lang.Get(ctx, "Booking request: :name, :when", "name", who, "when", when)
		line = lang.Get(ctx, ":name asks for :when. Accept or decline it in your appointments.", "name", who, "when", when)
	case kind == models.NotificationAccepted:
		notice.Heading = lang.Get(ctx, "Request accepted")
		subject = lang.Get(ctx, ":name accepted your request: :when", "name", who, "when", when)
		line = lang.Get(ctx, ":name accepted your request for :when. Your appointment is booked.", "name", who, "when", when)
	case kind == models.NotificationDeclined:
		notice.Heading = lang.Get(ctx, "Request declined")
		subject = lang.Get(ctx, ":name declined your request", "name", who)
		line = lang.Get(ctx, ":name could not take your request for :when.", "name", who, "when", when)
	case kind == models.NotificationExpired:
		notice.Heading = lang.Get(ctx, "Request expired")
		subject = lang.Get(ctx, "Your request with :name expired", "name", who)
		line = lang.Get(ctx, ":name did not answer your request for :when in time, so it was cancelled.", "name", who, "when", when)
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

// noteFor keeps the customer's note only for a booking or a request, the notices that carry it.
func noteFor(kind string, note *string) *string {
	if (kind != models.NotificationBooked && kind != models.NotificationRequested) || note == nil || *note == "" {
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

// withEmailLinks adds the links that confirm or cancel the appointment from the email: confirm while a vendor-booked
// appointment waits for the customer, cancel while the vendor's cutoff still lets the customer change it.
// A link that cannot be built is logged and left out: the email still names the appointment.
func withEmailLinks(ctx context.Context, notice *mails.AppointmentNotice, appointment models.Appointment, vendor models.Vendor) {
	link := func(action string) string {
		url, err := actions.EmailLink(ctx, appointment, action)
		if err != nil {
			slog.ErrorContext(ctx, "email link not built", "appointment", appointment.ID, "action", action, "error", err)
		}

		return url
	}

	if appointment.BookedBy == models.BookedByVendor && appointment.ConfirmedAt == nil {
		notice.ConfirmURL = link(actions.EmailLinkConfirm)
		notice.ConfirmLabel = lang.Get(ctx, "Confirm appointment")
	}
	if vendor.CustomerMayChange(date.Now(ctx), appointment.StartsAt) {
		notice.CancelURL = link(actions.EmailLinkCancel)
		notice.CancelLabel = lang.Get(ctx, "Cancel appointment")
	}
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
