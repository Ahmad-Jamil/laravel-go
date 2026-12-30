package timeoff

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

// Form is a part of a day, in the vendor's local time, when the vendor cannot be booked.
type Form struct {
	Date      string  `json:"date"`
	FromTime  string  `json:"from_time"`
	UntilTime string  `json:"until_time"`
	Reason    *string `json:"reason"`
}

func (f *Form) Rules(r *web.Request) (validation.Rules, error) {
	vendor := models.CurrentVendor(r)

	return validation.For(f,
		rule.Field(&f.Date, rule.Required, rule.DateFormat(time.DateOnly), rule.Func(func(ctx context.Context, field validation.Field) error {
			if f.Date < today(ctx, vendor) {
				return field.Fail("The :attribute must not be in the past.")
			}

			return nil
		})),
		rule.Field(&f.FromTime, rule.Required, rule.DateFormat("15:04")),
		rule.Field(&f.UntilTime, rule.Required, rule.DateFormat("15:04"), rule.Func(func(_ context.Context, field validation.Field) error {
			if f.FromTime != "" && field.String() <= f.FromTime {
				return field.Fail("The :attribute must be after the start time.")
			}

			return nil
		})),
		rule.Field(&f.Date, rule.Func(func(ctx context.Context, field validation.Field) error {
			from, until, err := f.closedRange(vendor)
			if err != nil {
				return nil // the date and time rules report it
			}

			problem, err := actions.BookingsInTheWay(ctx, vendor.ID, from, until)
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

// closedRange is the stretch of the vendor's day that the form closes, in UTC until a timezone is set.
func (f *Form) closedRange(vendor *models.Vendor) (time.Time, time.Time, error) {
	loc, err := vendor.Location()
	if err != nil {
		loc = time.UTC
	}

	from, err := time.ParseInLocation("2006-01-02 15:04", f.Date+" "+f.FromTime, loc)
	if err != nil {
		return from, from, err
	}
	until, err := time.ParseInLocation("2006-01-02 15:04", f.Date+" "+f.UntilTime, loc)

	return from, until, err
}

// today is the vendor's local date, or the UTC date until a timezone is set.
func today(ctx context.Context, vendor *models.Vendor) string {
	now := date.Now(ctx)
	if loc, err := vendor.Location(); err == nil {
		now = now.In(loc)
	}

	return now.Format(time.DateOnly)
}

// POST /vendor/time-off
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	vendor := models.CurrentVendor(r)

	block := models.VendorTimeOff{VendorID: vendor.ID, Date: form.Date, FromTime: form.FromTime, UntilTime: form.UntilTime, Reason: form.Reason}
	if err := model.Create(r, &block); err != nil {
		return web.Fail(err)
	}
	actions.RefreshAvailability(r, vendor.ID)

	return web.RedirectRoute("vendor.availability.edit").With("status", lang.Get(r, "Time off added."))
}

// DELETE /vendor/time-off/{id}
func Destroy(r *web.Request) *web.Response {
	vendor := models.CurrentVendor(r)

	block, err := model.Query[models.VendorTimeOff]().
		WhereEq("vendor_id", vendor.ID).
		WhereEq("id", r.PathValue("id")).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &block); err != nil {
		return web.Fail(err)
	}
	actions.RefreshAvailability(r, vendor.ID)

	return web.RedirectRoute("vendor.availability.edit").With("status", lang.Get(r, "Time off removed."))
}
