package picture

import (
	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
)

const disk = "public"

// DELETE /profile/picture
func Destroy(r *web.Request) *web.Response {
	user := r.User[models.User]()

	profile, err := model.Query[models.Profile]().WhereEq("user_id", user.ID).First(r)
	if db.IsNotFound(err) || err == nil && profile.PicturePath == nil {
		return web.RedirectRoute("profile.edit")
	}
	if err != nil {
		return web.Fail(err)
	}

	path := *profile.PicturePath

	if err := model.Update(r, &profile, db.Values{"picture_path": nil}); err != nil {
		return web.Fail(err)
	}

	// A failed removal only leaves an orphaned file; the picture is already unlinked...
	_ = storage.Use(disk).Delete(r, path)

	return web.RedirectRoute("profile.edit").With("status", lang.Get(r, "Profile picture removed."))
}
