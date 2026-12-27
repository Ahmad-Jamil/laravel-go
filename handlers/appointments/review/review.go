package review

import (
	"errors"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/appointments"
	"app/handlers/reviews"
	"app/models"
)

// own is the signed-in customer's appointment, with its vendor. Anyone else's is not found.
func own(r *web.Request) (models.Appointment, error) {
	return model.Query[models.Appointment]().
		WhereEq("id", r.PathValue("id")).
		WhereEq("user_id", r.User[models.User]().ID).
		With("vendor").
		First(r)
}

// GET /appointments/{id}/review
func Create(r *web.Request) *web.Response {
	appointment, err := own(r)
	if err != nil {
		return web.Fail(err)
	}

	reviewed, err := model.Query[models.Review]().WhereEq("appointment_id", appointment.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if reviewed {
		return web.Redirect(appointments.URLFor(models.ByUser, "")).With("status", lang.Get(r, "You have already reviewed this appointment."))
	}
	if !actions.CanReviewAppointment(r, *r.User[models.User](), appointment) {
		return web.Abort(http.StatusNotFound)
	}

	return inertia.Render("appointments/Review", inertia.Props{
		"appointment": map[string]any{
			"id":        appointment.ID,
			"starts_at": appointment.StartsAt.UTC(),
			"timezone":  timezone(appointment),
		},
		"vendor": map[string]any{"id": appointment.Vendor.ID, "name": appointment.Vendor.Name},
	})
}

// POST /appointments/{id}/review
func Store(r *web.Request) *web.Response {
	appointment, err := own(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[reviews.Form]()
	if err != nil {
		return web.Fail(err)
	}

	created, err := actions.ReviewAppointment(r, *r.User[models.User](), appointment, form.Input())
	switch {
	case errors.Is(err, actions.ErrAlreadyReviewed):
		return web.Redirect(appointments.URLFor(models.ByUser, "")).With("status", lang.Get(r, "You have already reviewed this appointment."))
	case errors.Is(err, actions.ErrCannotReview):
		return web.Abort(http.StatusNotFound)
	case err != nil:
		return web.Fail(err)
	}

	message := lang.Get(r, "Thank you for your review.")
	if created.Status == models.ReviewPending {
		message = lang.Get(r, "Thank you. Your review will be published when the vendor has rated you, or in :days days.", "days", models.ReviewPublishDays)
	}

	return web.Redirect(reviews.VendorPage(appointment.VendorID)).With("status", message)
}

func timezone(appointment models.Appointment) string {
	if appointment.Vendor.Timezone != nil {
		return *appointment.Vendor.Timezone
	}

	return "UTC"
}
