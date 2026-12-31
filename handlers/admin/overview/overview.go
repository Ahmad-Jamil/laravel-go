package overview

import (
	"strconv"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/admin"
	"app/handlers/vendors/dashboard"
	"app/models"
)

// Totals are the platform's size right now, whatever the range.
type Totals struct {
	ActiveVendors int `json:"active_vendors"`
	Users         int `json:"users"`
}

// Filter narrows the overview to one supported country. Empty means every supported country.
type Filter struct {
	Country *int64 `json:"country"`
}

// pickedCountry reads the country parameter strictly: r.Query drops a value that is not a number, which
// would show every country for a crafted URL.
func pickedCountry(r *web.Request) (*int64, bool) {
	raw := r.URL.Query().Get("country")
	if raw == "" {
		return nil, true
	}

	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return nil, false
	}

	return &id, true
}

// GET /admin/overview
//
// What the vendors' appointments add up to across the platform, in the admin's time zone.
func Index(r *web.Request) *web.Response {
	period, err := r.Query[dashboard.Period]()
	if err != nil {
		return web.Fail(err)
	}

	filter, err := r.Query[Filter]()
	if err != nil {
		return web.Fail(err)
	}

	country, ok := pickedCountry(r)
	if !ok {
		return web.Invalid("country", lang.Get(r, "Choose a supported country."))
	}
	filter.Country = country

	countries, err := models.SupportedCountries(r)
	if err != nil {
		return web.Fail(err)
	}

	var selected *models.Country
	for i := range countries {
		if filter.Country != nil && countries[i].ID == *filter.Country {
			selected = &countries[i]
		}
	}
	if filter.Country != nil && selected == nil {
		return web.Invalid("country", lang.Get(r, "Choose a supported country."))
	}

	zone := admin.Zone(r)
	from, to, problem := period.BoundsIn(r, zone)
	if problem != "" {
		return web.Invalid("to", problem)
	}

	stats, err := models.PlatformStats(r, from, to, zone, filter.Country)
	if err != nil {
		return web.Fail(err)
	}

	supported := db.Table("countries").Select("id").WhereEq("supported", true)
	vendorsQuery, usersQuery := models.ActiveVendors(), model.Query[models.User]().WhereNull("deleted_at")
	if filter.Country != nil {
		vendorsQuery, usersQuery = vendorsQuery.WhereEq("country_id", *filter.Country), usersQuery.WhereEq("country_id", *filter.Country)
	} else {
		vendorsQuery, usersQuery = vendorsQuery.WhereIn("country_id", supported), usersQuery.WhereIn("country_id", supported)
	}

	vendors, err := vendorsQuery.Count(r)
	if err != nil {
		return web.Fail(err)
	}

	users, err := usersQuery.Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/Overview", inertia.Props{
		"stats":     stats,
		"countries": countries,
		"country":   filter.Country,
		"totals":    Totals{ActiveVendors: vendors, Users: users},
		"from":      from.Format(time.DateOnly),
		"to":        to.AddDate(0, 0, -1).Format(time.DateOnly),
		"timezone":  zone.String(),
	})
}
