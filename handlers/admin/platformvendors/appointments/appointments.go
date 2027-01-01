package appointments

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

const perPage = 20

type query struct {
	Status string `json:"status"`
}

// GET /admin/vendors/{vendor}/appointments
//
// The vendor's page with its appointments, newest first.
func Index(r *web.Request) *web.Response {
	vendor, filter, err := load(r)
	if err != nil {
		return web.Fail(err)
	}

	return page(r, vendor, filter, nil)
}

// GET /admin/vendors/{vendor}/appointments/{appointment}
//
// One appointment in full. An appointment of another vendor is a 404, so an id cannot be used through someone
// else's page. A partial reload asking only for "appointment" opens it on the page the admin is already on.
func Show(r *web.Request) *web.Response {
	vendor, filter, err := load(r)
	if err != nil {
		return web.Fail(err)
	}

	appointment, err := model.Query[models.Appointment]().WhereEq("vendor_id", vendor.ID).FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	return page(r, vendor, filter, inertia.Lazy(func(ctx context.Context) (models.AppointmentFull, error) {
		return models.LoadAppointment(ctx, appointment.ID)
	}))
}

func load(r *web.Request) (models.Vendor, query, error) {
	vendor, err := model.FromRoute[models.Vendor](r)
	if err != nil {
		return vendor, query{}, err
	}

	filter, err := r.Query[query]()

	return vendor, filter, err
}

// page renders the vendor's page. The vendor is masked here and never audited: the contact reveal belongs to
// the vendor's own page load.
func page(r *web.Request, vendor models.Vendor, filter query, appointment any) *web.Response {
	props := inertia.Props{
		"filters": filter,
		"vendor": inertia.Lazy(func(ctx context.Context) (models.VendorDetail, error) {
			return models.LoadVendorDetail(ctx, vendor.ID, false)
		}),
		"history": inertia.Lazy(func(ctx context.Context) (any, error) {
			history, err := models.AppointmentsOfVendor(ctx, vendor.ID, filter.Status, r.Page(perPage))
			if err != nil {
				return nil, err
			}

			return history.WithQueryString(), nil
		}),
	}
	if appointment != nil {
		props["appointment"] = appointment
	}

	return inertia.Render("admin/vendors/Show", props)
}
