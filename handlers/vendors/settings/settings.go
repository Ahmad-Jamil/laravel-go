package settings

import (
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

// GET /vendor/settings
func Edit(r *web.Request) *web.Response {
	vendor, err := models.VendorFor(r, r.User[models.User]().ID)
	if err != nil {
		return web.Fail(err)
	}

	business, err := vendor.SMSTarget(r, models.SMSPhoneBusiness)
	if err != nil {
		return web.Fail(err)
	}

	profile, err := vendor.SMSTarget(r, models.SMSPhoneProfile)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("vendor/Settings", inertia.Props{
		"settings": map[string]any{
			"show_contact":     vendor.ShowContact,
			"booking_enabled":  vendor.BookingEnabled,
			"notify_by":        vendor.NotifyBy,
			"sms_phone_source": vendor.SMSPhoneSource,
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
	NotifyBy       *string `json:"notify_by"`
	SMSPhoneSource *string `json:"sms_phone_source"`
}

func (f *UpdateSettings) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.NotifyBy, rule.In(models.NotifyByEmail, models.NotifyByEmailSMS, models.NotifyBySMS)),
		rule.Field(&f.SMSPhoneSource, rule.In(models.SMSPhoneBusiness, models.SMSPhoneProfile)),
	)
}

// PUT /vendor/settings
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateSettings]()
	if err != nil {
		return web.Fail(err)
	}

	vendor, err := models.VendorFor(r, r.User[models.User]().ID)
	if err != nil {
		return web.Fail(err)
	}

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

	err = model.Update(r, vendor, db.Values{
		"show_contact":     form.ShowContact,
		"booking_enabled":  form.BookingEnabled,
		"notify_by":        chosen.NotifyBy,
		"sms_phone_source": chosen.SMSPhoneSource,
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("vendor.settings.edit").With("status", lang.Get(r, "Settings saved."))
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
