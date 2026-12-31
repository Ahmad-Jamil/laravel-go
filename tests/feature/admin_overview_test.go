package feature_test

import (
	"net/url"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestOverviewRequiresAdmin(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.NewBrowser().Get("/admin/overview").AssertRedirect("/admin/login")
	client.NewBrowser().ActingAs(&user).Get("/admin/overview").AssertRedirect("/admin/login")

	boss := admin(client)
	actingAdmin(client, &boss).Get("/admin/overview").AssertOK()
}

func TestOverviewCounts(t *testing.T) {
	client := tests.New(t)
	one := availableVendor(t, client)
	two := vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusActive)
	disabled := vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusActive)
	if err := model.Update(client.Context(), &disabled, db.Values{"status": models.VendorStatusDisabled}); err != nil {
		t.Fatal(err)
	}

	customer := client.Create(factories.User)
	bookedFor(t, client, one, customer, "2027-03-08T07:00:00Z")
	done := bookedFor(t, client, two, customer, "2027-03-09T07:00:00Z")
	closed(t, client, done, models.AppointmentCompleted)
	missed := bookedFor(t, client, one, customer, "2027-03-10T07:00:00Z")
	closed(t, client, missed, models.AppointmentNoShow)
	away := bookedFor(t, client, one, customer, "2027-03-11T07:00:00Z")
	closed(t, client, away, models.AppointmentCancelled, models.CancelledByVendor)
	bookedFor(t, client, one, customer, "2027-05-11T07:00:00Z") // outside the range

	supportAllCountries(t, client)
	if _, err := db.Table("users").Update(client.Context(), db.Values{"country_id": one.CountryID}); err != nil {
		t.Fatal(err)
	}

	boss := admin(client)
	actingAdmin(client, &boss).Get("/admin/overview?from=2027-03-01&to=2027-03-31").AssertOK().
		AssertProp("stats.booked", 1).
		AssertProp("stats.completed", 1).
		AssertProp("stats.no_show", 1).
		AssertProp("stats.cancelled", 1).
		AssertProp("stats.cancelled_by_vendor", 1).
		AssertProp("stats.no_show_rate", 0.5).
		AssertProp("totals.active_vendors", 2).
		AssertProp("totals.users", 4)
}

func TestTheOverviewUsesTheAdminsTimeZone(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	bookedFor(t, client, vendor, customer, "2027-03-10T22:30:00Z") // 11 March in Nicosia
	client.TravelTo(time.Date(2027, 3, 10, 23, 30, 0, 0, time.UTC))
	supportAllCountries(t, client)

	boss := admin(client)
	actingAdmin(client, &boss).Get("/admin/overview?from=2027-03-11&to=2027-03-11").AssertOK().
		AssertProp("stats.booked", 1).
		AssertProp("timezone", "Asia/Nicosia")
	actingAdmin(client, &boss).Get("/admin/overview?from=2027-03-10&to=2027-03-10").AssertOK().
		AssertProp("stats.booked", 0)
}

func supportAllCountries(t *testing.T, client *laraveltest.Client) {
	t.Helper()

	if _, err := db.Table("countries").Update(client.Context(), db.Values{"supported": true}); err != nil {
		t.Fatal(err)
	}
}

func countryOf(t *testing.T, client *laraveltest.Client, user models.User, countryID int64) {
	t.Helper()

	if _, err := db.Table("users").WhereEq("id", user.ID).Update(client.Context(), db.Values{"country_id": countryID}); err != nil {
		t.Fatal(err)
	}
}

func TestOverviewCountsOnlySupportedCountriesByDefault(t *testing.T) {
	client := tests.New(t)
	inside := availableVendor(t, client)
	outside := vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusActive)
	if _, err := db.Table("countries").WhereEq("id", inside.CountryID).Update(client.Context(), db.Values{"supported": true}); err != nil {
		t.Fatal(err)
	}

	owner := client.Create(factories.User)
	countryOf(t, client, owner, inside.CountryID)
	stranger := client.Create(factories.User)
	countryOf(t, client, stranger, outside.CountryID)
	client.Create(factories.User) // no country at all

	customer := client.Create(factories.User)
	bookedFor(t, client, inside, customer, "2027-03-08T07:00:00Z")
	bookedFor(t, client, outside, customer, "2027-03-09T07:00:00Z")

	boss := admin(client)
	actingAdmin(client, &boss).Get("/admin/overview?from=2027-03-01&to=2027-03-31").AssertOK().
		AssertProp("stats.booked", 1).
		AssertProp("totals.active_vendors", 1).
		AssertProp("totals.users", 1).
		AssertProp("country", nil)
}

func TestOverviewCanBeNarrowedToOneCountry(t *testing.T) {
	client := tests.New(t)
	one := availableVendor(t, client)
	two := vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusActive)
	supportAllCountries(t, client)

	inOne := client.Create(factories.User)
	countryOf(t, client, inOne, one.CountryID)
	inTwo := client.Create(factories.User)
	countryOf(t, client, inTwo, two.CountryID)
	another := client.Create(factories.User)
	countryOf(t, client, another, two.CountryID)

	customer := client.Create(factories.User)
	bookedFor(t, client, one, customer, "2027-03-08T07:00:00Z")
	bookedFor(t, client, two, customer, "2027-03-09T07:00:00Z")
	bookedFor(t, client, two, customer, "2027-03-10T07:00:00Z")

	boss := admin(client)
	actingAdmin(client, &boss).Get("/admin/overview?from=2027-03-01&to=2027-03-31&country="+strconv.FormatInt(two.CountryID, 10)).AssertOK().
		AssertProp("stats.booked", 2).
		AssertProp("totals.active_vendors", 1).
		AssertProp("totals.users", 2).
		AssertProp("country", two.CountryID)
}

func TestOverviewRefusesACountryThatIsNotSupported(t *testing.T) {
	client := tests.New(t)
	unsupported := client.Create(factories.Country)
	boss := admin(client)

	for _, value := range []string{strconv.FormatInt(unsupported.ID, 10), "abc", "999999", "1;drop"} {
		actingAdmin(client, &boss).Get("/admin/overview?country=" + url.QueryEscape(value)).AssertInvalid("country")
	}
}

func TestOverviewShowsZerosForACountryWithoutAppointments(t *testing.T) {
	client := tests.New(t)
	empty := client.Create(factories.Country, func(c *models.Country) { c.Supported = true })

	boss := admin(client)
	actingAdmin(client, &boss).Get("/admin/overview?country="+strconv.FormatInt(empty.ID, 10)).AssertOK().
		AssertProp("stats.booked", 0).
		AssertProp("totals.active_vendors", 0).
		AssertProp("totals.users", 0)
}
