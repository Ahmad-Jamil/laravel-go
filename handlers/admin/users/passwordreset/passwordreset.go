package passwordreset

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

// POST /admin/users/{user}/password-reset
func Store(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	reason, err := admin.Reason(r)
	if err != nil {
		return web.Fail(err)
	}

	page := web.RedirectRoute("admin.users.show", "user", user.ID)

	err = actions.SendUserPasswordReset(r, &user, reason, admin.Actor(r))
	switch {
	case err == nil:
		return page.With("status", lang.Get(r, "Password reset email sent."))
	case errors.Is(err, actions.ErrResetTooSoon):
		return page.With("status", lang.Get(r, "A reset email was sent less than a minute ago. Try again shortly."))
	case errors.Is(err, actions.ErrUserDeleted):
		return web.Abort(http.StatusNotFound)
	}

	return web.Fail(err)
}
