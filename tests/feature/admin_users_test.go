package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"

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

func TestUsersPageWithoutACountryOpensOnTheAdminsOwn(t *testing.T) {
	client := tests.New(t)
	supportAllCountries(t, client)
	staff := roleAdmin(client, models.UsersView)

	browser := actingAdmin(client, &staff)
	own := fmt.Sprintf("/admin/users?country=%d", staff.CountryID)
	browser.Get("/admin/users").AssertRedirect(own)
	browser.Get("/admin/users?country=abc").AssertRedirect(own)
	browser.Get("/admin/users?country=").AssertRedirect(own)
	browser.Get("/admin/users?search=jane&page=2").AssertRedirect(own + "&page=2&search=jane")
}

func TestUsersPageDefaultsToTheFirstSupportedCountryWhenTheAdminsIsNot(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.UsersView)
	other := client.Create(factories.Country)
	if _, err := db.Table("countries").Update(client.Context(), db.Values{"supported": false}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Table("countries").WhereEq("id", other.ID).Update(client.Context(), db.Values{"supported": true}); err != nil {
		t.Fatal(err)
	}

	browser := actingAdmin(client, &staff)
	browser.Get("/admin/users").AssertRedirect(fmt.Sprintf("/admin/users?country=%d", other.ID))
	browser.Get(usersURL(other.ID, nil)).AssertOK().AssertPropCount("countries", 1)
}

func TestUsersPageWithNoSupportedCountryIsAnEmptyState(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.UsersView)
	directoryUser(t, client, client.Create(factories.Country).ID)
	if _, err := db.Table("countries").Update(client.Context(), db.Values{"supported": false}); err != nil {
		t.Fatal(err)
	}

	actingAdmin(client, &staff).Get("/admin/users").AssertOK().
		AssertInertia("admin/users/Index").
		AssertPropCount("countries", 0).
		AssertPropCount("users", 0)
}

func TestUsersPageRefusesUnsupportedCountriesAndUnknownValues(t *testing.T) {
	client := tests.New(t)
	supportAllCountries(t, client)
	staff := roleAdmin(client, models.UsersView)
	country := client.Create(factories.Country)
	supportAllCountries(t, client)
	directoryUser(t, client, country.ID)

	browser := actingAdmin(client, &staff)
	unsupported := client.Create(factories.Country)
	if _, err := dbUnsupport(client, unsupported.ID); err != nil {
		t.Fatal(err)
	}
	directoryUser(t, client, unsupported.ID)
	browser.Get(usersURL(unsupported.ID, nil)).AssertOK().AssertPropCount("users", 0).AssertProp("errors.country", "Choose a supported country.")
	browser.Get(usersURL(country.ID, url.Values{"status": {"maybe"}})).AssertOK().AssertPropCount("users", 0).AssertProp("errors.status", "The selected status is invalid.")
	browser.Get(usersURL(country.ID, url.Values{"status": {"disabled"}})).AssertOK().AssertPropCount("users", 0).AssertProp("errors.status", "The selected status is invalid.")
	browser.Get(usersURL(country.ID, url.Values{"created_before": {"yesterday"}})).AssertOK().AssertPropCount("users", 0).AssertProp("errors.created_before", "The created before field must match the format 2006-01-02.")
}

func TestOldUserFilterParametersRedirectToStatus(t *testing.T) {
	client := tests.New(t)
	supportAllCountries(t, client)
	staff := roleAdmin(client, models.UsersView)
	browser := actingAdmin(client, &staff)
	base := fmt.Sprintf("/admin/users?country=%d", staff.CountryID)

	for query, want := range map[string]string{
		"blocked=yes":                 base + "&status=blocked",
		"activated=yes":               base + "&status=activated",
		"activated=no":                base + "&status=not_activated",
		"activated=no&blocked=yes":    base + "&status=blocked",
		"activated=yes&search=jane":   base + "&search=jane&status=activated",
		"blocked=no&search=jane":      base + "&search=jane",
		"activated=maybe&page=3":      base + "&page=3",
		"activated=no&status=blocked": base + "&status=blocked",
	} {
		browser.Get(fmt.Sprintf("/admin/users?country=%d&%s", staff.CountryID, query)).AssertRedirect(want)
	}

	// Nothing in the query can move the redirect off the users list.
	for _, hostile := range []string{"//evil.test", "https://evil.test", "/\\evil.test", "@evil.test"} {
		response := browser.WithoutRedirects().Get("/admin/users?activated=yes&next=" + url.QueryEscape(hostile) + "&country=" + fmt.Sprint(staff.CountryID))
		location := response.Header.Get("Location")
		if !strings.HasPrefix(location, "/admin/users?") {
			t.Fatalf("location = %q", location)
		}
	}
}

func TestUsersPageDefaultsTheDateToTodayInTheCountryZone(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.UsersView)
	country := client.Create(factories.Country)
	supportAllCountries(t, client)
	setZone(t, client, country.ID, "Asia/Nicosia")
	zone := mustZone(t, "Asia/Nicosia")
	today := directoryUser(t, client, country.ID)
	old := directoryUser(t, client, country.ID)
	if _, err := db.Table("users").WhereEq("id", old.ID).Update(client.Context(), db.Values{"created_at": client.Now().AddDate(0, 0, -3)}); err != nil {
		t.Fatal(err)
	}
	future := directoryUser(t, client, country.ID)
	if _, err := db.Table("users").WhereEq("id", future.ID).Update(client.Context(), db.Values{"created_at": client.Now().AddDate(0, 0, 2)}); err != nil {
		t.Fatal(err)
	}

	browser := actingAdmin(client, &staff)
	browser.Get(usersURL(country.ID, nil)).AssertOK().
		AssertProp("filters.created_before", client.Now().In(zone).Format(time.DateOnly)).
		AssertPropCount("users.data", 2).
		AssertProp("users.data.0.id", today.ID).
		AssertProp("users.data.1.id", old.ID)

	browser.Get(usersURL(country.ID, url.Values{"created_before": {client.Now().AddDate(0, 0, -5).In(zone).Format(time.DateOnly)}})).AssertOK().
		AssertPropCount("users.data", 0)
}

func TestUsersPageShowsOneStatusPerUser(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.UsersView)
	country := client.Create(factories.Country)
	supportAllCountries(t, client)
	blocked := directoryUser(t, client, country.ID, func(u *models.User) { u.BlockedAt = new(client.Now()) })

	actingAdmin(client, &staff).Get(usersURL(country.ID, url.Values{"status": {"blocked"}})).AssertOK().
		AssertPropCount("users.data", 1).
		AssertProp("users.data.0.id", blocked.ID).
		AssertProp("users.data.0.status", "blocked")
	actingAdmin(client, &staff).Get(usersURL(country.ID, url.Values{"status": {"activated"}})).AssertOK().
		AssertPropCount("users.data", 0)
}

func TestUsersPageListsTheChosenCountry(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.UsersView)
	here, there := client.Create(factories.Country), client.Create(factories.Country)
	supportAllCountries(t, client)
	setZone(t, client, here.ID, "Asia/Nicosia")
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

	page := actingAdmin(client, &staff).Get(usersURL(country.ID, url.Values{"status": {"not_activated"}})).AssertOK().
		AssertPropCount("users.data", 25)
	page.AssertSee("status=not_activated")
	page.AssertSee("page=2")

	actingAdmin(client, &staff).Get(usersURL(country.ID, url.Values{"status": {"not_activated"}, "page": {"2"}})).AssertOK().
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
