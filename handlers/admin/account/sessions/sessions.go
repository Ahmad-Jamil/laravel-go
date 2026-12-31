package sessions

import (
	"go.laravel.com/lang"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/admin"
	"app/models"
)

// DELETE /admin/account/sessions
//
// Logs out every other device and keeps this one.
func Destroy(r *web.Request) *web.Response {
	current := *r.User[models.Admin]()
	if err := actions.EndOtherAdminSessions(r, &current, admin.Actor(r)); err != nil {
		return web.Fail(err)
	}

	admin.KeepSession(r, *current.SessionsRevokedAt)

	return web.RedirectRoute("admin.account.show").With("status", lang.Get(r, "Your other devices were logged out."))
}
