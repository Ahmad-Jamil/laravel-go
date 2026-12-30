package actions

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/models"
)

const publicDisk = "public"

// ErrAccountBlocked means a blocked account asked to be deleted. It stays, so its email and phone stay taken.
var ErrAccountBlocked = errors.New("a blocked account cannot be deleted")

// DeleteAccount closes the user's account. The rows stay, so the appointments, reviews and history the other
// people kept still add up, but the account can no longer log in, its personal data is overwritten, and its
// email and phone are free for a new account. Upcoming appointments on both sides are cancelled first, while
// the notices can still name the people in them.
func DeleteAccount(ctx context.Context, user *models.User) error {
	stored, err := model.Find[models.User](ctx, user.ID)
	if err != nil {
		return err
	}
	if stored.DeletedAt != nil {
		return nil
	}
	if stored.BlockedAt != nil {
		return ErrAccountBlocked
	}

	vendor, err := models.VendorFor(ctx, user.ID)
	if err != nil {
		return err
	}

	now := date.Now(ctx)
	if err := cancelUpcoming(ctx, model.Query[models.Appointment]().WhereEq("user_id", user.ID), now, models.CancelledByUser); err != nil {
		return err
	}
	if vendor != nil {
		if err := cancelUpcoming(ctx, model.Query[models.Appointment]().WhereEq("vendor_id", vendor.ID), now, models.CancelledByVendor); err != nil {
			return err
		}
	}

	files, err := uploadedFiles(ctx, user.ID)
	if err != nil {
		return err
	}

	exports, err := model.Query[models.DataExport]().WhereEq("user_id", user.ID).Pluck[int64](ctx, "id")
	if err != nil {
		return err
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		return maskAccount(ctx, stored, vendor, now)
	})
	if err != nil {
		return err
	}
	user.DeletedAt = &now

	for _, id := range exports {
		removeFile(ctx, models.ExportDisk, models.ExportPath(id))
	}
	for _, path := range files {
		removeFile(ctx, publicDisk, path)
	}

	return nil
}

// ForgetRememberToken clears the remember token of a deleted account, which a logout has just replaced.
func ForgetRememberToken(ctx context.Context, userID int64) error {
	_, err := model.Query[models.User]().WhereEq("id", userID).Update(ctx, db.Values{"remember_token": nil})

	return err
}

// cancelUpcoming cancels the booked appointments and requests of query that have not started. One cancelled meanwhile is
// already done.
func cancelUpcoming(ctx context.Context, query *model.Builder[models.Appointment], now time.Time, by string) error {
	upcoming := query.WhereIn("status", models.HoldingStatuses).WhereGt("starts_at", now)

	for appointment, err := range upcoming.LazyByID(ctx, 100) {
		if err != nil {
			return err
		}

		err := CancelAppointment(ctx, &appointment, by)
		if err != nil && !errors.Is(err, ErrNotBooked) {
			return err
		}
	}

	return nil
}

// maskAccount overwrites the personal data of the user, and of their vendor if they have one. Every address it
// leaves behind is unique and can never be delivered to: the .invalid domain is reserved for that.
func maskAccount(ctx context.Context, user models.User, vendor *models.Vendor, now time.Time) error {
	password, err := hash.Make(ctx, rand.Text())
	if err != nil {
		return err
	}

	_, err = model.Query[models.User]().WhereEq("id", user.ID).Update(ctx, db.Values{
		"name":              "",
		"email":             fmt.Sprintf("deleted-%d@deleted.invalid", user.ID),
		"email_verified_at": nil,
		"remember_token":    nil,
		"country_id":        nil,
		"password":          password,
		"is_admin":          false,
		"deleted_at":        now,
	})
	if err != nil {
		return err
	}

	_, err = model.Query[models.Profile]().WhereEq("user_id", user.ID).Update(ctx, db.Values{
		"phone": nil, "street": nil, "area": nil, "city": nil, "postal_code": nil, "picture_path": nil,
	})
	if err != nil {
		return err
	}

	// The vendor's own customers named this user, and the user's vendor kept other people's names and numbers.
	customers := model.Query[models.VendorCustomer]().WhereEq("user_id", user.ID)
	if vendor != nil {
		customers = customers.OrWhereEq("vendor_id", vendor.ID)
	}
	customerIDs, err := customers.Pluck[int64](ctx, "id")
	if err != nil {
		return err
	}

	persons := []string{fmt.Sprintf("u%d", user.ID)}
	for _, id := range customerIDs {
		persons = append(persons, fmt.Sprintf("c%d", id))
	}
	notes := model.Query[models.VendorCustomerNote]().WhereIn("person", persons)
	if vendor != nil {
		notes = notes.OrWhereEq("vendor_id", vendor.ID)
	}
	if _, err := notes.Delete(ctx); err != nil {
		return err
	}

	if len(customerIDs) > 0 {
		_, err = model.Query[models.VendorCustomer]().WhereIn("id", customerIDs).Update(ctx, db.Values{
			"name":  "",
			"phone": db.Raw("concat('deleted-', id)"),
		})
		if err != nil {
			return err
		}
	}

	appointmentIDs := db.Table("appointments").Select("id").WhereEq("user_id", user.ID)
	if _, err := model.Query[models.Appointment]().WhereEq("user_id", user.ID).Update(ctx, db.Values{"note": nil}); err != nil {
		return err
	}

	// The vendor's notices about this customer's appointments carry their name.
	_, err = model.Query[models.Notification]().
		WhereIn("appointment_id", appointmentIDs).
		WhereEq("audience", models.AudienceVendor).
		Update(ctx, db.Values{"data->customer_name": "", "data->note": nil})
	if err != nil {
		return err
	}

	for _, table := range []string{"notifications", "waitlist_entries", "favourite_vendors", "user_last_login", "sessions", "data_exports"} {
		if _, err := db.Table(table).WhereEq("user_id", user.ID).Delete(ctx); err != nil {
			return err
		}
	}

	if vendor == nil {
		return nil
	}

	_, err = model.Query[models.Vendor]().WhereEq("id", vendor.ID).Update(ctx, db.Values{
		"email":             fmt.Sprintf("deleted-vendor-%d@deleted.invalid", vendor.ID),
		"email_verified_at": nil,
		"phone":             "",
		"street":            nil,
		"area":              nil,
		"city":              nil,
		"postal_code":       nil,
		"sin":               nil,
		"logo_path":         nil,
		"description":       nil,
		"ical_token":        nil,
		"show_contact":      false,
		"booking_enabled":   false,
		"status":            models.VendorStatusDisabled,
		"deleted_at":        now,
	})

	return err
}

// removeFile deletes an upload once the account is masked. A file left behind is only an orphan, so the
// deletion still succeeds.
func removeFile(ctx context.Context, disk, path string) {
	if err := storage.Use(disk).Delete(ctx, path); err != nil {
		slog.ErrorContext(ctx, "file of a deleted account not removed", "disk", disk, "path", path, "error", err)
	}
}

func uploadedFiles(ctx context.Context, userID int64) ([]string, error) {
	var files []string

	profile, err := model.Query[models.Profile]().WhereEq("user_id", userID).First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return nil, err
	}
	if profile.PicturePath != nil {
		files = append(files, *profile.PicturePath)
	}

	vendor, err := model.Query[models.Vendor]().WhereEq("user_id", userID).First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return nil, err
	}
	if vendor.LogoPath != nil {
		files = append(files, *vendor.LogoPath)
	}

	return files, nil
}
