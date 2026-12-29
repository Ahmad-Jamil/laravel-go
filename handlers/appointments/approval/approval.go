package approval

import (
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/appointments"
	"app/models"
)

const (
	accept  = "accept"
	decline = "decline"
)

// Answer is the vendor's answer to a booking request.
type Answer struct {
	Decision string `json:"decision"`
}

func (a *Answer) Rules() validation.Rules {
	return validation.For(a, rule.Field(&a.Decision, rule.Required, rule.In(accept, decline)))
}

// PUT /appointments/{id}/approval
//
// The vendor accepts or declines a request. One answered, cancelled or lapsed meanwhile is not found.
func Update(r *web.Request) *web.Response {
	request, err := model.Query[models.Appointment]().
		WhereEq("id", r.PathValue("id")).
		WhereEq("status", models.AppointmentPending).
		WhereIn("vendor_id", db.Table("vendors").Select("id").WhereEq("user_id", r.User[models.User]().ID)).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	answer, err := r.Validate[Answer]()
	if err != nil {
		return web.Fail(err)
	}

	status := lang.Get(r, "Request accepted.")
	if answer.Decision == accept {
		err = actions.AcceptRequest(r, &request)
	} else {
		status = lang.Get(r, "Request declined.")
		err = actions.DeclineRequest(r, &request)
	}
	if errors.Is(err, actions.ErrNotPending) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(appointments.URLFor(models.ByVendor, r.URL.Query().Get("view"))).With("status", status)
}
