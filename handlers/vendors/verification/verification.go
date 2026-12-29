package verification

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"strconv"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/mails"
	"app/models"
)

const linkLifetime = time.Hour

// Send queues the business email verification link. It does nothing for a
// vendor whose email is already verified.
func Send(r *web.Request, vendor *models.Vendor) error {
	if vendor.HasVerifiedEmail() {
		return nil
	}

	link, err := urls.TemporarySignedRoute(r, "vendor.verify", linkLifetime,
		"id", strconv.FormatInt(vendor.ID, 10), "hash", emailHash(vendor.Email))
	if err != nil {
		return err
	}

	return mail.To(vendor).Queue(r, mails.VendorVerification{
		Subject:  lang.Get(r, "Confirm the business email for :name", "name", vendor.Name),
		Heading:  lang.Get(r, "One step to open your bookings"),
		Greeting: lang.Get(r, "Hello :name,", "name", vendor.Name),
		Intro: lang.Get(r, "Thank you for registering :name. Confirm that this is your business email and your vendor account becomes active.",
			"name", vendor.Name),
		Button:    lang.Get(r, "Confirm business email"),
		URL:       link,
		NextTitle: lang.Get(r, "Once it is confirmed, you can:"),
		Next: []string{
			lang.Get(r, "Set your working hours, days off and services."),
			lang.Get(r, "Let customers find you and book online, at any time."),
			lang.Get(r, "Book customers who phone, and send them reminders."),
		},
		Expiry: lang.Get(r, "The link works for :minutes minutes. If you did not register a vendor, you can ignore this email.",
			"minutes", int(linkLifetime.Minutes())),
		Fallback: lang.Get(r, "If the button does not work, copy this address into your browser:"),
	})
}

// POST /vendor/verification-notification
func Resend(r *web.Request) *web.Response {
	vendor, err := models.VendorFor(r, r.User[models.User]().ID)
	if err != nil {
		return web.Fail(err)
	}
	if vendor == nil {
		return web.RedirectRoute("vendor.show")
	}

	if err := Send(r, vendor); err != nil {
		return web.Fail(err)
	}

	if vendor.HasVerifiedEmail() {
		return web.RedirectRoute("vendor.show")
	}

	return web.RedirectRoute("vendor.show").With("status", lang.Get(r, "We've sent a new verification link to :email.", "email", vendor.Email))
}

// GET /vendor/verify/{id}/{hash}
//
// The route validates the link's signature and expiry. Here the link must also
// belong to the logged-in user's vendor and to its current business email.
func Verify(r *web.Request) *web.Response {
	vendor, err := models.VendorFor(r, r.User[models.User]().ID)
	if err != nil {
		return web.Fail(err)
	}
	if vendor == nil || !matches(r.PathValue("id"), strconv.FormatInt(vendor.ID, 10)) ||
		!matches(r.PathValue("hash"), emailHash(vendor.Email)) {
		return web.Abort(http.StatusForbidden)
	}

	if vendor.HasVerifiedEmail() {
		return web.RedirectRoute("vendor.show")
	}

	values := db.Values{"email_verified_at": time.Now().UTC()}
	if vendor.Status == models.VendorStatusPending {
		values["status"] = models.VendorStatusActive
	}

	if err := model.Update(r, vendor, values); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("vendor.show").With("status", lang.Get(r, "Your business email is verified."))
}

func emailHash(email string) string {
	sum := sha256.Sum256([]byte(email))

	return hex.EncodeToString(sum[:])
}

func matches(got, want string) bool {
	return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
}
