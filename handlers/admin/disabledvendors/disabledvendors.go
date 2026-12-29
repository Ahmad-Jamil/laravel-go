package disabledvendors

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// POST /admin/vendors/{vendor}/disabled
func Store(r *web.Request) *web.Response {
	vendor, err := model.FromRoute[models.Vendor](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &vendor, db.Values{"status": models.VendorStatusDisabled}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.vendors.index").With("status", lang.Get(r, "Vendor disabled."))
}

// DELETE /admin/vendors/{vendor}/disabled
//
// Enabling gives back the status the owner's email verification allows, so it
// never skips the verification.
func Destroy(r *web.Request) *web.Response {
	vendor, err := model.FromRoute[models.Vendor](r)
	if err != nil {
		return web.Fail(err)
	}

	// The owner deleted their account, so there is nobody to run the vendor.
	if vendor.DeletedAt != nil {
		return web.Abort(http.StatusNotFound)
	}

	status := models.VendorStatusPending
	if vendor.HasVerifiedEmail() {
		status = models.VendorStatusActive
	}

	if err := model.Update(r, &vendor, db.Values{"status": status}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.vendors.index").With("status", lang.Get(r, "Vendor enabled."))
}
