package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func usersURL(country int64, extra url.Values) string {
	query := url.Values{"country": {fmt.Sprint(country)}}
	for key, values := range extra {
		query[key] = values
	}

	return "/admin/users?" + query.Encode()
}

func TestUsersPageNeedsAPermission(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.RolesView)

	actingAdmin(client, &staff).Get("/admin/users").AssertForbidden()
}

func TestUsersPageWithoutACountryShowsOnlyThePicker(t *testing.T) {
	client := tests.New(t)
	supportAllCountries(t, client)
	staff := roleAdmin(client, models.UsersView)
	country := client.Create(factories.Country)
	supportAllCountries(t, client)
	directoryUser(t, client, country.ID)

	browser := actingAdmin(client, &staff)
	browser.Get("/admin/users").AssertOK().
		AssertInertia("admin/users/Index").
		AssertPropCount("users", 0).
		AssertProp("errors.country", "Choose a supported country.")

	browser.Get("/admin/users?country=abc").AssertOK().AssertPropCount("users", 0).AssertProp("errors.country", "Choose a supported country.")

	unsupported := client.Create(factories.Country)
	if _, err := dbUnsupport(client, unsupported.ID); err != nil {
		t.Fatal(err)
	}
	directoryUser(t, client, unsupported.ID)
	browser.Get(usersURL(unsupported.ID, nil)).AssertOK().AssertPropCount("users", 0).AssertProp("errors.country", "Choose a supported country.")
	browser.Get(usersURL(country.ID, url.Values{"activated": {"maybe"}})).AssertOK().AssertPropCount("users", 0).AssertProp("errors.activated", "The selected activated is invalid.")
}

func TestUsersPageListsTheChosenCountry(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.UsersView)
	here, there := client.Create(factories.Country), client.Create(factories.Country)
	supportAllCountries(t, client)
	mine := directoryUser(t, client, here.ID)
	directoryUser(t, client, there.ID)

	actingAdmin(client, &staff).Get(usersURL(here.ID, nil)).AssertOK().
		AssertPropCount("users.data", 1).
		AssertProp("users.data.0.id", mine.ID).
		AssertProp("users.data.0.name", mine.Name).
		AssertProp("filters.country", here.ID).
		AssertProp("zone", "Asia/Nicosia")
}

func TestUsersPageKeepsFiltersInPagination(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.UsersView)
	country := client.Create(factories.Country)
	supportAllCountries(t, client)
	for range 26 {
		directoryUser(t, client, country.ID, func(u *models.User) { u.EmailVerifiedAt = nil })
	}

	page := actingAdmin(client, &staff).Get(usersURL(country.ID, url.Values{"activated": {"no"}})).AssertOK().
		AssertPropCount("users.data", 25)
	page.AssertSee("activated=no")
	page.AssertSee("page=2")

	actingAdmin(client, &staff).Get(usersURL(country.ID, url.Values{"activated": {"no"}, "page": {"2"}})).AssertOK().
		AssertPropCount("users.data", 1)
	actingAdmin(client, &staff).Get(usersURL(country.ID, url.Values{"page": {"99"}})).AssertOK().
		AssertPropCount("users.data", 0)
}

func TestUsersPageNeverReturnsAFullEmail(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.UsersView)
	country := client.Create(factories.Country)
	supportAllCountries(t, client)
	user := directoryUser(t, client, country.ID, func(u *models.User) { u.Email = "jane@example.com" })

	actingAdmin(client, &staff).Get(usersURL(country.ID, nil)).AssertOK().
		AssertProp("users.data.0.email", "j***@example.com").
		AssertDontSee(user.Email)
}
