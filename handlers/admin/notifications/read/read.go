package read

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/admin"
	"app/models"
)

// POST /admin/notifications/read
func Store(r *web.Request) *web.Response {
	if err := actions.MarkAllAdminNotificationsRead(r, r.User[models.Admin]().ID); err != nil {
		return web.Fail(err)
	}

	return admin.Back(r, "admin.notifications.index")
}

// PUT /admin/notifications/{id}/read marks the notification read and opens the page it is about.
func Update(r *web.Request) *web.Response {
	notification, err := model.Query[models.AdminNotification]().
		WhereEq("id", r.PathValue("id")).
		WhereEq("admin_id", r.User[models.Admin]().ID).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.MarkAdminNotificationRead(r, &notification); err != nil {
		return web.Fail(err)
	}

	// A row written some other way may hold any link, so it is checked again before it is followed.
	if notification.URL != nil && actions.SafeNoticeURL(*notification.URL) {
		return web.Redirect(*notification.URL)
	}

	return web.Redirect("/admin/notifications")
}
