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
// platform to settle. The admin and the reason are kept, and the change is audited.
func DisableVendor(ctx context.Context, vendor *models.Vendor, by models.AdminActor, reason string) error {
	now := date.Now(ctx)
	previous := vendor.Status

	err := db.Transaction(ctx, func(ctx context.Context) error {
		err := model.Update(ctx, vendor, db.Values{
			"status":          models.VendorStatusDisabled,
			"disabled_at":     now,
			"disabled_by":     by.AdminID,
			"disabled_reason": reason,
		})
		if err != nil {
			return err
		}

		return by.Audit(ctx, models.AuditEntry{
			Action:      "vendor.disabled",
			SubjectType: "vendor",
			SubjectID:   &vendor.ID,
			CountryID:   &vendor.CountryID,
			Reason:      &reason,
			Changes:     map[string]any{"status": []string{previous, models.VendorStatusDisabled}},
		})
	})
	if err != nil {
		return err
	}

	return cancelUpcoming(ctx, model.Query[models.Appointment]().WhereEq("vendor_id", vendor.ID), now, models.CancelledByVendor)
}

// EnableVendor gives back the status the owner's email verification allows, so it never skips the
// verification. It clears who disabled the vendor and why, and audits the change.
func EnableVendor(ctx context.Context, vendor *models.Vendor, by models.AdminActor, reason string) error {
	status := models.VendorStatusPending
	if vendor.HasVerifiedEmail() {
		status = models.VendorStatusActive
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		err := model.Update(ctx, vendor, db.Values{
			"status":          status,
			"disabled_at":     nil,
			"disabled_by":     nil,
			"disabled_reason": nil,
		})
		if err != nil {
			return err
		}

		return by.Audit(ctx, models.AuditEntry{
			Action:      "vendor.enabled",
			SubjectType: "vendor",
			SubjectID:   &vendor.ID,
			CountryID:   &vendor.CountryID,
			Reason:      &reason,
			Changes:     map[string]any{"status": []string{models.VendorStatusDisabled, status}},
		})
	})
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

// PauseVendor hides the vendor and closes it to booking. Like a day off, it is refused while bookings or
// requests are still waiting; the problem says how many, and is empty when the vendor paused.
func PauseVendor(ctx context.Context, vendor *models.Vendor) (string, error) {
	now := date.Now(ctx)

	count, err := models.HoldingFrom(ctx, vendor.ID, now)
	if err != nil {
		return "", err
	}
	if count > 0 {
		return BookingsInTheWayText(ctx, count), nil
	}

	_, err = model.Query[models.Vendor]().
		WhereEq("id", vendor.ID).
		WhereNull("paused_at").
		Update(ctx, db.Values{"paused_at": now, "listed": false, "booking_enabled": false})

	return "", err
}

// ResumeVendor lists the vendor again and opens it to booking.
func ResumeVendor(ctx context.Context, vendor *models.Vendor) error {
	_, err := model.Query[models.Vendor]().
		WhereEq("id", vendor.ID).
		WhereNotNull("paused_at").
		Update(ctx, db.Values{"paused_at": nil, "listed": true, "booking_enabled": true})

	return err
}
