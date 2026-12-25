package verification

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"strconv"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/web"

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

	return mail.To(vendor).Queue(r, mail.Message{
		Subject: "Verify your business email",
		Text: "Verify the business email for " + vendor.Name + " to activate your vendor account.\n\n" +
			link + "\n\n" +
			"The link works for " + strconv.Itoa(int(linkLifetime.Minutes())) + " minutes. " +
			"If you didn't register a vendor, you can ignore this email.",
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

	return web.RedirectRoute("vendor.show").With("status", "We've sent a new verification link to "+vendor.Email+".")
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

	return web.RedirectRoute("vendor.show").With("status", "Your business email is verified.")
}

func emailHash(email string) string {
	sum := sha256.Sum256([]byte(email))

	return hex.EncodeToString(sum[:])
}

func matches(got, want string) bool {
	return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
}
