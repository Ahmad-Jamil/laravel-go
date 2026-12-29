package blockedusers

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// BlockedUser is a user the admin can unblock, with the no-shows that blocked them.
type BlockedUser struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	BlockedAt string `json:"blocked_at"`
	NoShows   int    `json:"no_shows"`
}

// GET /admin/blocked-users
func Index(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().
		WhereNotNull("blocked_at").
		WhereNull("deleted_at").
		OrderByDesc("blocked_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	list := make([]BlockedUser, len(users))
	for i, user := range users {
		noShows, err := model.Query[models.Appointment]().
			WhereEq("user_id", user.ID).
			WhereEq("status", models.AppointmentNoShow).
			Count(r)
		if err != nil {
			return web.Fail(err)
		}

		list[i] = BlockedUser{ID: user.ID, Name: user.Name, Email: user.Email, BlockedAt: user.BlockedAt.UTC().Format("2006-01-02T15:04:05Z"), NoShows: noShows}
	}

	return inertia.Render("admin/BlockedUsers", inertia.Props{"users": list, "limit": models.NoShowLimit})
}

// DELETE /admin/blocked-users/{user}
func Destroy(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &user, db.Values{"blocked_at": nil}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.blocked-users.index").With("status", lang.Get(r, "User unblocked."))
}
