package actions

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

var (
	// ErrCannotReview means the user may not review this appointment: it is not theirs, it was not
	// completed, the customer never made or confirmed it, or the review window has passed.
	ErrCannotReview = errors.New("the appointment cannot be reviewed")
	// ErrAlreadyReviewed means the appointment has its review.
	ErrAlreadyReviewed = errors.New("the appointment is already reviewed")
	// ErrNotYours means the review, or the appointment, is not the user's to change.
	ErrNotYours = errors.New("not the user's to change")
	// ErrAlreadyAnswered means the vendor has replied to the review already: a reply is written once.
	ErrAlreadyAnswered = errors.New("the review has a reply")
	// ErrAlreadyReported means the vendor has reported the review already.
	ErrAlreadyReported = errors.New("the review is already reported")
)

// Refused is a reason, in English as a translation key, why someone may not do what they asked.
type Refused string

func (r Refused) Error() string { return string(r) }

// ReviewInput is what a customer writes.
type ReviewInput struct {
	Rating      int
	Body        *string
	PrivateNote *string
}

// CanReviewAppointment says whether user may review the appointment now: it is theirs, the vendor closed
// it as done, the customer made or confirmed it, the user is not the vendor's owner, and it closed less
// than models.ReviewWindowDays ago. The vendor must be loaded.
func CanReviewAppointment(ctx context.Context, user models.User, appointment models.Appointment) bool {
	if appointment.UserID == nil || *appointment.UserID != user.ID {
		return false
	}
	if appointment.Status != models.AppointmentCompleted || appointment.ConfirmedAt == nil || appointment.ClosedAt == nil {
		return false
	}
	if appointment.Vendor != nil && appointment.Vendor.UserID == user.ID {
		return false
	}

	return date.Now(ctx).Before(appointment.ClosedAt.AddDate(0, 0, models.ReviewWindowDays))
}

// ReviewAppointment saves the customer's review of a completed appointment. It stays hidden until the
// vendor has rated the customer or models.ReviewPublishDays have passed, so neither answers the other.
// The appointment must be loaded with its vendor.
func ReviewAppointment(ctx context.Context, user models.User, appointment models.Appointment, input ReviewInput) (models.Review, error) {
	if !CanReviewAppointment(ctx, user, appointment) {
		return models.Review{}, ErrCannotReview
	}

	exists, err := model.Query[models.Review]().WhereEq("appointment_id", appointment.ID).Exists(ctx)
	if err != nil {
		return models.Review{}, err
	}
	if exists {
		return models.Review{}, ErrAlreadyReviewed
	}

	rated, err := model.Query[models.CustomerRating]().WhereEq("appointment_id", appointment.ID).Exists(ctx)
	if err != nil {
		return models.Review{}, err
	}

	now := date.Now(ctx)
	publishAt := now.AddDate(0, 0, models.ReviewPublishDays)
	review := models.Review{
		VendorID:      appointment.VendorID,
		UserID:        &user.ID,
		AppointmentID: &appointment.ID,
		Rating:        input.Rating,
		Body:          input.Body,
		PrivateNote:   input.PrivateNote,
		Status:        models.ReviewPending,
		PublishAt:     &publishAt,
		CreatedAt:     now,
	}

	err = model.Create(ctx, &review)
	// Two submissions at once: the unique index lets only one through.
	if db.IsUniqueViolation(err) {
		return models.Review{}, ErrAlreadyReviewed
	}
	if err != nil {
		return models.Review{}, err
	}

	if rated {
		err = PublishReview(ctx, &review)
	}

	return review, err
}

// PublishReview makes a pending review visible, updates the vendor's rating and tells the vendor. A review
// published meanwhile is left alone, so nobody is told twice.
func PublishReview(ctx context.Context, review *models.Review) error {
	published := false
	err := db.Transaction(ctx, func(ctx context.Context) error {
		changed, err := model.Query[models.Review]().
			WhereEq("id", review.ID).
			WhereEq("status", models.ReviewPending).
			Update(ctx, db.Values{"status": models.ReviewPublished, "publish_at": nil})
		if err != nil || changed == 0 {
			return err
		}

		published = true

		return models.RefreshRating(ctx, review.VendorID)
	})
	if err != nil || !published {
		return err
	}

	review.Status = models.ReviewPublished
	review.PublishAt = nil
	announce(ctx, events.ReviewPublished{ReviewID: review.ID})

	return nil
}

