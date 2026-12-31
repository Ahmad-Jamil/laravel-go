package overview

import (
	"time"

	"go.laravel.com/inertia"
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

// GET /admin/overview
//
// What the vendors' appointments add up to across the platform, in the admin's time zone.
func Index(r *web.Request) *web.Response {
	period, err := r.Query[dashboard.Period]()
	if err != nil {
		return web.Fail(err)
	}

	zone := admin.Zone(r)
	from, to, problem := period.BoundsIn(r, zone)
	if problem != "" {
		return web.Invalid("to", problem)
	}

	stats, err := models.PlatformStats(r, from, to, zone)
	if err != nil {
		return web.Fail(err)
	}

	vendors, err := models.ActiveVendors().Count(r)
	if err != nil {
		return web.Fail(err)
	}

	users, err := model.Query[models.User]().WhereNull("deleted_at").Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/Overview", inertia.Props{
		"stats":    stats,
		"totals":   Totals{ActiveVendors: vendors, Users: users},
		"from":     from.Format(time.DateOnly),
		"to":       to.AddDate(0, 0, -1).Format(time.DateOnly),
		"timezone": zone.String(),
	})
}
