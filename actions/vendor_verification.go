package actions

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"time"

	"go.laravel.com/lang"
	"go.laravel.com/mail"
	"go.laravel.com/urls"

	"app/mails"
	"app/models"
)

// VendorVerificationLifetime is how long the business email link works.
const VendorVerificationLifetime = time.Hour

// SendVendorVerification queues the business email verification link. It does nothing for a vendor whose
// email is already verified.
func SendVendorVerification(ctx context.Context, vendor *models.Vendor) error {
	if vendor.HasVerifiedEmail() {
		return nil
	}

	sum := sha256.Sum256([]byte(vendor.Email))
	link, err := urls.TemporarySignedRoute(ctx, "vendor.verify", VendorVerificationLifetime,
		"id", strconv.FormatInt(vendor.ID, 10), "hash", hex.EncodeToString(sum[:]))
	if err != nil {
		return err
	}

	return mail.To(vendor).Queue(ctx, mails.VendorVerification{
		Subject:  lang.Get(ctx, "Confirm the business email for :name", "name", vendor.Name),
		Heading:  lang.Get(ctx, "One step to open your bookings"),
		Greeting: lang.Get(ctx, "Hello :name,", "name", vendor.Name),
		Intro: lang.Get(ctx, "Thank you for registering :name. Confirm that this is your business email and your vendor account becomes active.",
			"name", vendor.Name),
		Button:    lang.Get(ctx, "Confirm business email"),
		URL:       link,
		NextTitle: lang.Get(ctx, "Once it is confirmed, you can:"),
		Next: []string{
			lang.Get(ctx, "Set your working hours, days off and services."),
			lang.Get(ctx, "Let customers find you and book online, at any time."),
			lang.Get(ctx, "Book customers who phone, and send them reminders."),
		},
		Expiry: lang.Get(ctx, "The link works for :minutes minutes. If you did not register a vendor, you can ignore this email.",
			"minutes", int(VendorVerificationLifetime.Minutes())),
		Fallback: lang.Get(ctx, "If the button does not work, copy this address into your browser:"),
	})
}
