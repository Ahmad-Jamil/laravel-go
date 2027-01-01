package disabledvendors

import (
	"net/http"

	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/admin"
	"app/models"
)

// POST /admin/vendors/{vendor}/disabled
func Store(r *web.Request) *web.Response {
	vendor, err := model.FromRoute[models.Vendor](r)
	if err != nil {
		return web.Fail(err)
	}

	reason, err := admin.Reason(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.DisableVendor(r, &vendor, admin.Actor(r), reason); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.vendors.show", "vendor", vendor.ID).With("status", lang.Get(r, "Vendor disabled."))
}

// DELETE /admin/vendors/{vendor}/disabled
//
// Enabling gives back the status the owner's email verification allows (see actions.EnableVendor).
func Destroy(r *web.Request) *web.Response {
	vendor, err := model.FromRoute[models.Vendor](r)
	if err != nil {
		return web.Fail(err)
	}

	// The owner deleted their account, so there is nobody to run the vendor.
	if vendor.DeletedAt != nil {
		return web.Abort(http.StatusNotFound)
	}

	reason, err := admin.Reason(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.EnableVendor(r, &vendor, admin.Actor(r), reason); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.vendors.show", "vendor", vendor.ID).With("status", lang.Get(r, "Vendor enabled."))
}
