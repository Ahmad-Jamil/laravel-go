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

// NotifyBookedByVendor tells a customer with an account that a vendor booked an appointment for them,
// on the website, and by email when their address is verified, because an unverified address may not be theirs.
// A customer without an account has no one to tell.
func NotifyBookedByVendor(ctx context.Context, e events.AppointmentBookedByVendor) error {
	appointment, err := model.Query[models.Appointment]().
		WhereEq("id", e.AppointmentID).
		With("vendor", "user").
		First(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "notice skipped: appointment not found", "appointment", e.AppointmentID, "error", err)
		return nil
	}

	if !appointment.User.Reachable() {
		return nil
	}

	data := models.NotificationData{
		CustomerName: appointment.User.Name,
		VendorName:   appointment.Vendor.Name,
		VendorID:     appointment.VendorID,
		StartsAt:     appointment.StartsAt.UTC(),
		Timezone:     zoneOf(*appointment.Vendor),
		Note:         appointment.Note,
		ByVendor:     true,
	}

	err = model.Create(ctx, &models.Notification{
		UserID:        appointment.User.ID,
		Type:          models.NotificationBooked,
		Audience:      models.AudienceCustomer,
		AppointmentID: &appointment.ID,
		Data:          db.NewJSON(data),
	})
	if err != nil {
		slog.ErrorContext(ctx, "notification not saved", "appointment", appointment.ID, "error", err)
	}

	if appointment.User.EmailVerifiedAt == nil {
		return nil
	}

	code, err := locales.Preferred(ctx, appointment.User.ID)
	if err != nil {
		slog.ErrorContext(ctx, "customer language not found", "user", appointment.User.ID, "error", err)
	}
	ctx = lang.WithLocale(ctx, code)

	when := moment(data.StartsAt, data.Timezone)
	notice := mails.AppointmentNotice{
		Subject: lang.Get(ctx, "Appointment booked for you: :name, :when", "name", data.VendorName, "when", when),
		Heading: lang.Get(ctx, "New appointment"),
		Line:    lang.Get(ctx, ":name booked an appointment for you on :when. If it is not yours, you can cancel it from your appointments.", "name", data.VendorName, "when", when),
		Button:  lang.Get(ctx, "View my appointments"),
	}
	if appointment.Note != nil {
		notice.Note = *appointment.Note
	}
	withEmailLinks(ctx, &notice, appointment, *appointment.Vendor)

	if err := mail.To(*appointment.User).Queue(ctx, notice); err != nil {
		slog.ErrorContext(ctx, "appointment email not queued", "appointment", appointment.ID, "error", err)
	}

	return nil
}
