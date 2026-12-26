package appointments

import (
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// SlotForm is the time a user picks, as an RFC 3339 instant such as 2027-03-08T07:00:00Z.
type SlotForm struct {
	StartsAt string  `json:"starts_at"`
	Note     *string `json:"note"`
}

func (f *SlotForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.StartsAt, rule.Required, rule.DateFormat(time.RFC3339)),
		rule.Field(&f.Note, rule.Max(500)),
	)
}

func (f SlotForm) start() time.Time {
	start, _ := time.Parse(time.RFC3339, f.StartsAt)
	return start.UTC()
}

func slotTaken() *web.Response {
	var invalid validation.Errors
	invalid.Add("starts_at", "That time is no longer available.")

	return web.InvalidErrors(invalid)
}

// GET /appointments
func Index(r *web.Request) *web.Response {
	user := r.User[models.User]()

	upcoming, past, err := Lists(r,
		func() *model.Builder[models.Appointment] {
			return model.Query[models.Appointment]().WhereEq("user_id", user.ID)
		},
		func(a models.Appointment) string { return a.Vendor.Name },
	)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("appointments/Index", inertia.Props{"upcoming": upcoming, "past": past})
}

// POST /vendors/{id}/appointments
func Store(r *web.Request) *web.Response {
	vendor, err := models.ActiveVendors().
		WhereEq("booking_enabled", true).
		WhereEq("id", r.PathValue("id")).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	user := r.User[models.User]()
	if vendor.UserID == user.ID {
		return web.Abort(http.StatusForbidden)
	}

	form, err := r.Validate[SlotForm]()
	if err != nil {
		return web.Fail(err)
	}

	err = actions.BookAppointment(r, vendor, user.ID, form.start(), form.Note)
	if err == actions.ErrSlotTaken {
		return slotTaken()
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("appointments.index").With("status", lang.Get(r, "Appointment booked."))
}

// PUT /appointments/{id}
func Update(r *web.Request) *web.Response {
	appointment, err := upcomingAppointment(r)
	if err != nil {
		return web.Fail(err)
	}

	if appointment.UserID != r.User[models.User]().ID || !appointment.Vendor.BookingEnabled || appointment.Vendor.Status != models.VendorStatusActive {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[SlotForm]()
	if err != nil {
		return web.Fail(err)
	}

	err = actions.RescheduleAppointment(r, &appointment, *appointment.Vendor, form.start())
	if err == actions.ErrSlotTaken {
		return slotTaken()
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("appointments.index").With("status", lang.Get(r, "Appointment rescheduled."))
}

// DELETE /appointments/{id}
func Destroy(r *web.Request) *web.Response {
	appointment, err := upcomingAppointment(r)
	if err != nil {
		return web.Fail(err)
	}

	user := r.User[models.User]()

	cancelledBy, route := models.CancelledByUser, "appointments.index"
	if appointment.UserID != user.ID {
		if appointment.Vendor.UserID != user.ID {
			return web.Abort(http.StatusNotFound)
		}

		cancelledBy, route = models.CancelledByVendor, "vendor.appointments.index"
	}

	if err := actions.CancelAppointment(r, &appointment, cancelledBy); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute(route).With("status", lang.Get(r, "Appointment cancelled."))
}

// upcomingAppointment finds a booked appointment that has not started yet.
func upcomingAppointment(r *web.Request) (models.Appointment, error) {
	return model.Query[models.Appointment]().
		WhereEq("id", r.PathValue("id")).
		WhereEq("status", models.AppointmentBooked).
		WhereGt("starts_at", date.Now(r)).
		With("vendor").
		First(r)
}
