package deactivation

import (
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/admin"
	"app/models"
)

// POST /admin/admins/{admin}/deactivation
func Store(r *web.Request) *web.Response {
	target, err := model.FromRoute[models.Admin](r)
	if err != nil {
		return web.Fail(err)
	}
	reason, err := admin.Confirm(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.DeactivateAdmin(r, &target, admin.Actor(r), reason); err != nil {
		return admin.Refuse(r, err)
	}

	return web.RedirectRoute("admin.admins.show", "admin", target.ID).With("status", lang.Get(r, "Admin deactivated."))
}

// DELETE /admin/admins/{admin}/deactivation
func Destroy(r *web.Request) *web.Response {
	target, err := model.FromRoute[models.Admin](r)
	if err != nil {
		return web.Fail(err)
	}
	reason, err := admin.Confirm(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.ReactivateAdmin(r, &target, admin.Actor(r), reason); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.admins.show", "admin", target.ID).With("status", lang.Get(r, "Admin reactivated."))
}
