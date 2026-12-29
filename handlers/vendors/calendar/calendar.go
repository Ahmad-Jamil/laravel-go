package calendar

import (
	"time"

	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/appointments"
	"app/models"
)

// maxDays is the longest range asked for: a month grid of six weeks.
const maxDays = 42

// Range is the local dates, in the vendor's timezone, from the first day to the last, both included.
type Range struct {
	From string `json:"from"`
	To   string `json:"to"`
}

func (q *Range) Rules() validation.Rules {
	return validation.For(q,
		rule.Field(&q.From, rule.Required, rule.DateFormat(time.DateOnly)),
		rule.Field(&q.To, rule.Required, rule.DateFormat(time.DateOnly)),
	)
}

// Hours is when the vendor works on one weekday, as local "15:04" times.
type Hours struct {
	OpensAt  string `json:"opens_at"`
	ClosesAt string `json:"closes_at"`
}

// GET /vendor/calendar
//
// The vendor's booked appointments in a range of days, with what the grid needs to draw
// them: the zone the days are in, the slot length, the weekly hours and the days off.
func Index(r *web.Request) *web.Response {
	vendor, err := models.VendorFor(r, r.User[models.User]().ID)
	if err != nil {
		return web.Fail(err)
	}

	days, err := r.Query[Range]()
	if err != nil {
		return web.Fail(err)
	}

	location, zone := time.UTC, "UTC"
	if vendor.Timezone != nil {
		if loaded, err := vendor.Location(); err == nil {
			location, zone = loaded, *vendor.Timezone
		}
	}

	first, _ := time.ParseInLocation(time.DateOnly, days.From, location)
	after, _ := time.ParseInLocation(time.DateOnly, days.To, location)
	after = after.AddDate(0, 0, 1)

	if !after.After(first) || after.Sub(first) > maxDays*24*time.Hour+3*time.Hour {
		return web.Invalid("to", lang.Get(r, "The range must be between 1 and 42 days."))
	}

	booked, err := model.Query[models.Appointment]().
		WhereEq("vendor_id", vendor.ID).
		WhereIn("status", []string{models.AppointmentPending, models.AppointmentBooked, models.AppointmentCompleted, models.AppointmentNoShow}).
		WhereGe("starts_at", first.UTC()).
		WhereLt("starts_at", after.UTC()).
		With("vendor", "user", "vendor_customer").
		OrderBy("starts_at").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	workingHours, err := model.Query[models.VendorWorkingHours]().WhereEq("vendor_id", vendor.ID).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	hours := make(map[int]Hours, len(workingHours))
	// A weekday worked in several intervals is shown as one span, from the first opening to the last closing.
	for _, day := range workingHours {
		span, worked := hours[day.Weekday]
		if !worked {
			hours[day.Weekday] = Hours{OpensAt: day.OpensAt, ClosesAt: day.ClosesAt}
			continue
		}

		hours[day.Weekday] = Hours{OpensAt: min(span.OpensAt, day.OpensAt), ClosesAt: max(span.ClosesAt, day.ClosesAt)}
	}

	off, err := model.Query[models.VendorDayOff]().
		WhereEq("vendor_id", vendor.ID).
		WhereGe("date", days.From).
		WhereLe("date", days.To).
		OrderBy("date").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	daysOff := make([]string, len(off))
	for i, day := range off {
		daysOff[i] = day.Date
	}

	items := appointments.Items(booked, func(a models.Appointment) string { return a.CustomerName() })
	if err := appointments.ShowCustomerRatings(r, *vendor, items); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"timezone":     zone,
		"slot_minutes": vendor.SlotMinutes,
		"hours":        hours,
		"days_off":     daysOff,
		"appointments": items,
	})
}
