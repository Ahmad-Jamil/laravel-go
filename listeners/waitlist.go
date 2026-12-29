package listeners

import (
	"context"
	"log/slog"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/events"
	"app/locales"
	"app/mails"
	"app/models"
)

// waitlistBatch is the most customers told at once about one freed time, so one cancellation cannot flood
// a queue. Waiting customers who cannot be told, because they already hold a time that day or the time is too
// short for their service, are passed over and do not count. Those left over are told by the next time that frees up.
const waitlistBatch = 20

// TellWaitlistOfCancellation tells the customers waiting for the day of a cancelled appointment that a time is free.
func TellWaitlistOfCancellation(ctx context.Context, e events.AppointmentCancelled) error {
	appointment, err := model.Query[models.Appointment]().WhereEq("id", e.AppointmentID).With("vendor").First(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "waitlist skipped: appointment not found", "appointment", e.AppointmentID, "error", err)
		return nil
	}

	tellWaitlist(ctx, *appointment.Vendor, appointment.StartsAt)

	return nil
}

// TellWaitlistOfMove tells the customers waiting for the day an appointment moved away from that a time is free.
func TellWaitlistOfMove(ctx context.Context, e events.AppointmentRescheduled) error {
	appointment, err := model.Query[models.Appointment]().WhereEq("id", e.AppointmentID).With("vendor").First(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "waitlist skipped: appointment not found", "appointment", e.AppointmentID, "error", err)
		return nil
	}

	tellWaitlist(ctx, *appointment.Vendor, e.OldStartsAt)

	return nil
}

// tellWaitlist notifies, once each, the customers waiting for the vendor's local day of freed, when the day
// really has a time they can book now. Failures are logged: the change that freed the time is already saved.
func tellWaitlist(ctx context.Context, vendor models.Vendor, freed time.Time) {
	loc, err := vendor.Location()
	if err != nil {
		return
	}
	day := freed.In(loc).Format(time.DateOnly)

	waiting := model.Query[models.WaitlistEntry]().
		WhereEq("vendor_id", vendor.ID).
		WhereEq("date", day).
		WhereNull("notified_at")

	told := 0
	for entry, err := range waiting.LazyByID(ctx, waitlistBatch) {
		if err != nil {
			slog.ErrorContext(ctx, "waitlist not read", "vendor", vendor.ID, "error", err)
			return
		}

		if tellWaiter(ctx, vendor, entry, day, freed) {
			if told++; told == waitlistBatch {
				return
			}
		}
	}
}

// tellWaiter tells one waiting customer and says whether it did.
func tellWaiter(ctx context.Context, vendor models.Vendor, entry models.WaitlistEntry, day string, freed time.Time) bool {
	holds, err := holdsATime(ctx, vendor, entry.UserID, day)
	if err != nil || holds {
		return false
	}

	length := vendor.SlotLength()
	if entry.ServiceID != nil {
		service, err := model.Query[models.VendorService]().WhereEq("id", *entry.ServiceID).WhereEq("active", true).First(ctx)
		if err == nil {
			length = service.Duration()
		}
	}

	free, err := models.FreeSlots(ctx, vendor, day, length, models.ByUser)
	if err != nil || len(free) == 0 {
		return false
	}

	claimed, err := model.Query[models.WaitlistEntry]().
		WhereEq("id", entry.ID).
		WhereNull("notified_at").
		Update(ctx, db.Values{"notified_at": date.Now(ctx)})
	if err != nil || claimed == 0 {
		return false
	}

	user, err := model.Query[models.User]().WhereEq("id", entry.UserID).First(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "waitlist customer not found", "user", entry.UserID, "error", err)
		return false
	}

	data := models.NotificationData{
		VendorName: vendor.Name,
		VendorID:   vendor.ID,
		StartsAt:   freed.UTC(),
		Timezone:   zoneOf(vendor),
	}
	err = model.Create(ctx, &models.Notification{
		UserID:   user.ID,
		Type:     models.NotificationSlotFree,
		Audience: models.AudienceCustomer,
		Data:     db.NewJSON(data),
	})
	if err != nil {
		slog.ErrorContext(ctx, "waitlist notification not saved", "user", user.ID, "error", err)
	}

	code, err := locales.Preferred(ctx, user.ID)
	if err != nil {
		slog.ErrorContext(ctx, "customer language not found", "user", user.ID, "error", err)
	}
	ctx = lang.WithLocale(ctx, code)

	notice := mails.AppointmentNotice{
		Subject:  lang.Get(ctx, "A time is free with :name on :day", "name", vendor.Name, "day", day),
		Heading:  lang.Get(ctx, "A time is free"),
		Line:     lang.Get(ctx, ":name has a free time on :day. Book it before someone else does.", "name", vendor.Name, "day", day),
		Button:   lang.Get(ctx, "Book a time"),
		VendorID: vendor.ID,
	}
	if user.EmailVerifiedAt != nil {
		if err := mail.To(user).Queue(ctx, notice); err != nil {
			slog.ErrorContext(ctx, "waitlist email not queued", "user", user.ID, "error", err)
		}
	}

	return true
}

// holdsATime reports whether the customer already has a booked appointment with the vendor on the local day.
func holdsATime(ctx context.Context, vendor models.Vendor, userID int64, day string) (bool, error) {
	loc, err := vendor.Location()
	if err != nil {
		return false, err
	}
	from, err := time.ParseInLocation(time.DateOnly, day, loc)
	if err != nil {
		return false, err
	}

	return model.Query[models.Appointment]().
		WhereEq("vendor_id", vendor.ID).
		WhereEq("user_id", userID).
		WhereEq("status", models.AppointmentBooked).
		WhereGe("starts_at", from.UTC()).
		WhereLt("starts_at", from.AddDate(0, 0, 1).UTC()).
		Exists(ctx)
}
