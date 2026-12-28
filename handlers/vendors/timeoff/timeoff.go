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
	vendor, err := models.VendorFor(r, r.User[models.User]().ID)
	if err != nil {
		return validation.Rules{}, err
	}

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

// POST /vendor/time-off
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	vendor, err := models.VendorFor(r, r.User[models.User]().ID)
	if err != nil {
		return web.Fail(err)
	}

	block := models.VendorTimeOff{VendorID: vendor.ID, Date: form.Date, FromTime: form.FromTime, UntilTime: form.UntilTime, Reason: form.Reason}
	if err := model.Create(r, &block); err != nil {
		return web.Fail(err)
	}
	actions.RefreshAvailability(r, vendor.ID)

	kept, err := bookedInside(r, *vendor, block)
	if err != nil {
		return web.Fail(err)
	}

	message := lang.Get(r, "Time off added.")
	if kept > 0 {
		message += " " + lang.Choice(r, kept, ":count appointment already booked in it was kept.", ":count appointments already booked in it were kept.")
	}

	return web.RedirectRoute("vendor.availability.edit").With("status", message)
}

// bookedInside counts the booked appointments that overlap the block. They stay booked: the vendor
// decides what to do with each.
func bookedInside(ctx context.Context, vendor models.Vendor, block models.VendorTimeOff) (int, error) {
	loc, err := vendor.Location()
	if err != nil {
		return 0, nil
	}

	from, err := time.ParseInLocation("2006-01-02 15:04", block.Date+" "+block.FromTime, loc)
	if err != nil {
		return 0, err
	}
	until, err := time.ParseInLocation("2006-01-02 15:04", block.Date+" "+block.UntilTime, loc)
	if err != nil {
		return 0, err
	}

	count, err := model.Query[models.Appointment]().
		WhereEq("vendor_id", vendor.ID).
		WhereEq("status", models.AppointmentBooked).
		WhereLt("starts_at", until.UTC()).
		WhereGt("ends_at", from.UTC()).
		Count(ctx)

	return int(count), err
}

// DELETE /vendor/time-off/{id}
func Destroy(r *web.Request) *web.Response {
	vendor, err := models.VendorFor(r, r.User[models.User]().ID)
	if err != nil {
		return web.Fail(err)
	}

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
