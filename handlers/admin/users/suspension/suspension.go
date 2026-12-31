package suspension

import (
	"context"
	"errors"
	"net/http"

	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/admin"
	"app/models"
)

// POST /admin/users/{user}/suspension
func Store(r *web.Request) *web.Response {
	return change(r, actions.SuspendUser, "User suspended.")
}

// DELETE /admin/users/{user}/suspension
func Destroy(r *web.Request) *web.Response {
	return change(r, actions.ReactivateUser, "User reactivated.")
}

// change confirms the admin (emailed code and reason) and suspends or reactivates the user.
func change(r *web.Request, act func(ctx context.Context, user *models.User, reason string, by models.AdminActor) error, done string) *web.Response {
	user, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}
	if user.DeletedAt != nil {
		return web.Abort(http.StatusNotFound)
	}

	reason, err := admin.Confirm(r)
	if err != nil {
		return web.Fail(err)
	}

	page := web.RedirectRoute("admin.users.show", "user", user.ID)

	err = act(r, &user, reason, admin.Actor(r))
	switch {
	case err == nil:
		return page.With("status", lang.Get(r, done))
	case errors.Is(err, actions.ErrSuspensionReason):
		return web.Invalid("reason", lang.Get(r, "The reason must be between :min and :max characters.",
			"min", actions.MinSuspensionReason, "max", actions.MaxSuspensionReason))
	case errors.Is(err, actions.ErrAlreadySuspended):
		return page.With("status", lang.Get(r, "This user is already suspended."))
	case errors.Is(err, actions.ErrNotSuspended):
		return page.With("status", lang.Get(r, "This user is not suspended."))
	case errors.Is(err, actions.ErrUserDeleted):
		return web.Abort(http.StatusNotFound)
	}

	return web.Fail(err)
}
