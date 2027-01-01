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

func namedCountry(client *laraveltest.Client, name string, supported bool) models.Country {
	return client.Create(factories.Country, func(c *models.Country) {
		c.CountryName = name
		if supported {
			factories.Supported(nil, c)
		}
	})
}

func switchOff(t *testing.T, client *laraveltest.Client, country models.Country) {
	t.Helper()

	if _, err := db.Table("countries").WhereEq("id", country.ID).Update(client.Context(), db.Values{"supported": false}); err != nil {
		t.Fatal(err)
	}
}

func TestSelectableCountriesAreTheSupportedOnes(t *testing.T) {
	client := tests.New(t)
	namedCountry(client, "Cyprus", true)
	namedCountry(client, "Austria", true)
	namedCountry(client, "Egypt", false)

	got, err := models.SelectableCountries(client.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].CountryName != "Austria" || got[1].CountryName != "Cyprus" {
		t.Fatalf("countries = %+v, want Austria and Cyprus", got)
	}
}

func TestSelectableCountriesKeepThePersonsOwnCountry(t *testing.T) {
	client := tests.New(t)
	cyprus := namedCountry(client, "Cyprus", true)
	egypt := namedCountry(client, "Egypt", false)

	got, err := models.SelectableCountries(client.Context(), &egypt.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].CountryName != "Cyprus" || got[1].CountryName != "Egypt" {
		t.Fatalf("countries = %+v, want Cyprus and Egypt once each", got)
	}

	got, err = models.SelectableCountries(client.Context(), &cyprus.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("countries = %+v, want Cyprus once", got)
	}
}

func TestRegistrationOffersOnlySupportedCountries(t *testing.T) {
	client := tests.New(t)
	namedCountry(client, "Cyprus", true)
	namedCountry(client, "Greece", false)

	client.Get("/register").AssertOK().
		AssertPropCount("countries", 1).
		AssertProp("countries.0.country_name", "Cyprus")
}

func TestRegistrationRefusesAnUnsupportedCountry(t *testing.T) {
	client := tests.New(t)
	greece := namedCountry(client, "Greece", false)

	client.Post("/register", registrationForm("a@example.com", validPassword, greece.ID)).
		AssertInvalid("country_id").
		AssertGuest()
	client.AssertDatabaseMissing("users", db.Values{"email": "a@example.com"})
}

func TestRegistrationWithNoSupportedCountryOffersNone(t *testing.T) {
	client := tests.New(t)
	namedCountry(client, "Greece", false)

	client.Get("/register").AssertOK().AssertPropCount("countries", 0)
}

func TestProfileKeepsAnUnsupportedOwnCountry(t *testing.T) {
	client := tests.New(t)
	namedCountry(client, "Cyprus", true)
	greece := namedCountry(client, "Greece", false)
	namedCountry(client, "Egypt", false)
	user := client.Create(factories.User)
	countryOf(t, client, user, greece.ID)
	user.CountryID = &greece.ID

	client.ActingAs(&user).Get("/profile").AssertOK().AssertPropCount("countries", 2)

	form := profileForm(user, greece.ID)
	form.Set("name", "New Name")
	client.ActingAs(&user).Post("/profile", form).AssertRedirect("/profile")
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "name": "New Name", "country_id": greece.ID})
}

func TestProfileRefusesSwitchingToAnUnsupportedCountry(t *testing.T) {
	client := tests.New(t)
	cyprus := namedCountry(client, "Cyprus", true)
	egypt := namedCountry(client, "Egypt", false)
	user := client.Create(factories.User)
	countryOf(t, client, user, cyprus.ID)
	user.CountryID = &cyprus.ID

	client.ActingAs(&user).Post("/profile", profileForm(user, egypt.ID)).AssertInvalid("country_id")
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "country_id": cyprus.ID})
}

func TestVendorCreateOffersOnlySupportedCountries(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	fx := newSupportedVendorFixtures(client)
	namedCountry(client, "Egypt", false)

	client.ActingAs(&user).Get("/vendor/create").AssertOK().
		AssertPropCount("countries", 1).
		AssertProp("countries.0.id", fx.country.ID)
}

func TestVendorCreateRefusesAnUnsupportedCountry(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	fx := newSupportedVendorFixtures(client)
	fx.country = namedCountry(client, "Egypt", false)

	client.ActingAs(&user).Post("/vendor", fx.form("biz@example.com")).AssertInvalid("country_id")
	client.AssertDatabaseMissing("vendors", db.Values{"email": "biz@example.com"})
}

func TestVendorEditKeepsItsUnsupportedCountry(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	fx := newSupportedVendorFixtures(client)
	client.ActingAs(&user).Post("/vendor", fx.form("biz@example.com")).AssertRedirect("/vendor")
	switchOff(t, client, fx.country)
	namedCountry(client, "Cyprus", true)

	client.ActingAs(&user).Get("/vendor/edit").AssertOK().AssertPropCount("countries", 2)

	form := fx.form("biz@example.com")
	form.Set("name", "Acme Electric")
	client.ActingAs(&user).Post("/vendor/update", form).AssertRedirect("/vendor")

	vendor, err := model.Query[models.Vendor]().WhereEq("user_id", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if vendor.Name != "Acme Electric" || vendor.CountryID != fx.country.ID {
		t.Fatalf("vendor is %q in %d, want renamed and still in its country", vendor.Name, vendor.CountryID)
	}
}

func TestVendorEditRefusesMovingToAnUnsupportedCountry(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	fx := newSupportedVendorFixtures(client)
	client.ActingAs(&user).Post("/vendor", fx.form("biz@example.com")).AssertRedirect("/vendor")

	fx.country = namedCountry(client, "Egypt", false)
	client.ActingAs(&user).Post("/vendor/update", fx.form("biz@example.com")).AssertInvalid("country_id")
}
