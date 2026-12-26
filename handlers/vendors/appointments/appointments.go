package appointments

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/appointments"
	"app/models"
)

// GET /vendor/appointments
func Index(r *web.Request) *web.Response {
	vendor, err := models.VendorFor(r, r.User[models.User]().ID)
	if err != nil {
		return web.Fail(err)
	}

	upcoming, past, err := appointments.Lists(r,
		func() *model.Builder[models.Appointment] {
			return model.Query[models.Appointment]().WhereEq("vendor_id", vendor.ID)
		},
		func(a models.Appointment) string { return a.User.Name },
	)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("vendor/Appointments", inertia.Props{"upcoming": upcoming, "past": past})
}
