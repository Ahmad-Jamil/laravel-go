package settings

import (
	"context"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/vendors/icalfeed"
	"app/models"
)

// GET /vendor/settings
func Edit(r *web.Request) *web.Response {
	vendor := models.CurrentVendor(r)

	business, err := vendor.SMSTarget(r, models.SMSPhoneBusiness)
	if err != nil {
		return web.Fail(err)
	}

	profile, err := vendor.SMSTarget(r, models.SMSPhoneProfile)
	if err != nil {
		return web.Fail(err)
	}

	icalURL := ""
	if vendor.IcalToken != nil {
		icalURL = icalfeed.URL(r, *vendor.IcalToken)
	}

	return inertia.Render("vendor/Settings", inertia.Props{
		// Empty when the calendar feed is off.
		"ical_url":  icalURL,
		"paused_at": vendor.PausedAt,
		"settings": map[string]any{
			"show_contact":     vendor.ShowContact,
			"booking_enabled":  vendor.BookingEnabled,
			"listed":           vendor.Listed,
			"notify_by":        vendor.NotifyBy,
			"sms_phone_source": vendor.SMSPhoneSource,

			"min_notice_minutes":    vendor.MinNoticeMinutes,
			"cancel_cutoff_minutes": vendor.CancelCutoffMinutes,
			"buffer_minutes":        vendor.BufferMinutes,
			"booking_horizon_days":  vendor.BookingHorizonDays,
			"capacity":              vendor.Capacity,
			"requires_approval":     vendor.RequiresApproval,
			// 0 is no limit, as in the form.
			"max_per_day":             orZero(vendor.MaxPerDay),
			"max_active_per_customer": orZero(vendor.MaxActivePerCustomer),
			// 0 is none, as in the form.
			"default_reminder_minutes": defaultReminder(vendor.DefaultReminderMinutes),
		},
		// False until an SMS provider is set up: texts are not sent yet and email is used instead.
		"sms_ready": actions.SMSProviderReady(r),
		// Where SMS would go for each source: the full number, or what is missing.
		"sms_phones": map[string]models.SMSTarget{
			models.SMSPhoneBusiness: business,
			models.SMSPhoneProfile:  profile,
		},
	})
}

// UpdateSettings is the settings form. An unchecked box is not sent, so it reads as false.
// The notification choices keep their current value when they are left out.
type UpdateSettings struct {
	ShowContact    bool    `json:"show_contact"`
	BookingEnabled bool    `json:"booking_enabled"`
	Listed         bool    `json:"listed"`
	NotifyBy       *string `json:"notify_by"`
	SMSPhoneSource *string `json:"sms_phone_source"`

	// The booking policies keep their current value when they are left out.
	MinNoticeMinutes    *int `json:"min_notice_minutes"`
	CancelCutoffMinutes *int `json:"cancel_cutoff_minutes"`
	BufferMinutes       *int `json:"buffer_minutes"`
	BookingHorizonDays  *int `json:"booking_horizon_days"`
	// Capacity is how many appointments the vendor takes at the same time.
	Capacity *int `json:"capacity"`
	// RequiresApproval makes customers' bookings requests the vendor answers. An unchecked box turns it off.
	RequiresApproval bool `json:"requires_approval"`
	// MaxPerDay and MaxActivePerCustomer keep their current value when left out. 0 means no limit.
	MaxPerDay            *int `json:"max_per_day"`
	MaxActivePerCustomer *int `json:"max_active_per_customer"`
	// DefaultReminderMinutes is the reminder for customers the vendor books for. 0 means none.
	DefaultReminderMinutes *int `json:"default_reminder_minutes"`
}

func (f *UpdateSettings) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.NotifyBy, rule.In(models.NotifyByEmail, models.NotifyByEmailSMS, models.NotifyBySMS)),
		rule.Field(&f.SMSPhoneSource, rule.In(models.SMSPhoneBusiness, models.SMSPhoneProfile)),
		rule.Field(&f.MinNoticeMinutes, rule.Between(0, models.MaxPolicyMinutes)),
		rule.Field(&f.CancelCutoffMinutes, rule.Between(0, models.MaxPolicyMinutes)),
		rule.Field(&f.BufferMinutes, rule.Between(0, models.MaxBufferMinutes), multipleOfFive(f.BufferMinutes)),
		rule.Field(&f.BookingHorizonDays, rule.Between(1, models.MaxHorizonDays)),
		rule.Field(&f.Capacity, rule.Between(1, models.MaxCapacity)),
		rule.Field(&f.MaxPerDay, rule.Between(0, models.MaxPerDayLimit)),
		rule.Field(&f.MaxActivePerCustomer, rule.Between(0, models.MaxPerCustomerLimit)),
		rule.Field(&f.DefaultReminderMinutes, rule.In(append([]int{0}, models.ReminderChoices...)...)),
	)
}

