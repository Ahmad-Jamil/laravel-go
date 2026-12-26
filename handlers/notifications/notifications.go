package notifications

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// GET /notifications
func Index(r *web.Request) *web.Response {
	history, err := model.Query[models.Notification]().
		WhereEq("user_id", r.User[models.User]().ID).
		OrderByDesc("created_at").
		OrderByDesc("id").
		Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("notifications/Index", inertia.Props{
		// Not "notifications": that name is the shared prop the bell reads.
		"history": history.Map(models.Notification.Item),
	})
}
