package availability

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

const (
	defaultOpensAt  = "09:00"
	defaultClosesAt = "17:00"
)

// Day is one weekday of the weekly schedule. A day that is not enabled is a
// weekly day off.
type Day struct {
	Weekday  int    `json:"weekday"`
	Enabled  bool   `json:"enabled"`
	OpensAt  string `json:"opens_at"`
	ClosesAt string `json:"closes_at"`
}

func (d *Day) Rules() validation.Rules {
	return validation.For(d,
		rule.Field(&d.Weekday, rule.Between(0, 6)),
		rule.Field(&d.OpensAt, rule.When(d.Enabled, rule.Required, rule.DateFormat("15:04"))),
		rule.Field(&d.ClosesAt, rule.When(d.Enabled, rule.Required, rule.DateFormat("15:04"), rule.Func(func(_ context.Context, field validation.Field) error {
			if d.OpensAt != "" && field.String() <= d.OpensAt {
				return field.Fail("The :attribute must be after the opening time.")
			}

			return nil
		}))),
	)
}

// Form is the availability form: timezone, slot length and the weekly hours.
type Form struct {
	Timezone    string `json:"timezone"`
	SlotMinutes int    `json:"slot_minutes"`
	Hours       []Day  `json:"hours"`
}

func (f *Form) Rules() validation.Rules {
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
		})),
	)
}

// GET /vendor/availability
func Edit(r *web.Request) *web.Response {
	vendor, err := models.VendorFor(r, r.User[models.User]().ID)
	if err != nil {
		return web.Fail(err)
	}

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
	})
}

// week lists all seven weekdays, filling the ones the vendor does not work.
func week(stored []models.VendorWorkingHours) []Day {
	days := make([]Day, 7)
	for weekday := range days {
		days[weekday] = Day{Weekday: weekday, OpensAt: defaultOpensAt, ClosesAt: defaultClosesAt}
	}

	for _, hours := range stored {
		days[hours.Weekday] = Day{Weekday: hours.Weekday, Enabled: true, OpensAt: hours.OpensAt, ClosesAt: hours.ClosesAt}
	}

	return days
}

// PUT /vendor/availability
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	vendor, err := models.VendorFor(r, r.User[models.User]().ID)
	if err != nil {
		return web.Fail(err)
	}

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

	return web.RedirectRoute("vendor.availability.edit").With("status", lang.Get(r, "Availability saved."))
}

func replaceHours(ctx context.Context, vendorID int64, days []Day) error {
	if _, err := db.Table("vendor_working_hours").WhereEq("vendor_id", vendorID).Delete(ctx); err != nil {
		return err
	}

	var rows []models.VendorWorkingHours
	for _, day := range days {
		if day.Enabled {
			rows = append(rows, models.VendorWorkingHours{
				VendorID: vendorID,
				Weekday:  day.Weekday,
				OpensAt:  day.OpensAt,
				ClosesAt: day.ClosesAt,
			})
		}
	}

	if len(rows) == 0 {
		return nil
	}

	return model.CreateMany(ctx, rows)
}
