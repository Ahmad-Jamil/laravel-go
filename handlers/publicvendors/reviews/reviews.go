// Package reviews is where a signed-in user reviews a vendor they have no appointment with.
package reviews

import (
	"errors"

	"go.laravel.com/lang"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/reviews"
	"app/models"
)

// POST /vendors/{id}/reviews writes a community review: marked as not verified and not counted in the rating.
func Store(r *web.Request) *web.Response {
	vendor, err := models.VisibleVendors(r.User[models.User]()).WhereEq("id", r.PathValue("id")).First(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[reviews.Form]()
	if err != nil {
		return web.Fail(err)
	}

	_, err = actions.ReviewVendor(r, *r.User[models.User](), vendor, form.Input())

	var refused actions.Refused
	if errors.As(err, &refused) {
		return web.Invalid("rating", lang.Get(r, string(refused)))
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(reviews.VendorPage(vendor.ID)).With("status", lang.Get(r, "Thank you for your review."))
}
