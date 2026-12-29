package models

import (
	"context"
	"time"

	"go.laravel.com/model"
)

// FavouriteVendor is a vendor a user keeps to come back to. It stays while the vendor is not active, so the
// vendor comes back to the list when it is active again.
type FavouriteVendor struct {
	model.Model

	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	VendorID  int64     `json:"vendor_id"`
	CreatedAt time.Time `json:"created_at"`
}

// IsFavourite reports whether the user keeps the vendor among their favourites.
func IsFavourite(ctx context.Context, userID, vendorID int64) (bool, error) {
	return model.Query[FavouriteVendor]().WhereEq("user_id", userID).WhereEq("vendor_id", vendorID).Exists(ctx)
}
