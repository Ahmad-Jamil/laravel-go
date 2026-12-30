package favourites

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/publicvendors"
	"app/models"
)

// favourite is a vendor card that says whether the vendor is paused.
type favourite struct {
	publicvendors.Card

	Paused bool `json:"paused"`
}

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

	cards := make([]favourite, len(vendors))
	for i, vendor := range vendors {
		cards[i] = favourite{Card: publicvendors.CardOf(r, vendor), Paused: vendor.Paused()}
	}

	return inertia.Render("favourites/Index", inertia.Props{"vendors": cards})
}
