package models

import "time"

type Profile struct {
	ID          int64     `json:"id"`
	UserID      int64     `json:"user_id"`
	Phone       *string   `json:"phone"`
	Street      *string   `json:"street"`
	Area        *string   `json:"area"`
	City        *string   `json:"city"`
	PostalCode  *string   `json:"postal_code"`
	LanguageID  *int64    `json:"language_id"`
	PicturePath *string   `json:"-"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
