package favourite

import (
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// POST /vendors/{id}/favourite
func Store(r *web.Request) *web.Response {
	user := r.User[models.User]()

	vendor, err := models.VisibleVendors(user).WhereEq("id", r.PathValue("id")).First(r)
	if err != nil {
		return web.Fail(err)
	}

	_, _, err = model.FirstOrCreate[models.FavouriteVendor](r, db.Values{"user_id": user.ID, "vendor_id": vendor.ID}, nil)
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(fmt.Sprintf("/vendors/%d", vendor.ID)).With("status", lang.Get(r, "Added to your favourites."))
}

// DELETE /vendors/{id}/favourite
func Destroy(r *web.Request) *web.Response {
	_, err := model.Query[models.FavouriteVendor]().
		WhereEq("user_id", r.User[models.User]().ID).
		WhereEq("vendor_id", r.PathValue("id")).
		Delete(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/vendors/"+r.PathValue("id")).With("status", lang.Get(r, "Removed from your favourites."))
}
