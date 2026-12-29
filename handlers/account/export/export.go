package export

import (
	"go.laravel.com/date"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/jobs"
	"app/models"
)

// POST /profile/export
func Store(r *web.Request) *web.Response {
	export := models.DataExport{UserID: r.User[models.User]().ID}
	if err := model.Create(r, &export); err != nil {
		return web.Fail(err)
	}

	if _, err := queue.Dispatch(r, jobs.ExportUserData{ExportID: export.ID}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("profile.edit").With("status", lang.Get(r, "We are collecting your data. We will email you when it is ready."))
}

// GET /profile/export/{id}
//
// The file is the signed-in user's own and is only kept for a day, so anything else is not found.
func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}

	export, err := model.Query[models.DataExport]().
		WhereEq("id", id).
		WhereEq("user_id", r.User[models.User]().ID).
		WhereEq("status", models.ExportReady).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	if export.Expired(date.Now(r)) {
		return web.Abort(404)
	}

	return web.DiskDownload(storage.Use(models.ExportDisk), models.ExportPath(export.ID), "my-data.json")
}
