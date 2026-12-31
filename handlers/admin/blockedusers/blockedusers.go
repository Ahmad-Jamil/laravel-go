package blockedusers

import (
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/admin"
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

	ids := make([]int64, len(users))
	for i, user := range users {
		ids[i] = user.ID
	}

	// Only the no-shows the customer confirmed count toward a block, so only they are shown.
	missed := map[int64]int{}
	if len(ids) > 0 {
		noShows, err := model.Query[models.Appointment]().
			WhereIn("user_id", ids).
			WhereEq("status", models.AppointmentNoShow).
			WhereNotNull("confirmed_at").
			Pluck[int64](r, "user_id")
		if err != nil {
			return web.Fail(err)
		}
		for _, id := range noShows {
			missed[id]++
		}
	}

	list := make([]BlockedUser, len(users))
	for i, user := range users {
		list[i] = BlockedUser{ID: user.ID, Name: user.Name, Email: user.Email, BlockedAt: user.BlockedAt.UTC().Format(time.RFC3339), NoShows: missed[user.ID]}
	}

	return inertia.Render("admin/BlockedUsers", inertia.Props{"users": list, "limit": models.NoShowLimit})
}

// DELETE /admin/blocked-users/{user}
func Destroy(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.UnblockUser(r, &user, admin.Actor(r)); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.blocked-users.index").With("status", lang.Get(r, "User unblocked."))
}
