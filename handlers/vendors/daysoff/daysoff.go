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
	vendor, err := models.VendorFor(r, r.User[models.User]().ID)
	if err != nil {
		return validation.Rules{}, err
	}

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

			return nil
		})),
		rule.Field(&f.Reason, rule.Max(255)),
	), nil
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

	vendor, err := models.VendorFor(r, r.User[models.User]().ID)
	if err != nil {
		return web.Fail(err)
	}

	dayOff := models.VendorDayOff{VendorID: vendor.ID, Date: form.Date, Reason: form.Reason}
	if err := model.Create(r, &dayOff); err != nil {
		return web.Fail(err)
	}
	actions.RefreshAvailability(r, vendor.ID)

	return web.RedirectRoute("vendor.availability.edit").With("status", lang.Get(r, "Day off added."))
}

// DELETE /vendor/days-off/{id}
func Destroy(r *web.Request) *web.Response {
	vendor, err := models.VendorFor(r, r.User[models.User]().ID)
	if err != nil {
		return web.Fail(err)
	}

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