// PublishDueReviews publishes the pending reviews whose week is over, and returns how many.
func PublishDueReviews(ctx context.Context) (int, error) {
	due, err := model.Query[models.Review]().
		WhereEq("status", models.ReviewPending).
		WhereLe("publish_at", date.Now(ctx)).
		Get(ctx)
	if err != nil {
		return 0, err
	}

	published := 0
	for i := range due {
		if err := PublishReview(ctx, &due[i]); err != nil {
			slog.ErrorContext(ctx, "review not published", "review", due[i].ID, "error", err)
			continue
		}
		published++
	}

	return published, nil
}

// CanReviewVendor says why a user cannot write a community review of the vendor, or nil when they can.
// A community review is from someone with no completed appointment: it is listed apart, marked as not verified,
// and never counted in the vendor's rating. The vendor must be loaded.
func CanReviewVendor(ctx context.Context, user models.User, vendor models.Vendor) error {
	if vendor.UserID == user.ID {
		return Refused("You cannot review your own vendor.")
	}

	own, err := models.VendorFor(ctx, user.ID)
	if err != nil {
		return err
	}
	if own != nil && own.CategoryID == vendor.CategoryID {
		return Refused("Vendors in the same category cannot review each other.")
	}

	served, err := model.Query[models.Appointment]().
		WhereEq("user_id", user.ID).
		WhereEq("vendor_id", vendor.ID).
		WhereEq("status", models.AppointmentCompleted).
		Exists(ctx)
	if err != nil {
		return err
	}
	if served {
		return Refused("You were served by this vendor, so review your appointment instead.")
	}

	reviewed, err := model.Query[models.Review]().
		WhereEq("user_id", user.ID).
		WhereEq("vendor_id", vendor.ID).
		WhereNull("appointment_id").
		Exists(ctx)
	if err != nil {
		return err
	}
	if reviewed {
		return Refused("You have already reviewed this vendor.")
	}

	now := date.Now(ctx)
	if user.CreatedAt.After(now.AddDate(0, 0, -models.CommunityMinAccountDays)) {
		return Refused("Your account is too new to write a review. Try again in a few days.")
	}

	today, err := model.Query[models.Review]().
		WhereEq("user_id", user.ID).
		WhereNull("appointment_id").
		WhereGt("created_at", now.Add(-24*time.Hour)).
		Count(ctx)
	if err != nil {
		return err
	}
	if today >= models.CommunityPerDay {
		return Refused("You have written enough reviews for today. Try again tomorrow.")
	}

	return nil
}

// ReviewVendor saves a community review: published at once, since there is no appointment to wait for.
func ReviewVendor(ctx context.Context, user models.User, vendor models.Vendor, input ReviewInput) (models.Review, error) {
	review := models.Review{
		VendorID:    vendor.ID,
		UserID:      &user.ID,
		Rating:      input.Rating,
		Body:        input.Body,
		PrivateNote: input.PrivateNote,
		Status:      models.ReviewPublished,
		CreatedAt:   date.Now(ctx),
	}

	// The user's row is locked while the limits are checked and the review saved, so two submissions at once
	// cannot both pass the "already reviewed" and daily checks.
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Table("users").WhereEq("id", user.ID).LockForUpdate().Value[int64](ctx, "id"); err != nil {
			return err
		}
		if err := CanReviewVendor(ctx, user, vendor); err != nil {
			return err
		}

		return model.Create(ctx, &review)
	})
	if err != nil {
		return models.Review{}, err
	}

	announce(ctx, events.ReviewPublished{ReviewID: review.ID})

	return review, nil
}

// CanEditReview says whether the author may still change the review: within models.ReviewWindowDays of writing it, and not taken down.
func CanEditReview(ctx context.Context, user models.User, review models.Review) bool {
	return review.UserID != nil && *review.UserID == user.ID &&
		review.Status != models.ReviewHidden &&
		date.Now(ctx).Before(review.CreatedAt.AddDate(0, 0, models.ReviewWindowDays))
}

// EditReview changes the author's own review within the window and updates the vendor's rating.
func EditReview(ctx context.Context, user models.User, review *models.Review, input ReviewInput) error {
	if !CanEditReview(ctx, user, *review) {
		return ErrNotYours
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		err := model.Update(ctx, review, db.Values{"rating": input.Rating, "body": input.Body, "private_note": input.PrivateNote})
		if err != nil {
			return err
		}

		return models.RefreshRating(ctx, review.VendorID)
	})
}

