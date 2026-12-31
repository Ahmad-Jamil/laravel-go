package sessions

import (
	"errors"
	"net/http"

	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/admin"
	"app/models"
)

// DELETE /admin/users/{user}/sessions
func Destroy(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	err = actions.EndUserSessions(r, &user, admin.Actor(r))
	if errors.Is(err, actions.ErrUserDeleted) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.users.show", "user", user.ID).With("status", lang.Get(r, "The user was logged out everywhere."))
}
