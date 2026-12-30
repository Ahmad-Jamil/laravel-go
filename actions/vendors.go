package actions

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/model"

	"app/models"
)

// DisableVendor hides the vendor from the public and cancels its upcoming appointments and waiting requests,
// on the vendor's side, so the customers are told. Appointments that already started are left for the
// platform to settle.
func DisableVendor(ctx context.Context, vendor *models.Vendor) error {
	if err := model.Update(ctx, vendor, db.Values{"status": models.VendorStatusDisabled}); err != nil {
		return err
	}

	return cancelUpcoming(ctx, model.Query[models.Appointment]().WhereEq("vendor_id", vendor.ID), date.Now(ctx), models.CancelledByVendor)
}

// BookingsInTheWay is why the vendor cannot close the range from..to: the text says how many appointments
// and requests still hold it. It is empty when nothing does.
func BookingsInTheWay(ctx context.Context, vendorID int64, from, to time.Time) (string, error) {
	count, err := models.HoldingCount(ctx, vendorID, from, to)
	if err != nil || count == 0 {
		return "", err
	}

	return BookingsInTheWayText(ctx, count), nil
}

// BookingsInTheWayText is the refusal for count appointments that hold the time the vendor wants to close.
func BookingsInTheWayText(ctx context.Context, count int) string {
	return lang.Choice(ctx, count, "You have :count appointment in that time: cancel or move it first.", "You have :count appointments in that time: cancel or move them first.")
}
