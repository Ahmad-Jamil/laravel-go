package availability

import (
	"context"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

const (
	defaultOpensAt  = "09:00"
	defaultClosesAt = "17:00"
)

// MaxIntervals is how many intervals a vendor can work in one weekday.
const MaxIntervals = 4

// Interval is a stretch of one weekday the vendor works.
type Interval struct {
	OpensAt  string `json:"opens_at"`
	ClosesAt string `json:"closes_at"`
}

func (i *Interval) Rules() validation.Rules {
	return validation.For(i,
		rule.Field(&i.OpensAt, rule.Required, rule.DateFormat("15:04")),
		rule.Field(&i.ClosesAt, rule.Required, rule.DateFormat("15:04"), rule.Func(func(_ context.Context, field validation.Field) error {
			if i.OpensAt != "" && field.String() <= i.OpensAt {
				return field.Fail("The :attribute must be after the opening time.")
			}

			return nil
		})),
	)
}

// Day is one weekday of the weekly schedule, worked in one or more intervals. A day that is
// not enabled is a weekly day off, and its intervals are ignored.
type Day struct {
	Weekday   int        `json:"weekday"`
	Enabled   bool       `json:"enabled"`
	Intervals []Interval `json:"intervals"`
}

func (d *Day) Rules() validation.Rules {
	return validation.For(d,
		rule.Field(&d.Weekday, rule.Between(0, 6)),
		rule.Field(&d.Intervals, rule.When(d.Enabled, rule.Required, rule.Max(MaxIntervals), rule.Func(func(_ context.Context, field validation.Field) error {
			sorted := d.sorted()
			for i := 1; i < len(sorted); i++ {
				if sorted[i].OpensAt < sorted[i-1].ClosesAt {
					return field.Fail("The intervals of a day must not overlap.")
				}
			}

			return nil
		}))),
	)
}

// sorted is the intervals, earliest first.
func (d Day) sorted() []Interval {
	intervals := slices.Clone(d.Intervals)
	slices.SortFunc(intervals, func(a, b Interval) int { return strings.Compare(a.OpensAt, b.OpensAt) })

	return intervals
}

// Form is the availability form: timezone, slot length and the weekly hours.
type Form struct {
	Timezone    string `json:"timezone"`
	SlotMinutes int    `json:"slot_minutes"`
	Hours       []Day  `json:"hours"`
}

func (f *Form) Rules(r *web.Request) (validation.Rules, error) {
	vendor := models.CurrentVendor(r)

	return validation.For(f,
		rule.Field(&f.Timezone, rule.Required, rule.Timezone),
		rule.Field(&f.SlotMinutes, rule.Required, rule.Between(models.MinSlotMinutes, models.MaxSlotMinutes), rule.Func(func(_ context.Context, field validation.Field) error {
			if f.SlotMinutes%5 != 0 {
				return field.Fail("The :attribute must be a multiple of 5.")
			}

			return nil
		})),
		rule.Field(&f.Hours, rule.Max(7), rule.Func(func(_ context.Context, field validation.Field) error {
			seen := map[int]bool{}
			for _, day := range f.Hours {
				if seen[day.Weekday] {
					return field.Fail("Each weekday can be listed once.")
				}
				seen[day.Weekday] = true
			}

			return nil
		}), rule.Func(func(ctx context.Context, field validation.Field) error {
			stranded, err := f.stranded(ctx, vendor.ID)
			if err != nil {
				return err
			}
			if stranded > 0 {
				return field.Fail(actions.BookingsInTheWayText(ctx, stranded))
			}

			return nil
		})),
	), nil
}

// stranded counts the upcoming appointments and requests that the new weekly hours leave without a stretch
// of working time to stand in. The hours are read in the new timezone, so a timezone change counts too.
func (f *Form) stranded(ctx context.Context, vendorID int64) (int, error) {
	loc, err := time.LoadLocation(f.Timezone)
	if err != nil {
		return 0, nil // the timezone rule reports it
	}

	upcoming, err := model.Query[models.Appointment]().
		WhereEq("vendor_id", vendorID).
		WhereIn("status", models.HoldingStatuses).
		WhereGt("starts_at", date.Now(ctx)).
		Get(ctx)
	if err != nil {
		return 0, err
	}

	stranded := 0
	for _, appointment := range upcoming {
		if !f.covers(appointment.StartsAt.In(loc), appointment.EndsAt.In(loc)) {
			stranded++
		}
	}

	return stranded, nil
}

// covers says whether one interval of an enabled weekday holds the whole stretch from start to end.
func (f *Form) covers(start, end time.Time) bool {
	if end.Format(time.DateOnly) != start.Format(time.DateOnly) {
		return false
	}

	for _, day := range f.Hours {
		if !day.Enabled || day.Weekday != int(start.Weekday()) {
			continue
		}

		for _, interval := range day.Intervals {
			if interval.OpensAt <= start.Format("15:04") && end.Format("15:04") <= interval.ClosesAt {
				return true
			}
		}
	}

	return false
}

// GET /vendor/availability
func Edit(r *web.Request) *web.Response {
	vendor := models.CurrentVendor(r)

	stored, err := model.Query[models.VendorWorkingHours]().WhereEq("vendor_id", vendor.ID).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	daysOff, err := model.Query[models.VendorDayOff]().
		WhereEq("vendor_id", vendor.ID).
		OrderBy("date").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	timeOff, err := model.Query[models.VendorTimeOff]().
		WhereEq("vendor_id", vendor.ID).
		OrderBy("date").
		OrderBy("from_time").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	timezone := ""
	if vendor.Timezone != nil {
		timezone = *vendor.Timezone
	}

	return inertia.Render("vendor/Availability", inertia.Props{
		"availability": map[string]any{
			"timezone":     timezone,
			"slot_minutes": vendor.SlotMinutes,
			"hours":        week(stored),
		},
		"days_off": daysOff,
		"time_off": timeOff,
	})
}

// week lists all seven weekdays, filling the ones the vendor does not work.
func week(stored []models.VendorWorkingHours) []Day {
	days := make([]Day, 7)
	for weekday := range days {
		days[weekday] = Day{Weekday: weekday, Intervals: []Interval{{OpensAt: defaultOpensAt, ClosesAt: defaultClosesAt}}}
	}

	worked := map[int][]Interval{}
	for _, hours := range stored {
		worked[hours.Weekday] = append(worked[hours.Weekday], Interval{OpensAt: hours.OpensAt, ClosesAt: hours.ClosesAt})
	}

	for weekday, intervals := range worked {
		days[weekday] = Day{Weekday: weekday, Enabled: true, Intervals: Day{Intervals: intervals}.sorted()}
	}

	return days
}

// PUT /vendor/availability
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	vendor := models.CurrentVendor(r)

	err = db.Transaction(r, func(ctx context.Context) error {
		err := model.Update(ctx, vendor, db.Values{
			"timezone":     form.Timezone,
			"slot_minutes": form.SlotMinutes,
		})
		if err != nil {
			return err
		}

		return replaceHours(ctx, vendor.ID, form.Hours)
	})
	if err != nil {
		return web.Fail(err)
	}
	actions.RefreshAvailability(r, vendor.ID)

	return web.RedirectRoute("vendor.availability.edit").With("status", lang.Get(r, "Availability saved."))
}

func replaceHours(ctx context.Context, vendorID int64, days []Day) error {
	if _, err := db.Table("vendor_working_hours").WhereEq("vendor_id", vendorID).Delete(ctx); err != nil {
		return err
	}

	var rows []models.VendorWorkingHours
	for _, day := range days {
		if !day.Enabled {
			continue
		}

		for _, interval := range day.sorted() {
			rows = append(rows, models.VendorWorkingHours{
				VendorID: vendorID,
				Weekday:  day.Weekday,
				OpensAt:  interval.OpensAt,
				ClosesAt: interval.ClosesAt,
			})
		}
	}

	if len(rows) == 0 {
		return nil
	}

	return model.CreateMany(ctx, rows)
}
