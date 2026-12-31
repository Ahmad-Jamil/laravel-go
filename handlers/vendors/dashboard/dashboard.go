package dashboard

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/web"

	"app/models"
)

const (
	// MaxDays is the longest range a vendor can look at.
	MaxDays = 366
	// defaultDays is how far back the dashboard looks when no range is chosen.
	defaultDays = 30
)

// Period is a range of the vendor's local dates, both included. Neither date means the last 30 days.
type Period struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// Bounds resolves the period into the first moment of its first day and the first moment after its last
// day, in the vendor's timezone, with the local dates they came from. A message says what is wrong with it.
func (q Period) Bounds(r *web.Request, vendor *models.Vendor) (from, to time.Time, zone *time.Location, problem string) {
	zone = time.UTC
	if loaded, err := vendor.Location(); err == nil && vendor.Timezone != nil {
		zone = loaded
	}

	from, to, problem = q.BoundsIn(r, zone)

	return from, to, zone, problem
}

// BoundsIn is Bounds for dates in any time zone, such as the admin's.
func (q Period) BoundsIn(r *web.Request, zone *time.Location) (from, to time.Time, problem string) {
	if q.From == "" && q.To == "" {
		today := date.Now(r).In(zone)
		q.To = today.Format(time.DateOnly)
		q.From = today.AddDate(0, 0, 1-defaultDays).Format(time.DateOnly)
	}

	if q.From == "" || q.To == "" {
		return from, to, lang.Get(r, "Choose the first and the last day.")
	}

	first, err := time.ParseInLocation(time.DateOnly, q.From, zone)
	if err != nil {
		return from, to, lang.Get(r, "Choose the first and the last day.")
	}
	last, err := time.ParseInLocation(time.DateOnly, q.To, zone)
	if err != nil {
		return from, to, lang.Get(r, "Choose the first and the last day.")
	}

	after := last.AddDate(0, 0, 1)
	if !after.After(first) {
		return from, to, lang.Get(r, "The last day cannot be before the first.")
	}
	if first.AddDate(0, 0, MaxDays).Before(after) {
		return from, to, lang.Get(r, "The range cannot be longer than :days days.", "days", MaxDays)
	}

	return first, after, ""
}

// GET /vendor/dashboard
func Index(r *web.Request) *web.Response {
	vendor := models.CurrentVendor(r)

	period, err := r.Query[Period]()
	if err != nil {
		return web.Fail(err)
	}

	from, to, zone, problem := period.Bounds(r, vendor)
	if problem != "" {
		return web.Invalid("to", problem)
	}

	stats, err := models.VendorStats(r, vendor.ID, from, to, zone)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("vendor/Dashboard", inertia.Props{
		"stats":    stats,
		"from":     from.Format(time.DateOnly),
		"to":       to.AddDate(0, 0, -1).Format(time.DateOnly),
		"timezone": zone.String(),
	})
}
