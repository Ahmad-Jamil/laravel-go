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

// GET /admin/users/{user}/appointments
//
// The user's page with the appointment history, newest first.
func Index(r *web.Request) *web.Response {
	user, filter, err := load(r)
	if err != nil {
		return web.Fail(err)
	}

	return page(r, user, filter, nil)
}

// GET /admin/users/{user}/appointments/{appointment}
//
// One appointment in full. An appointment of another user is a 404, so an id cannot be used through someone
// else's page. A partial reload asking only for "appointment" opens it on the page the admin is already on.
func Show(r *web.Request) *web.Response {
	user, filter, err := load(r)
	if err != nil {
		return web.Fail(err)
	}

	appointment, err := model.Query[models.Appointment]().WhereEq("user_id", user.ID).FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	return page(r, user, filter, inertia.Lazy(func(ctx context.Context) (models.AppointmentFull, error) {
		return models.LoadAppointment(ctx, appointment.ID)
	}))
}

func load(r *web.Request) (models.User, query, error) {
	user, err := model.FromRoute[models.User](r)
	if err != nil {
		return user, query{}, err
	}

	filter, err := r.Query[query]()

	return user, filter, err
}

// page renders the user's page. The person is masked here and never audited: the contact reveal belongs to
// the user's own page load.
func page(r *web.Request, user models.User, filter query, appointment any) *web.Response {
	props := inertia.Props{
		"filters": filter,
		"person": inertia.Lazy(func(ctx context.Context) (models.UserDetail, error) {
			return models.LoadUserDetail(ctx, user.ID, false)
		}),
		"history": inertia.Lazy(func(ctx context.Context) (any, error) {
			history, err := models.AppointmentsOfUser(ctx, user.ID, filter.Status, r.Page(perPage))
			if err != nil {
				return nil, err
			}

			return history.WithQueryString(), nil
		}),
	}
	if appointment != nil {
		props["appointment"] = appointment
	}

	return inertia.Render("admin/users/Show", props)
}
