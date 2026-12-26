package read

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// POST /notifications/read
func Store(r *web.Request) *web.Response {
	_, err := model.Query[models.Notification]().
		WhereEq("user_id", r.User[models.User]().ID).
		WhereNull("read_at").
		Update(r, db.Values{"read_at": date.Now(r)})
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// PUT /notifications/{id}/read marks the notification read and goes to the appointments it is about.
func Update(r *web.Request) *web.Response {
	notification, err := model.Query[models.Notification]().
		WhereEq("id", r.PathValue("id")).
		WhereEq("user_id", r.User[models.User]().ID).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	if notification.ReadAt == nil {
		if err := model.Update(r, &notification, db.Values{"read_at": date.Now(r)}); err != nil {
			return web.Fail(err)
		}
	}

	return web.RedirectRoute("appointments.index")
}
