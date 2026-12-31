package actions

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
)

// CountrySupport is what an admin sets on a country: whether the platform supports it and its time zone.
type CountrySupport struct {
	Supported bool
	Timezone  string
}

// ErrCountryInUse is returned when admins still have the country, so it must stay supported.
type ErrCountryInUse struct{ Admins int }

func (ErrCountryInUse) Error() string {
	return "Admins use this country's time zone: change their country first (:count)."
}

// UpdateCountrySupport supports or un-supports the country and sets its time zone, and audits what changed.
// Supporting needs a time zone that time.LoadLocation accepts, or a validation error on "timezone" comes back.
// Un-supporting a country that admins have gives ErrCountryInUse. Un-supporting keeps the time zone.
func UpdateCountrySupport(ctx context.Context, country *models.Country, input CountrySupport, by models.AdminActor, reason string) error {
	if input.Supported {
		if _, err := time.LoadLocation(input.Timezone); err != nil || input.Timezone == "" || input.Timezone == "Local" {
			var invalid validation.Errors
			invalid.Add("timezone", lang.Get(ctx, "Choose a valid time zone."))

			return &web.InputError{Fields: invalid}
		}
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		var previous string
		if country.Timezone != nil {
			previous = *country.Timezone
		}

		timezone := previous
		if input.Supported {
			timezone = input.Timezone
		}

		action := ""
		switch {
		case input.Supported && !country.Supported:
			action = "country.supported"
		case !input.Supported && country.Supported:
			action = "country.unsupported"
		case input.Supported && timezone != previous:
			action = "country.timezone_changed"
		default:
			return nil
		}

		if action == "country.unsupported" {
			admins, err := model.Query[models.Admin]().WhereEq("country_id", country.ID).Count(ctx)
			if err != nil {
				return err
			}
			if admins > 0 {
				return ErrCountryInUse{Admins: int(admins)}
			}
		}

		var stored any
		if timezone != "" {
			stored = timezone
		}
		if err := model.Update(ctx, country, db.Values{"supported": input.Supported, "timezone": stored}); err != nil {
			return err
		}

		return by.Audit(ctx, models.AuditEntry{
			Action:      action,
			SubjectType: "country",
			SubjectID:   &country.ID,
			CountryID:   &country.ID,
			Reason:      &reason,
			Changes:     map[string]any{"timezone": []string{previous, timezone}},
		})
	})
}
