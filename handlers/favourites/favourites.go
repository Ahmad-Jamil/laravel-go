package favourites

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/publicvendors"
	"app/models"
)

// GET /favourites
func Index(r *web.Request) *web.Response {
	user := r.User[models.User]()

	// A vendor that is not active stays a favourite but is left out until it is active again.
	vendors, err := models.VisibleVendors(user).
		WhereIn("id", db.Table("favourite_vendors").Select("vendor_id").WhereEq("user_id", user.ID)).
		With("category").
		OrderBy("name").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	cards := make([]publicvendors.Card, len(vendors))
	for i, vendor := range vendors {
		cards[i] = publicvendors.CardOf(r, vendor)
	}

	return inertia.Render("favourites/Index", inertia.Props{"vendors": cards})
}
