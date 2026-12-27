package actions

import (
	"context"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// ErrCannotRate means the appointment cannot be rated by its vendor: it is not completed, has no customer account,
// is not the vendor's, or the window has passed.
var ErrCannotRate = errors.New("the customer cannot be rated")

// ErrAlreadyRated means the appointment has its rating.
var ErrAlreadyRated = errors.New("the customer is already rated")

// RatingInput is the vendor's answer to each question, 1 to 5. WouldTakeAgain is optional.
type RatingInput struct {
	OnTime            int
	Polite            int
	FollowedAgreement int
	WouldTakeAgain    *bool
}

// CanRateCustomer says whether the vendor may rate the customer of the appointment: it is the vendor's, completed,
// the customer has an account, and it closed less than models.ReviewWindowDays ago.
func CanRateCustomer(ctx context.Context, vendor models.Vendor, appointment models.Appointment) bool {
	if appointment.VendorID != vendor.ID || appointment.UserID == nil {
		return false
	}
	if appointment.Status != models.AppointmentCompleted || appointment.ClosedAt == nil {
		return false
	}

	return date.Now(ctx).Before(appointment.ClosedAt.AddDate(0, 0, models.ReviewWindowDays))
}

// RateCustomer saves the vendor's rating of the customer of a completed appointment. It never blocks, hides
// or ranks the customer: it is only shown to vendors, as an average, once enough vendors have rated them.
// Rating also publishes the customer's waiting review of the vendor, because both have now been written.
func RateCustomer(ctx context.Context, vendor models.Vendor, appointment models.Appointment, input RatingInput) error {
	if !CanRateCustomer(ctx, vendor, appointment) {
		return ErrCannotRate
	}

	rating := models.CustomerRating{
		AppointmentID:     appointment.ID,
		VendorID:          vendor.ID,
		UserID:            *appointment.UserID,
		OnTime:            input.OnTime,
		Polite:            input.Polite,
		FollowedAgreement: input.FollowedAgreement,
		WouldTakeAgain:    input.WouldTakeAgain,
	}

	err := model.Create(ctx, &rating)
	if db.IsUniqueViolation(err) {
		return ErrAlreadyRated
	}
	if err != nil {
		return err
	}

	waiting, err := model.Query[models.Review]().
		WhereEq("appointment_id", appointment.ID).
		WhereEq("status", models.ReviewPending).
		First(ctx)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}

	return PublishReview(ctx, &waiting)
}
