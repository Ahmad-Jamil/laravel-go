package confirmation

import (
	"errors"
	"go.laravel.com/date"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/appointments"
	"app/models"
)

// PUT /appointments/{id}/confirmation
//
// The customer confirms an appointment the vendor booked for them. Until then it does not count
// toward no-show blocking, so a vendor cannot block someone with appointments they never agreed to.
func Update(r *web.Request) *web.Response {
	appointment, err := model.Query[models.Appointment]().
		WhereEq("id", r.PathValue("id")).
		WhereEq("user_id", r.User[models.User]().ID).
		WhereEq("status", models.AppointmentBooked).
		WhereGt("starts_at", date.Now(r)).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	if appointment.ConfirmedAt == nil {
		err := actions.ConfirmAppointment(r, &appointment)
		if errors.Is(err, actions.ErrNotBooked) {
			return web.Redirect(appointments.URLFor(models.ByUser, ""))
		}
		if err != nil {
			return web.Fail(err)
		}
	}

	return web.Redirect(appointments.URLFor(models.ByUser, "")).With("status", lang.Get(r, "Appointment confirmed."))
}