// DeleteReview removes the author's own review, at any time, and updates the vendor's rating.
func DeleteReview(ctx context.Context, user models.User, review models.Review) error {
	if review.UserID == nil || *review.UserID != user.ID {
		return ErrNotYours
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Delete(ctx, &review); err != nil {
			return err
		}

		return models.RefreshRating(ctx, review.VendorID)
	})
}

// ReplyToReview saves the vendor's answer to a published review. A reply is written once, and
// a vendor can neither edit nor delete a review.
func ReplyToReview(ctx context.Context, review *models.Review, text string) error {
	if review.Status != models.ReviewPublished {
		return ErrNotYours
	}
	if review.Reply != nil {
		return ErrAlreadyAnswered
	}

	now := date.Now(ctx)
	if err := model.Update(ctx, review, db.Values{"reply": text, "replied_at": now}); err != nil {
		return err
	}

	announce(ctx, events.ReviewReplied{ReviewID: review.ID})

	return nil
}

// ReportReview records a vendor's complaint about a published review for an admin to decide.
func ReportReview(ctx context.Context, user models.User, review models.Review, reason string, details *string) error {
	if review.Status != models.ReviewPublished {
		return ErrNotYours
	}

	report := models.ReviewReport{ReviewID: review.ID, UserID: &user.ID, Reason: reason, Details: details, Status: models.ReportOpen}
	err := model.Create(ctx, &report)
	if db.IsUniqueViolation(err) {
		return ErrAlreadyReported
	}

	return err
}

// DecideReport settles a report: the review is hidden with a reason, which is kept, or kept as it is. A hidden
// review no longer counts. Either way the admin who decided is recorded and the decision is audited.
func DecideReport(ctx context.Context, report *models.ReviewReport, review *models.Review, hide bool, reason string, by models.AdminActor) error {
	now := date.Now(ctx)

	return db.Transaction(ctx, func(ctx context.Context) error {
		entry := models.AuditEntry{Action: "review_report.dismissed", SubjectType: "review_report", SubjectID: &report.ID}
		if reason != "" {
			entry.Reason = &reason
		}

		vendor, err := model.Find[models.Vendor](ctx, review.VendorID)
		if err != nil {
			return err
		}
		entry.CountryID = &vendor.CountryID

		status := models.ReportDismissed
		if hide {
			status = models.ReportHiddenByAdmin
			err := model.Update(ctx, review, db.Values{
				"status":        models.ReviewHidden,
				"hidden_reason": reason,
				"hidden_at":     now,
				"hidden_by":     by.AdminID,
			})
			if err != nil {
				return err
			}
			if err := models.RefreshRating(ctx, review.VendorID); err != nil {
				return err
			}

			entry.Action, entry.SubjectType, entry.SubjectID = "review.hidden", "review", &review.ID
			entry.Changes = map[string]any{"report_id": report.ID}
		}

		err = model.Update(ctx, report, db.Values{"status": status, "handled_at": now, "handled_by": by.AdminID})
		if err != nil {
			return err
		}

		return by.Audit(ctx, entry)
	})
}

// SendReviewReminders raises ReviewReminderDue, once, for each completed appointment of a customer who has not
// reviewed it a few days after it was closed, while the review window is still open. It returns how many.
func SendReviewReminders(ctx context.Context) (int, error) {
	now := date.Now(ctx)

	candidates, err := model.Query[models.Appointment]().
		WhereEq("status", models.AppointmentCompleted).
		WhereNotNull("user_id").
		WhereNotNull("confirmed_at").
		WhereNull("review_reminded_at").
		WhereLe("closed_at", now.AddDate(0, 0, -models.ReviewRemindDays)).
		WhereGt("closed_at", now.AddDate(0, 0, -models.ReviewWindowDays)).
		Get(ctx)
	if err != nil {
		return 0, err
	}

	sent := 0
	for _, appointment := range candidates {
		reviewed, err := model.Query[models.Review]().WhereEq("appointment_id", appointment.ID).Exists(ctx)
		if err != nil {
			return sent, err
		}
		if reviewed {
			continue
		}

		claimed, err := model.Query[models.Appointment]().
			WhereEq("id", appointment.ID).
			WhereNull("review_reminded_at").
			Update(ctx, db.Values{"review_reminded_at": now})
		if err != nil {
			return sent, err
		}
		if claimed == 0 {
			continue
		}

		announce(ctx, events.ReviewReminderDue{AppointmentID: appointment.ID})
		sent++
	}

	return sent, nil
}
