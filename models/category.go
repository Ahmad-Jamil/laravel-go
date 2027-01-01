package models

import (
	"context"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/validation"
)

// UnavailableCategoryMessage is what a vendor sees after picking a category that is not enabled.
const UnavailableCategoryMessage = "Choose one of the available categories."

// Category starts disabled. Only enabled categories are offered to vendors and visitors.
type Category struct {
	ID           int64     `json:"id"`
	Name         string    `json:"name"`
	Enabled      bool      `json:"enabled"`
	Vendors      []Vendor  `json:"-" model:"has_many"`
	VendorsCount *int      `json:"vendors_count,omitzero" model:"count"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// EnabledCategories are the categories vendors and visitors may see, by name.
func EnabledCategories(ctx context.Context) ([]Category, error) {
	return model.Query[Category]().WhereEq("enabled", true).OrderBy("name").Get(ctx)
}

// EnabledCategory accepts the id of an enabled category, or the category the vendor already has.
type EnabledCategory struct{ Current *int64 }

func (r EnabledCategory) Validate(ctx context.Context, field validation.Field) error {
	number, ok := field.Number()
	if !ok {
		return field.Fail(UnavailableCategoryMessage)
	}
	id := int64(number)
	if r.Current != nil && *r.Current == id {
		return nil
	}

	found, err := model.Query[Category]().WhereEq("id", id).WhereEq("enabled", true).Exists(ctx)
	if err != nil {
		return err
	}
	if !found {
		return field.Fail(UnavailableCategoryMessage)
	}

	return nil
}
