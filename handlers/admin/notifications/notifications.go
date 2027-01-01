// Package notifications is an admin's own platform notifications.
package notifications

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// GET /admin/notifications
func Index(r *web.Request) *web.Response {
	history, err := model.Query[models.AdminNotification]().
		WhereEq("admin_id", r.User[models.Admin]().ID).
		OrderByRaw("read_at IS NULL DESC").
		OrderByDesc("created_at").
		OrderByDesc("id").
		Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	// Not "notifications": that name is the shared prop the bell reads.
	return inertia.Render("admin/notifications/Index", inertia.Props{"history": history.Map(models.AdminNotification.Item)})
}
