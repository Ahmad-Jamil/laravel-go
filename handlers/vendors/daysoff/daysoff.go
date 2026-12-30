package daysoff

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Form is a one-off day the vendor cannot be booked.
type Form struct {
	Date   string  `json:"date"`
	Reason *string `json:"reason"`
}

func (f *Form) Rules(r *web.Request) (validation.Rules, error) {
	vendor := models.CurrentVendor(r)

	return validation.For(f,
		rule.Field(&f.Date, rule.Required, rule.DateFormat(time.DateOnly), rule.Func(func(ctx context.Context, field validation.Field) error {
			if f.Date < today(ctx, vendor) {
				return field.Fail("The :attribute must not be in the past.")
			}

			taken, err := model.Query[models.VendorDayOff]().
				WhereEq("vendor_id", vendor.ID).
				WhereEq("date", f.Date).
				Exists(ctx)
			if err != nil {
				return err
			}
			if taken {
				return field.Fail("That day is already a day off.")
			}

			from, to, err := localDay(vendor, f.Date)
			if err != nil {
				return nil // the date format rule reports it
			}
			problem, err := actions.BookingsInTheWay(ctx, vendor.ID, from, to)
			if err != nil {
				return err
			}
			if problem != "" {
				return field.Fail(problem)
			}

			return nil
		})),
		rule.Field(&f.Reason, rule.Max(255)),
	), nil
}

// localDay is the start and the end of the date in the vendor's timezone, or in UTC until one is set.
func localDay(vendor *models.Vendor, day string) (time.Time, time.Time, error) {
	loc, err := vendor.Location()
	if err != nil {
		loc = time.UTC
	}

	from, err := time.ParseInLocation(time.DateOnly, day, loc)

	return from, from.AddDate(0, 0, 1), err
}

// today is the vendor's local date, or the UTC date until a timezone is set.
func today(ctx context.Context, vendor *models.Vendor) string {
	now := date.Now(ctx)
	if loc, err := vendor.Location(); err == nil {
		now = now.In(loc)
	}

	return now.Format(time.DateOnly)
}

// POST /vendor/days-off
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	vendor := models.CurrentVendor(r)

	dayOff := models.VendorDayOff{VendorID: vendor.ID, Date: form.Date, Reason: form.Reason}
	if err := model.Create(r, &dayOff); err != nil {
		return web.Fail(err)
	}
	actions.RefreshAvailability(r, vendor.ID)

	return web.RedirectRoute("vendor.availability.edit").With("status", lang.Get(r, "Day off added."))
}

// DELETE /vendor/days-off/{id}
func Destroy(r *web.Request) *web.Response {
	vendor := models.CurrentVendor(r)

	dayOff, err := model.Query[models.VendorDayOff]().
		WhereEq("vendor_id", vendor.ID).
		WhereEq("id", r.PathValue("id")).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &dayOff); err != nil {
		return web.Fail(err)
	}
	actions.RefreshAvailability(r, vendor.ID)

	return web.RedirectRoute("vendor.availability.edit").With("status", lang.Get(r, "Day off removed."))
}
