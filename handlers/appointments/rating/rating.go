// Package rating is the vendor's rating of a customer after a completed appointment. The customer never sees it
// on its own, only an average once enough vendors have rated them.
package rating

import (
	"errors"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/appointments"
	"app/models"
)

// Form is the vendor's answer to each question, 1 to 5.
type Form struct {
	OnTime            int   `json:"on_time"`
	Polite            int   `json:"polite"`
	FollowedAgreement int   `json:"followed_agreement"`
	WouldTakeAgain    *bool `json:"would_take_again"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.OnTime, rule.Required, rule.Between(1, 5)),
		rule.Field(&f.Polite, rule.Required, rule.Between(1, 5)),
		rule.Field(&f.FollowedAgreement, rule.Required, rule.Between(1, 5)),
	)
}

// ownAppointment is the appointment, found only among the signed-in user's vendor's customers.
func ownAppointment(r *web.Request) (models.Vendor, models.Appointment, error) {
	vendor, err := models.VendorFor(r, r.User[models.User]().ID)
	if err != nil || vendor == nil {
		return models.Vendor{}, models.Appointment{}, errNotFound(err)
	}

	appointment, err := model.Query[models.Appointment]().
		WhereEq("id", r.PathValue("id")).
		WhereEq("vendor_id", vendor.ID).
		With("user").
		First(r)

	return *vendor, appointment, err
}

func errNotFound(err error) error {
	if err != nil {
		return err
	}

	return errors.New("no vendor")
}

// GET /appointments/{id}/rating
func Create(r *web.Request) *web.Response {
	vendor, appointment, err := ownAppointment(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	rated, err := model.Query[models.CustomerRating]().WhereEq("appointment_id", appointment.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if rated {
		return web.Redirect(appointments.URLFor(models.ByVendor, "")).With("status", lang.Get(r, "You have already rated this customer."))
	}
	if !actions.CanRateCustomer(r, vendor, appointment) {
		return web.Abort(http.StatusNotFound)
	}

	return inertia.Render("appointments/Rating", inertia.Props{
		"appointment": map[string]any{"id": appointment.ID, "starts_at": appointment.StartsAt.UTC(), "timezone": zoneOf(vendor)},
		"customer":    appointment.CustomerName(),
	})
}

// POST /appointments/{id}/rating
func Store(r *web.Request) *web.Response {
	vendor, appointment, err := ownAppointment(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	err = actions.RateCustomer(r, vendor, appointment, actions.RatingInput{
		OnTime: form.OnTime, Polite: form.Polite, FollowedAgreement: form.FollowedAgreement, WouldTakeAgain: form.WouldTakeAgain,
	})
	switch {
	case errors.Is(err, actions.ErrAlreadyRated):
		return web.Redirect(appointments.URLFor(models.ByVendor, "")).With("status", lang.Get(r, "You have already rated this customer."))
	case errors.Is(err, actions.ErrCannotRate):
		return web.Abort(http.StatusNotFound)
	case err != nil:
		return web.Fail(err)
	}

	return web.Redirect(appointments.URLFor(models.ByVendor, "")).With("status", lang.Get(r, "Thank you. Your rating is anonymous."))
}

func zoneOf(vendor models.Vendor) string {
	if vendor.Timezone != nil {
		return *vendor.Timezone
	}

	return "UTC"
}
