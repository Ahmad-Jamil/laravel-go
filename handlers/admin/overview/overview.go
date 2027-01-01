package overview

import (
	"strconv"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/web"

	"app/handlers/vendors/dashboard"
	"app/models"
)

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
// One row per supported country, each counted in its own time zone, and the full statistics of one
// country when it is picked. A country that is not supported falls back to all of them.
func Index(r *web.Request) *web.Response {
	period, err := r.Query[dashboard.Period]()
	if err != nil {
		return web.Fail(err)
	}

	country, ok := pickedCountry(r)
	if !ok {
		return web.Invalid("country", lang.Get(r, "Choose a supported country."))
	}

	countries, err := models.SupportedCountries(r)
	if err != nil {
		return web.Fail(err)
	}

	var selected *models.Country
	for i := range countries {
		if country != nil && countries[i].ID == *country {
			selected = &countries[i]
		}
	}

	// Only the order and the length of the range depend on no zone, so UTC validates them for every country.
	// Without a range, the last 30 days end today in the picked country's zone, or in UTC for all of them.
	zone := time.UTC
	if selected != nil {
		zone = selected.LocationOrUTC()
	}
	from, to, problem := period.BoundsIn(r, zone)
	if problem != "" {
		return web.Invalid("to", problem)
	}
	first, last := calendarDay(from), calendarDay(to.AddDate(0, 0, -1))

	rows, err := models.PlatformStatsByCountry(r, first, last, countries)
	if err != nil {
		return web.Fail(err)
	}
	var total models.CountryStats
	for _, row := range rows {
		total.Add(row)
	}

	props := inertia.Props{
		"rows":                rows,
		"total":               total,
		"countries":           countries,
		"country":             nil,
		"country_unsupported": country != nil && selected == nil,
		"stats":               nil,
		"from":                first.Format(time.DateOnly),
		"to":                  last.Format(time.DateOnly),
		"timezone":            nil,
	}

	if selected != nil {
		stats, err := models.PlatformStats(r, from, to, zone, &selected.ID)
		if err != nil {
			return web.Fail(err)
		}
		props["country"] = selected.ID
		props["stats"] = stats
		props["timezone"] = zone.String()
	}

	return inertia.Render("admin/Overview", props)
}

// calendarDay is the date of t as a UTC midnight, which is how the model takes a calendar day.
func calendarDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
