package listeners

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/lang"
	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/calendar"
	"app/locales"
	"app/mails"
	"app/models"
)

// confirmBooking emails the customer who booked online a confirmation with calendar links.
// It is only an email: the customer has just seen the booking on the website. Failures are logged.
func confirmBooking(ctx context.Context, appointmentID int64) {
	appointment, err := model.Query[models.Appointment]().
		WhereEq("id", appointmentID).
		With("vendor", "user").
		First(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "confirmation skipped: appointment not found", "appointment", appointmentID, "error", err)
		return
	}

	if !appointment.User.Reachable() {
		return
	}

	code, err := locales.Preferred(ctx, appointment.User.ID)
	if err != nil {
		slog.ErrorContext(ctx, "customer language not found", "user", appointment.User.ID, "error", err)
	}
	ctx = lang.WithLocale(ctx, code)

	when := moment(appointment.StartsAt.UTC(), zoneOf(*appointment.Vendor))
	notice := mails.AppointmentNotice{
		Subject: lang.Get(ctx, "Appointment confirmed: :name, :when", "name", appointment.Vendor.Name, "when", when),
		Heading: lang.Get(ctx, "Appointment confirmed"),
		Line:    lang.Get(ctx, "Your appointment with :name is booked for :when.", "name", appointment.Vendor.Name, "when", when),
		Button:  lang.Get(ctx, "View my appointments"),
	}
	if appointment.Note != nil {
		notice.Note = *appointment.Note
	}
	withCalendar(ctx, &notice, appointment)

	if err := mail.To(*appointment.User).Queue(ctx, notice); err != nil {
		slog.ErrorContext(ctx, "confirmation email not queued", "appointment", appointmentID, "error", err)
	}
}

// withCalendar adds the appointment's calendar entry to a notice. The appointment's vendor must be loaded.
func withCalendar(ctx context.Context, notice *mails.AppointmentNotice, appointment models.Appointment) {
	vendor := *appointment.Vendor

	var place []string
	for _, part := range []*string{vendor.Street, vendor.Area, vendor.City} {
		if part != nil && *part != "" {
			place = append(place, *part)
		}
	}

	event := calendar.Event{
		UID:      fmt.Sprintf("appointment-%d@%s", appointment.ID, uidHost(ctx)),
		Sequence: appointment.Revision,
		Modified: appointment.UpdatedAt,
		Title:    lang.Get(ctx, "Appointment with :name", "name", vendor.Name),
		Location: strings.Join(place, ", "),
		StartsAt: appointment.StartsAt.UTC(),
		EndsAt:   appointment.EndsAt.UTC(),
	}
	if appointment.Note != nil {
		event.Description = *appointment.Note
	}

	notice.Calendar = &event
	notice.AddToCalendar = lang.Get(ctx, "Add to calendar")
}

func uidHost(ctx context.Context) string {
	if parsed, err := url.Parse(config.From(ctx).App.URL); err == nil && parsed.Hostname() != "" {
		return parsed.Hostname()
	}

	return "localhost"
}
