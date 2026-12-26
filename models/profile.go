package models

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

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

// AreaOf is where the user says they live, their area or else their city, or
// nil when they have not said.
func AreaOf(ctx context.Context, userID int64) (*string, error) {
	profile, err := model.Query[Profile]().WhereEq("user_id", userID).First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	if profile.Area != nil {
		return profile.Area, nil
	}

	return profile.City, nil
}