// PUT /vendor/settings
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateSettings]()
	if err != nil {
		return web.Fail(err)
	}

	vendor := models.CurrentVendor(r)

	// A paused vendor turns bookings and listing back on by resuming, not here.
	if vendor.Paused() {
		form.BookingEnabled = false
		form.Listed = false
	}

	wasApproving := vendor.RequiresApproval

	// The vendor stays as stored, so the update below sees what changed.
	chosen := *vendor
	if form.NotifyBy != nil {
		chosen.NotifyBy = *form.NotifyBy
	}
	if form.SMSPhoneSource != nil {
		chosen.SMSPhoneSource = *form.SMSPhoneSource
	}

	if chosen.UsesSMS() {
		target, err := chosen.SMSTarget(r, chosen.SMSPhoneSource)
		if err != nil {
			return web.Fail(err)
		}
		if target.Number == "" {
			return web.Invalid("notify_by", smsProblem(r, target.Problem))
		}
	}

	values := db.Values{
		"show_contact":      form.ShowContact,
		"booking_enabled":   form.BookingEnabled,
		"listed":            form.Listed,
		"requires_approval": form.RequiresApproval,
		"notify_by":         chosen.NotifyBy,
		"sms_phone_source":  chosen.SMSPhoneSource,
	}
	for column, value := range map[string]*int{
		"min_notice_minutes":    form.MinNoticeMinutes,
		"cancel_cutoff_minutes": form.CancelCutoffMinutes,
		"buffer_minutes":        form.BufferMinutes,
		"booking_horizon_days":  form.BookingHorizonDays,
		"capacity":              form.Capacity,
	} {
		if value != nil {
			values[column] = *value
		}
	}

	for column, limit := range map[string]*int{
		"max_per_day":             form.MaxPerDay,
		"max_active_per_customer": form.MaxActivePerCustomer,
	} {
		if limit != nil {
			values[column] = nil
			if *limit != 0 {
				values[column] = *limit
			}
		}
	}

	if form.DefaultReminderMinutes != nil {
		values["default_reminder_minutes"] = nil
		if *form.DefaultReminderMinutes != 0 {
			values["default_reminder_minutes"] = *form.DefaultReminderMinutes
		}
	}

	err = model.Update(r, vendor, values)
	if err != nil {
		return web.Fail(err)
	}
	actions.RefreshAvailability(r, vendor.ID)

	// Without approval a waiting request has nobody to answer it, so it is accepted.
	if wasApproving && !form.RequiresApproval {
		if err := actions.AcceptWaitingRequests(r, vendor.ID); err != nil {
			return web.Fail(err)
		}
	}

	status := lang.Get(r, "Settings saved.")
	used, err := seatsInUse(r, *vendor)
	if err != nil {
		return web.Fail(err)
	}
	if used > vendor.Capacity {
		status += " " + lang.Get(r, "Upcoming appointments already take :count at the same time. They stay booked: only new bookings see the new number.", "count", used)
	}

	return web.RedirectRoute("vendor.settings.edit").With("status", status)
}

// seatsInUse is the highest seat an upcoming appointment of the vendor takes, which can be above a capacity
// the vendor has just lowered.
func seatsInUse(ctx context.Context, vendor models.Vendor) (int, error) {
	seats, err := model.Query[models.Appointment]().
		WhereEq("vendor_id", vendor.ID).
		WhereIn("status", models.HoldingStatuses).
		WhereGt("starts_at", date.Now(ctx)).
		WhereNotNull("seat").
		Pluck[int](ctx, "seat")
	if err != nil {
		return 0, err
	}

	return slices.Max(append(seats, 0)), nil
}

func orZero(limit *int) int {
	if limit == nil {
		return 0
	}

	return *limit
}

func defaultReminder(minutes *int) int {
	if minutes == nil {
		return 0
	}

	return *minutes
}

func multipleOfFive(value *int) validation.Rule {
	return rule.Func(func(_ context.Context, field validation.Field) error {
		if value != nil && *value%5 != 0 {
			return field.Fail("The :attribute must be a multiple of 5.")
		}

		return nil
	})
}

// smsProblem says what to fix before SMS can be chosen.
func smsProblem(r *web.Request, problem string) string {
	switch problem {
	case models.SMSMissingCountry:
		return lang.Get(r, "Choose your country in your profile before choosing SMS.")
	case models.SMSInvalidPhone:
		return lang.Get(r, "That phone number is not valid for SMS. Check it before choosing SMS.")
	}

	return lang.Get(r, "Add a phone number before choosing SMS.")
}
