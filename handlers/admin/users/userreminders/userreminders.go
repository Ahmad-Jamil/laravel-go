package userreminders

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/admin"
	"app/models"
)

// POST /admin/users/{user}/reminders
func Store(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	reason, err := admin.Reason(r)
	if err != nil {
		return web.Fail(err)
	}

	result, err := actions.SendActivationReminders(r, models.ReminderUser, []int64{user.ID}, reason, admin.Actor(r))
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.users.show", "user", user.ID).With("status", admin.ReminderFlash(r, result, 0))
}
