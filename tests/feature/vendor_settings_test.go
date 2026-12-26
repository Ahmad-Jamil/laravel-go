package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// vendorWithStatus gives the user a vendor in the given status.
func vendorWithStatus(t *testing.T, client *laraveltest.Client, user models.User, status string) models.Vendor {
	t.Helper()

	fx := newVendorFixtures(client)
	vendor := models.Vendor{
		UserID:     user.ID,
		CategoryID: fx.category.ID,
		CountryID:  fx.country.ID,
		Name:       "Acme Plumbing",
		Type:       models.VendorTypeCompany,
		Email:      user.Email,
		Phone:      "5551234567",
		Status:     status,
	}
	if status != models.VendorStatusPending {
		verifiedAt := user.CreatedAt
		vendor.EmailVerifiedAt = &verifiedAt
	}
	if err := model.Create(client.Context(), &vendor); err != nil {
		t.Fatalf("creating a vendor: %v", err)
	}

	return vendor
}

func TestGuestsCannotOpenVendorSettings(t *testing.T) {
	client := tests.New(t)

	client.Get("/vendor/settings").AssertRedirect("/login")
}

func TestVendorSettingsNeedAnActiveVendor(t *testing.T) {
	client := tests.New(t)

	for name, status := range map[string]string{
		"pending":  models.VendorStatusPending,
		"disabled": models.VendorStatusDisabled,
	} {
		t.Run(name, func(t *testing.T) {
			user := client.Create(factories.User)
			vendorWithStatus(t, client, user, status)

			browser := client.NewBrowser().ActingAs(&user)
			browser.Get("/vendor/settings").AssertRedirect("/vendor")
			browser.Put("/vendor/settings", url.Values{"booking_enabled": {"1"}}).AssertRedirect("/vendor")
		})
	}

	client.AssertDatabaseMissing("vendors", db.Values{"booking_enabled": true})
}

func TestUsersWithoutAVendorCannotOpenVendorSettings(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/vendor/settings").AssertRedirect("/vendor")
}

func TestActiveVendorsSeeTheirSettings(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	vendorWithStatus(t, client, user, models.VendorStatusActive)

	client.ActingAs(&user).Get("/vendor/settings").
		AssertOK().
		AssertProp("settings.show_contact", false).
		AssertProp("settings.booking_enabled", false)
}

func TestActiveVendorsCanChangeTheirSettings(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	vendor := vendorWithStatus(t, client, user, models.VendorStatusActive)

	client.ActingAs(&user).
		Put("/vendor/settings", url.Values{"show_contact": {"1"}, "booking_enabled": {"1"}}).
		AssertRedirect("/vendor/settings")

	client.AssertDatabaseHas("vendors", db.Values{"id": vendor.ID, "show_contact": true, "booking_enabled": true})

	client.ActingAs(&user).Put("/vendor/settings", url.Values{"booking_enabled": {"1"}})

	client.AssertDatabaseHas("vendors", db.Values{"id": vendor.ID, "show_contact": false, "booking_enabled": true})
}

func TestVendorSettingsNeverChangeTheStatus(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	vendor := vendorWithStatus(t, client, user, models.VendorStatusActive)

	client.ActingAs(&user).Put("/vendor/settings", url.Values{"status": {"disabled"}})

	client.AssertDatabaseHas("vendors", db.Values{"id": vendor.ID, "status": "active"})
}
