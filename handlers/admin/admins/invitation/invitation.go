package invitation

import (
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/admin"
	"app/models"
)

// POST /admin/admins/{admin}/invitation
func Store(r *web.Request) *web.Response {
	target, err := model.FromRoute[models.Admin](r)
	if err != nil {
		return web.Fail(err)
	}

	reason, err := admin.Reason(r)
	if err != nil {
		return web.Fail(err)
	}

	err = actions.ResendInvitation(r, &target, admin.Actor(r), reason)
	if err != nil {
		return admin.Refuse(r, err)
	}

	return web.RedirectRoute("admin.admins.show", "admin", target.ID).
		With("status", lang.Get(r, "Invitation sent to :email.", "email", target.Email))
}
