package outcome

import (
	"errors"
	"net/http"

	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/appointments"
	"app/models"
)

// Form is what the vendor says happened: models.AppointmentCompleted or models.AppointmentNoShow.
type Form struct {
	Outcome string `json:"outcome"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Outcome, rule.Required, rule.In(models.AppointmentCompleted, models.AppointmentNoShow)),
	)
}

// PUT /appointments/{id}/outcome
func Update(r *web.Request) *web.Response {
	appointment, err := model.Query[models.Appointment]().
		WhereEq("id", r.PathValue("id")).
		With("vendor").
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	if appointment.Vendor.UserID != r.User[models.User]().ID {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	err = actions.CloseAppointment(r, &appointment, form.Outcome)
	if errors.Is(err, actions.ErrNotClosable) {
		return web.Invalid("outcome", lang.Get(r, "This appointment cannot be closed."))
	}
	if err != nil {
		return web.Fail(err)
	}

	message := "Appointment closed as done."
	if form.Outcome == models.AppointmentNoShow {
		message = "Appointment closed as not shown up."
	}

	return web.Redirect(appointments.URLFor(models.ByVendor, r.URL.Query().Get("view"))).With("status", lang.Get(r, message))
}
