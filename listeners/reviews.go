package listeners

import (
	"context"
	"log/slog"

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

// NotifyReviewReceived tells the vendor that a review of them went live, on the website and, if they
// chose email, by email. The review itself is read on their feedback page.
func NotifyReviewReceived(ctx context.Context, e events.ReviewPublished) error {
	review, err := model.Query[models.Review]().WhereEq("id", e.ReviewID).With("vendor", "user").First(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "review notice skipped: review not found", "review", e.ReviewID, "error", err)
		return nil
	}

	author := ""
	if review.User != nil {
		author = actions.MaskName(review.User.Name)
	}

	data := models.NotificationData{
		CustomerName: author,
		VendorName:   review.Vendor.Name,
		VendorID:     review.VendorID,
		Rating:       review.Rating,
		Verified:     review.Verified(),
	}
	save(ctx, models.Notification{UserID: review.Vendor.UserID, Type: models.NotificationReviewReceived, Audience: models.AudienceVendor, AppointmentID: review.AppointmentID, Data: db.NewJSON(data)}, review.ID)

	if !review.Vendor.UsesEmail() {
		return nil
	}

	code, err := locales.Preferred(ctx, review.Vendor.UserID)
	if err != nil {
		slog.ErrorContext(ctx, "vendor language not found", "user", review.Vendor.UserID, "error", err)
	}
	ctx = lang.WithLocale(ctx, code)

	notice := mails.AppointmentNotice{
		Subject: lang.Get(ctx, "New review: :rating of 5", "rating", review.Rating),
		Heading: lang.Get(ctx, "New review"),
		Line:    lang.Get(ctx, "A customer gave :name :rating of 5 stars.", "name", review.Vendor.Name, "rating", review.Rating),
		Button:  lang.Get(ctx, "Read your reviews"),
		Route:   "vendor.reviews.index",
	}
	if err := mail.To(*review.Vendor).Queue(ctx, notice); err != nil {
		slog.ErrorContext(ctx, "review email not queued", "review", review.ID, "error", err)
	}

	return nil
}

// NotifyReviewReplied tells the customer that the vendor answered their review.
func NotifyReviewReplied(ctx context.Context, e events.ReviewReplied) error {
	review, err := model.Query[models.Review]().WhereEq("id", e.ReviewID).With("vendor", "user").First(ctx)
	if err != nil || !review.User.Reachable() {
		if err != nil {
			slog.ErrorContext(ctx, "reply notice skipped: review not found", "review", e.ReviewID, "error", err)
		}
		return nil
	}

	data := models.NotificationData{VendorName: review.Vendor.Name, VendorID: review.VendorID}
	save(ctx, models.Notification{UserID: review.User.ID, Type: models.NotificationReviewReplied, Audience: models.AudienceCustomer, AppointmentID: review.AppointmentID, Data: db.NewJSON(data)}, review.ID)

	ctx = inLanguageOf(ctx, review.User.ID)
	notice := mails.AppointmentNotice{
		Subject:  lang.Get(ctx, ":name replied to your review", "name", review.Vendor.Name),
		Heading:  lang.Get(ctx, "The vendor replied"),
		Line:     lang.Get(ctx, ":name replied to your review.", "name", review.Vendor.Name),
		Button:   lang.Get(ctx, "Read the reply"),
		VendorID: review.VendorID,
	}
	if err := mail.To(*review.User).Queue(ctx, notice); err != nil {
		slog.ErrorContext(ctx, "reply email not queued", "review", review.ID, "error", err)
	}

	return nil
}

// RemindToReview reminds the customer, once, to review a completed appointment.
func RemindToReview(ctx context.Context, e events.ReviewReminderDue) error {
	appointment, err := model.Query[models.Appointment]().WhereEq("id", e.AppointmentID).With("vendor", "user").First(ctx)
	if err != nil || !appointment.User.Reachable() {
		if err != nil {
			slog.ErrorContext(ctx, "review reminder skipped: appointment not found", "appointment", e.AppointmentID, "error", err)
		}
		return nil
	}

	data := models.NotificationData{
		CustomerName: appointment.User.Name,
		VendorName:   appointment.Vendor.Name,
		VendorID:     appointment.VendorID,
		StartsAt:     appointment.StartsAt.UTC(),
		Timezone:     zoneOf(*appointment.Vendor),
	}
	save(ctx, models.Notification{UserID: appointment.User.ID, Type: models.NotificationReviewReminder, Audience: models.AudienceCustomer, AppointmentID: &appointment.ID, Data: db.NewJSON(data)}, appointment.ID)

	ctx = inLanguageOf(ctx, appointment.User.ID)
	notice := closingNotice(ctx, models.NotificationCompleted, appointment.ID, data)
	notice.Subject = lang.Get(ctx, "Reminder: how was your appointment with :name?", "name", data.VendorName)

	if err := mail.To(*appointment.User).Queue(ctx, notice); err != nil {
		slog.ErrorContext(ctx, "review reminder email not queued", "appointment", appointment.ID, "error", err)
	}

	return nil
}

func save(ctx context.Context, notification models.Notification, about int64) {
	if err := model.Create(ctx, &notification); err != nil {
		slog.ErrorContext(ctx, "notification not saved", "type", notification.Type, "about", about, "error", err)
	}
}

func inLanguageOf(ctx context.Context, userID int64) context.Context {
	code, err := locales.Preferred(ctx, userID)
	if err != nil {
		slog.ErrorContext(ctx, "recipient language not found", "user", userID, "error", err)
	}

	return lang.WithLocale(ctx, code)
}
