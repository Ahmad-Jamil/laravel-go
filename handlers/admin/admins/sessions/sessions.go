package sessions

import (
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/admin"
	"app/models"
)

// DELETE /admin/admins/{admin}/sessions
func Destroy(r *web.Request) *web.Response {
	target, err := model.FromRoute[models.Admin](r)
	if err != nil {
		return web.Fail(err)
	}
	reason, err := admin.Confirm(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.EndAdminSessions(r, &target, admin.Actor(r), reason); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.admins.show", "admin", target.ID).With("status", lang.Get(r, "All sessions ended."))
}
