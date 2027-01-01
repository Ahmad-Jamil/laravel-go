package actions

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
)

// CountryStaysSupported is the validation error for any request that would take a country out of support.
func CountryStaysSupported(ctx context.Context) error {
	var invalid validation.Errors
	invalid.Add("supported", lang.Get(ctx, "A supported country cannot be un-supported."))

	return &web.InputError{Fields: invalid}
}

// UpdateCountrySupport makes a country one that people can register in and audits it with the reason. The time zone
// is the capital's, stored when the country was seeded, and nothing in a request can change it. A country that is
// already supported comes back as a validation error on "supported": support is one way. A stored zone that is
// empty or does not load is a data problem and returns a plain error.
func UpdateCountrySupport(ctx context.Context, country *models.Country, by models.AdminActor, reason string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		current, err := model.Find[models.Country](ctx, country.ID)
		if err != nil {
			return err
		}
		if current.Supported {
			return CountryStaysSupported(ctx)
		}

		if current.Timezone == nil || *current.Timezone == "" || *current.Timezone == "Local" {
			return errors.New("country " + current.CountryCode + " has no capital time zone")
		}
		if _, err := time.LoadLocation(*current.Timezone); err != nil {
			return errors.New("country " + current.CountryCode + " has an invalid time zone: " + err.Error())
		}

		changed, err := db.Table("countries").
			WhereEq("id", current.ID).
			WhereEq("supported", false).
			Update(ctx, db.Values{"supported": true, "updated_at": db.Raw("CURRENT_TIMESTAMP")})
		if err != nil {
			return err
		}
		if changed == 0 {
			return CountryStaysSupported(ctx)
		}

		country.Supported = true
		country.Timezone = current.Timezone

		return by.Audit(ctx, models.AuditEntry{
			Action:      "country.supported",
			SubjectType: "country",
			SubjectID:   &current.ID,
			CountryID:   &current.ID,
			Reason:      &reason,
			Changes:     map[string]any{"supported": []bool{false, true}, "timezone": *current.Timezone},
		})
	})
}
