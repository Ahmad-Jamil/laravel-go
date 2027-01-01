package blocking

import (
	"errors"

	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/admin"
	"app/models"
)

// DELETE /admin/users/{user}/block
//
// Lifts the no-show block. A suspension stays.
func Destroy(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	reason, err := admin.Reason(r)
	if err != nil {
		return web.Fail(err)
	}

	page := web.RedirectRoute("admin.users.show", "user", user.ID)

	err = actions.UnblockUser(r, &user, reason, admin.Actor(r))
	if errors.Is(err, actions.ErrNotBlocked) {
		return page.With("status", lang.Get(r, "This user is not blocked."))
	}
	if err != nil {
		return web.Fail(err)
	}

	return page.With("status", lang.Get(r, "User unblocked."))
}
