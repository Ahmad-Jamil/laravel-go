package models

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// VendorCustomer is someone a vendor books for when they phone: a name and a phone, and the
// user account behind them when there is one. A vendor's customers are only ever searched by name
// within that vendor.
type VendorCustomer struct {
	model.Model

	ID        int64     `json:"id"`
	VendorID  int64     `json:"vendor_id"`
	UserID    *int64    `json:"user_id"`
	Name      string    `json:"name"`
	CountryID int64     `json:"country_id"`
	Phone     string    `json:"phone"` // without the country prefix
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// RememberCustomer returns the vendor's customer with this phone, creating it when the vendor has
// none yet. A repeat caller is one customer: the name given at the first call is kept, and a user
// found later is linked.
func RememberCustomer(ctx context.Context, vendorID int64, name string, countryID int64, phone string, userID *int64) (VendorCustomer, error) {
	customer, err := model.Query[VendorCustomer]().
		WhereEq("vendor_id", vendorID).
		WhereEq("country_id", countryID).
		WhereEq("phone", phone).
		First(ctx)
	if err == nil {
		if customer.UserID == nil && userID != nil {
			err = model.Update(ctx, &customer, db.Values{"user_id": *userID})
		}

		return customer, err
	}
	if !db.IsNotFound(err) {
		return VendorCustomer{}, err
	}

	customer = VendorCustomer{VendorID: vendorID, UserID: userID, Name: name, CountryID: countryID, Phone: phone}

	return customer, model.Create(ctx, &customer)
}
