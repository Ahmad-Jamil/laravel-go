package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// smsVendor is an active vendor in the country with +20, with the business phone 5551234567, and its owner.
func smsVendor(t *testing.T, client *laraveltest.Client) (models.Vendor, models.User) {
	t.Helper()

	owner := client.Create(factories.User)

	return vendorWithStatus(t, client, owner, models.VendorStatusActive), owner
}

func setProfile(t *testing.T, client *laraveltest.Client, user models.User, phone *string) {
	t.Helper()

	if err := model.Create(client.Context(), &models.Profile{UserID: user.ID, Phone: phone}); err != nil {
		t.Fatal(err)
	}
}

func inCountry(t *testing.T, client *laraveltest.Client, user models.User, prefix string) {
	t.Helper()

	country := client.Create(factories.Country, func(c *models.Country) { c.PhoneExtension = prefix })
	if err := model.Update(client.Context(), &user, db.Values{"country_id": country.ID}); err != nil {
		t.Fatal(err)
	}
}

func TestNewVendorsAreToldByEmailOnlyThroughTheBusinessPhone(t *testing.T) {
	client := tests.New(t)
	vendor, _ := smsVendor(t, client)

	if vendor.NotifyBy != models.NotifyByEmail || vendor.SMSPhoneSource != models.SMSPhoneBusiness {
		t.Fatalf("defaults = %q, %q", vendor.NotifyBy, vendor.SMSPhoneSource)
	}
	if vendor.UsesSMS() || !vendor.UsesEmail() {
		t.Error("a new vendor should use email and not SMS")
	}
}

func TestTheBusinessNumberUsesTheWorkingCountrysPrefix(t *testing.T) {
	client := tests.New(t)
	vendor, _ := smsVendor(t, client)

	number, err := vendor.SMSNumber(client.Context())
	if err != nil || number != "+205551234567" {
		t.Fatalf("number = %q, %v", number, err)
	}

	// The number is built each time, so it follows a change of working country.
	other := client.Create(factories.Country, func(c *models.Country) { c.PhoneExtension = "+30" })
	if err := model.Update(client.Context(), &vendor, db.Values{"country_id": other.ID}); err != nil {
		t.Fatal(err)
	}

	if number, _ := vendor.SMSNumber(client.Context()); number != "+305551234567" {
		t.Errorf("after changing country, number = %q", number)
	}
}

func TestTheProfileNumberUsesTheOwnersCountryPrefix(t *testing.T) {
	client := tests.New(t)
	vendor, owner := smsVendor(t, client)
	setProfile(t, client, owner, new("6912345678"))
	inCountry(t, client, owner, "+30")

	target, err := vendor.SMSTarget(client.Context(), models.SMSPhoneProfile)
	if err != nil || target.Number != "+306912345678" || target.Problem != "" {
		t.Fatalf("target = %+v, %v", target, err)
	}

	if err := model.Update(client.Context(), &vendor, db.Values{"sms_phone_source": models.SMSPhoneProfile}); err != nil {
		t.Fatal(err)
	}
	if number, _ := vendor.SMSNumber(client.Context()); number != "+306912345678" {
		t.Errorf("SMSNumber with the profile source = %q", number)
	}
}

func TestTheProfileNumberSaysWhatIsMissing(t *testing.T) {
	client := tests.New(t)

	noProfile, _ := smsVendor(t, client)
	noPhone, noPhoneOwner := smsVendor(t, client)
	setProfile(t, client, noPhoneOwner, nil)
	noCountry, noCountryOwner := smsVendor(t, client)
	setProfile(t, client, noCountryOwner, new("6912345678"))
	badNumber, badOwner := smsVendor(t, client)
	setProfile(t, client, badOwner, new("12"))
	inCountry(t, client, badOwner, "+30")

	for name, tc := range map[string]struct {
		vendor models.Vendor
		want   string
	}{
		"no profile":     {noProfile, models.SMSMissingPhone},
		"no phone":       {noPhone, models.SMSMissingPhone},
		"no country":     {noCountry, models.SMSMissingCountry},
		"invalid number": {badNumber, models.SMSInvalidPhone},
	} {
		t.Run(name, func(t *testing.T) {
			target, err := tc.vendor.SMSTarget(client.Context(), models.SMSPhoneProfile)
			if err != nil || target.Number != "" || target.Problem != tc.want {
				t.Fatalf("target = %+v, %v, want problem %q", target, err, tc.want)
			}
		})
	}
}
