package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// livesIn sets the country a user registered with.
func livesIn(t *testing.T, client *laraveltest.Client, user *models.User, country models.Country) {
	t.Helper()

	if err := model.Update(client.Context(), user, db.Values{"country_id": country.ID}); err != nil {
		t.Fatal(err)
	}
}

// vendorIn is an active, bookable vendor named name in country, open on Mondays.
func vendorIn(t *testing.T, client *laraveltest.Client, name string, country models.Country) models.Vendor {
	t.Helper()

	vendor := shop(t, client, name, 1)
	if err := model.Update(client.Context(), &vendor, db.Values{"country_id": country.ID}); err != nil {
		t.Fatal(err)
	}

	return vendor
}

func TestUsersOnlyFindVendorsInTheirOwnCountry(t *testing.T) {
	client := tests.New(t)
	syria, cyprus := client.Create(factories.Country), client.Create(factories.Country)
	vendorIn(t, client, "Damascus Barber", syria)
	vendorIn(t, client, "Nicosia Barber", cyprus)
	user := client.Create(factories.User)
	livesIn(t, client, &user, syria)

	search := client.ActingAs(&user).Get("/vendors").AssertOK().AssertPropCount("vendors.data", 1)
	search.AssertSee("Damascus Barber").AssertDontSee("Nicosia Barber")

	client.ActingAs(&user).Get("/vendors?q=Barber&sort=rating").AssertOK().AssertPropCount("vendors.data", 1)
	client.ActingAs(&user).Get("/").AssertOK().AssertSee("Damascus Barber").AssertDontSee("Nicosia Barber")
}

func TestAVendorInAnotherCountryCannotBeOpenedOrBooked(t *testing.T) {
	client := tests.New(t)
	syria, cyprus := client.Create(factories.Country), client.Create(factories.Country)
	abroad := vendorIn(t, client, "Nicosia Barber", cyprus)
	user := client.Create(factories.User)
	livesIn(t, client, &user, syria)
	browser := client.ActingAs(&user)

	browser.Get(fmt.Sprintf("/vendors/%d", abroad.ID)).AssertNotFound()
	browser.Post(fmt.Sprintf("/vendors/%d/reviews", abroad.ID), url.Values{"rating": {"5"}}).AssertNotFound()
	browser.GetJSON(fmt.Sprintf("/vendors/%d/slots?date=2027-03-08", abroad.ID)).AssertNotFound()
	browser.Post(fmt.Sprintf("/vendors/%d/appointments", abroad.ID), url.Values{"starts_at": {"2027-03-08T07:30:00Z"}}).AssertNotFound()
	browser.Post(fmt.Sprintf("/vendors/%d/waitlist", abroad.ID), url.Values{"date": {"2027-03-08"}}).AssertNotFound()

	client.AssertDatabaseCount("appointments", 0)
}

func TestGuestsAndUsersWithoutACountrySeeEveryVendor(t *testing.T) {
	client := tests.New(t)
	syria, cyprus := client.Create(factories.Country), client.Create(factories.Country)
	vendorIn(t, client, "Damascus Barber", syria)
	abroad := vendorIn(t, client, "Nicosia Barber", cyprus)
	user := client.Create(factories.User) // registered before a country was asked for

	client.Get("/vendors").AssertOK().AssertPropCount("vendors.data", 2)
	client.Get(fmt.Sprintf("/vendors/%d", abroad.ID)).AssertOK()
	client.ActingAs(&user).Get("/vendors").AssertOK().AssertPropCount("vendors.data", 2)
}

func TestAVendorOwnerStillSeesTheirOwnPageAbroad(t *testing.T) {
	client := tests.New(t)
	syria, cyprus := client.Create(factories.Country), client.Create(factories.Country)
	abroad := vendorIn(t, client, "Nicosia Barber", cyprus)
	owner := vendorOwner(t, client, abroad)
	livesIn(t, client, &owner, syria)

	client.ActingAs(&owner).Get(fmt.Sprintf("/vendors/%d", abroad.ID)).AssertOK()
}
