package vendors

import (
	"go.laravel.com/lang"
	"go.laravel.com/web"

	"app/models"
)

// RequireActive keeps a route for owners whose vendor is active. Everyone else
// goes back to the vendor page, where they can see what is missing.
func RequireActive(r *web.Request, next web.Next) *web.Response {
	vendor, err := models.VendorFor(r, r.User[models.User]().ID)
	if err != nil {
		return web.Fail(err)
	}

	if vendor == nil || vendor.Status != models.VendorStatusActive {
		return web.RedirectRoute("vendor.show").
			With("status", lang.Get(r, "Your vendor must be active to open that page."))
	}

	return next(r.WithContext(models.ContextWithVendor(r, vendor)))
}
