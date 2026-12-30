package models

import "time"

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
