package models

import (
	"context"
	"time"

	"go.laravel.com/model"
)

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
