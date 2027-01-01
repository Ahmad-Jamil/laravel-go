package models

import (
	"context"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/validation"
)

const UnavailableCountryMessage = "Choose one of the available countries."

type Country struct {
	ID             int64     `json:"id"`
	CountryName    string    `json:"country_name"`
	CountryCode    string    `json:"country_code"`
	PhoneExtension string    `json:"phone_extension"`
	Supported      bool      `json:"supported"`
	Timezone       *string   `json:"timezone"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// SupportedCountries returns the supported countries ordered by name, for pickers.
func SupportedCountries(ctx context.Context) ([]Country, error) {
	return model.Query[Country]().WhereEq("supported", true).OrderBy("country_name").Get(ctx)
}

// SelectableCountries returns the supported countries ordered by name, plus the country
// with id *current when current is set and that country is not supported.
func SelectableCountries(ctx context.Context, current *int64) ([]Country, error) {
	return model.Query[Country]().
		WhereGroup(func(q *model.Builder[Country]) *model.Builder[Country] {
			q = q.WhereEq("supported", true)
			if current != nil {
				q = q.OrWhereEq("id", *current)
			}

			return q
		}).
		OrderBy("country_name").
		Get(ctx)
}

// SelectableCountry accepts the id of a supported country, or the country the person already has.
type SelectableCountry struct{ Current *int64 }

func (r SelectableCountry) Validate(ctx context.Context, field validation.Field) error {
	number, ok := field.Number()
	if !ok {
		return field.Fail(UnavailableCountryMessage)
	}
	id := int64(number)
	if r.Current != nil && *r.Current == id {
		return nil
	}

	found, err := model.Query[Country]().WhereEq("id", id).WhereEq("supported", true).Exists(ctx)
	if err != nil {
		return err
	}
	if !found {
		return field.Fail(UnavailableCountryMessage)
	}

	return nil
}
