package vendorslots

import (
	"time"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// Day is the local date, in the vendor's timezone, whose free slots are asked for.
type Day struct {
	Date string `json:"date"`
}

func (d *Day) Rules() validation.Rules {
	return validation.For(d,
		rule.Field(&d.Date, rule.Required, rule.DateFormat(time.DateOnly)),
	)
}

// GET /vendors/{id}/slots
func Index(r *web.Request) *web.Response {
	vendor, err := models.ActiveVendors().
		WhereEq("booking_enabled", true).
		WhereEq("id", r.PathValue("id")).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	day, err := r.Query[Day]()
	if err != nil {
		return web.Fail(err)
	}

	return slotsOf(r, vendor, day.Date)
}

func slotsOf(r *web.Request, vendor models.Vendor, date string) *web.Response {
	free, err := models.FreeSlots(r, vendor, date)
	if err != nil {
		return web.Fail(err)
	}

	slots := make([]string, len(free))
	for i, slot := range free {
		slots[i] = slot.Format(time.RFC3339)
	}

	return web.JSON(map[string]any{"slots": slots})
}

// GET /vendor/slots
//
// The vendor's own free slots, which they can book for a customer even when online booking is switched off.
func Own(r *web.Request) *web.Response {
	vendor, err := models.VendorFor(r, r.User[models.User]().ID)
	if err != nil {
		return web.Fail(err)
	}

	day, err := r.Query[Day]()
	if err != nil {
		return web.Fail(err)
	}

	return slotsOf(r, *vendor, day.Date)
}
