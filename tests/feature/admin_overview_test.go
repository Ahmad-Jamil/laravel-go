package feature_test

import (
	"context"
	"net/url"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	laravel "go.laravel.com"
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
		AssertProp("stats", nil).
		AssertProp("timezone", nil).
		AssertProp("total.booked", 1).
		AssertProp("total.completed", 1).
		AssertProp("total.no_show", 1).
		AssertProp("total.cancelled", 1).
		AssertProp("total.active_vendors", 2).
		AssertProp("total.users", 4)
}

// atZone makes a supported country of the given zone and moves the vendor into it.
func atZone(t *testing.T, client *laraveltest.Client, vendor models.Vendor, name, zone string) models.Country {
	t.Helper()

	country := client.Create(factories.Country, func(c *models.Country) {
		c.CountryName, c.Supported, c.Timezone = name, true, &zone
	})
	if _, err := db.Table("vendors").WhereEq("id", vendor.ID).Update(client.Context(), db.Values{"country_id": country.ID}); err != nil {
		t.Fatal(err)
	}

	return country
}

func twoZones(t *testing.T, client *laraveltest.Client) (models.Country, models.Country, models.User) {
	t.Helper()

	cyprus := atZone(t, client, availableVendor(t, client), "Alpha", "Asia/Nicosia")
	california := atZone(t, client, vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusActive), "Beta", "America/Los_Angeles")

	return cyprus, california, client.Create(factories.User)
}

func vendorOfCountry(t *testing.T, client *laraveltest.Client, country models.Country) models.Vendor {
	t.Helper()

	vendor, err := models.ActiveVendors().WhereEq("country_id", country.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return vendor
}

func day(t *testing.T, value string) time.Time {
	t.Helper()

	parsed, err := time.Parse(time.DateOnly, value)
	if err != nil {
		t.Fatal(err)
	}

	return parsed
}

func TestEachCountryCutsItsDaysInItsOwnTimeZone(t *testing.T) {
	client := tests.New(t)
	cyprus, california, customer := twoZones(t, client)
	a, b := vendorOfCountry(t, client, cyprus), vendorOfCountry(t, client, california)

	bookedFor(t, client, a, customer, "2027-03-09T22:00:00Z") // 10 March 00:00 in Nicosia, the first instant of the day
	bookedFor(t, client, a, customer, "2027-03-09T21:59:00Z") // 9 March 23:59
	bookedFor(t, client, a, customer, "2027-03-10T22:30:00Z") // 11 March 00:30
	bookedFor(t, client, b, customer, "2027-03-10T22:30:00Z") // 10 March 14:30 in Los Angeles
	bookedFor(t, client, b, customer, "2027-03-11T07:59:00Z") // 10 March 23:59
	bookedFor(t, client, b, customer, "2027-03-11T08:00:00Z") // 11 March 00:00

	rows, err := models.PlatformStatsByCountry(client.Context(), day(t, "2027-03-10"), day(t, "2027-03-10"), []models.Country{cyprus, california})
	if err != nil {
		t.Fatal(err)
	}
	if rows[0].Booked != 1 || rows[1].Booked != 2 {
		t.Fatalf("10 March: Nicosia %d (want 1), Los Angeles %d (want 2)", rows[0].Booked, rows[1].Booked)
	}

	rows, err = models.PlatformStatsByCountry(client.Context(), day(t, "2027-03-11"), day(t, "2027-03-11"), []models.Country{cyprus, california})
	if err != nil {
		t.Fatal(err)
	}
	if rows[0].Booked != 1 || rows[1].Booked != 1 {
		t.Fatalf("11 March: Nicosia %d (want 1), Los Angeles %d (want 1)", rows[0].Booked, rows[1].Booked)
	}
}

func TestADayThatChangesLengthStillEndsAtLocalMidnight(t *testing.T) {
	client := tests.New(t)
	cyprus, california, customer := twoZones(t, client)
	a, b := vendorOfCountry(t, client, cyprus), vendorOfCountry(t, client, california)

	// Los Angeles loses an hour on 14 March 2027 (02:00 to 03:00): the day lasts from 08:00Z to 07:00Z.
	bookedFor(t, client, b, customer, "2027-03-14T07:59:00Z") // 13 March 23:59 PST
	bookedFor(t, client, b, customer, "2027-03-14T08:00:00Z") // 14 March 00:00 PST
	bookedFor(t, client, b, customer, "2027-03-15T06:59:00Z") // 14 March 23:59 PDT
	bookedFor(t, client, b, customer, "2027-03-15T07:00:00Z") // 15 March 00:00 PDT
	// Nicosia loses an hour on 28 March 2027 (03:00 to 04:00): the day lasts from 22:00Z to 21:00Z.
	bookedFor(t, client, a, customer, "2027-03-27T21:59:00Z") // 27 March 23:59
	bookedFor(t, client, a, customer, "2027-03-27T22:00:00Z") // 28 March 00:00
	bookedFor(t, client, a, customer, "2027-03-28T20:59:00Z") // 28 March 23:59 EEST
	bookedFor(t, client, a, customer, "2027-03-28T21:00:00Z") // 29 March 00:00

	rows, err := models.PlatformStatsByCountry(client.Context(), day(t, "2027-03-14"), day(t, "2027-03-14"), []models.Country{california})
	if err != nil || rows[0].Booked != 2 {
		t.Fatalf("Los Angeles on 14 March: %+v, %v (want 2)", rows, err)
	}
	rows, err = models.PlatformStatsByCountry(client.Context(), day(t, "2027-03-28"), day(t, "2027-03-28"), []models.Country{cyprus})
	if err != nil || rows[0].Booked != 2 {
		t.Fatalf("Nicosia on 28 March: %+v, %v (want 2)", rows, err)
	}
}

func TestTheTotalIsTheSumOfTheRowsAndLeavesOutUnsupportedCountries(t *testing.T) {
	client := tests.New(t)
	cyprus, california, customer := twoZones(t, client)
	a, b := vendorOfCountry(t, client, cyprus), vendorOfCountry(t, client, california)
	outside := vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusActive) // its country is not supported
	stranger := client.Create(factories.User)
	countryOf(t, client, stranger, outside.CountryID)

	bookedFor(t, client, a, customer, "2027-03-08T10:00:00Z")
	closed(t, client, bookedFor(t, client, a, customer, "2027-03-09T10:00:00Z"), models.AppointmentCompleted)
	bookedFor(t, client, b, customer, "2027-03-10T10:00:00Z")
	closed(t, client, bookedFor(t, client, b, customer, "2027-03-11T10:00:00Z"), models.AppointmentNoShow)
	bookedFor(t, client, outside, customer, "2027-03-10T10:00:00Z")
	closed(t, client, bookedFor(t, client, outside, customer, "2027-03-11T10:00:00Z"), models.AppointmentCompleted)

	boss := admin(client)
	actingAdmin(client, &boss).Get("/admin/overview?from=2027-03-01&to=2027-03-31").AssertOK().
		AssertProp("rows.0.country.country_name", "Alpha").
		AssertProp("rows.0.booked", 1).
		AssertProp("rows.0.completed", 1).
		AssertProp("rows.1.country.country_name", "Beta").
		AssertProp("rows.1.booked", 1).
		AssertProp("rows.1.no_show", 1).
		AssertProp("total.booked", 2).
		AssertProp("total.completed", 1).
		AssertProp("total.no_show", 1).
		AssertProp("total.active_vendors", 2).
		AssertProp("total.users", 0)

	// Only the two supported countries are rows, the countries the admin's own factory made are supported too.
	rows, err := models.PlatformStatsByCountry(client.Context(), day(t, "2027-03-01"), day(t, "2027-03-31"), []models.Country{cyprus, california})
	if err != nil {
		t.Fatal(err)
	}
	var total models.CountryStats
	for _, row := range rows {
		total.Add(row)
	}
	if total.Booked != 2 || total.Completed != 1 || total.NoShow != 1 {
		t.Fatalf("total %+v", total)
	}
}

func TestPlatformStatsByCountryRunsOneQueryPerZonePlusTwo(t *testing.T) {
	var queries atomic.Int64
	client := tests.New(t, laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.QueryListener = func(context.Context, db.ExecutedQuery) { queries.Add(1) }
	}))
	cyprus, california, _ := twoZones(t, client)
	athens := client.Create(factories.Country, func(c *models.Country) { c.Supported, c.Timezone = true, new("Asia/Nicosia") })
	countries := []models.Country{cyprus, california, athens}

	queries.Store(0)
	if _, err := models.PlatformStatsByCountry(client.Context(), day(t, "2027-03-01"), day(t, "2027-03-31"), countries); err != nil {
		t.Fatal(err)
	}

	// Users, vendors, and one appointment query for each of the two distinct zones, however many countries.
	if got := queries.Load(); got != 4 {
		t.Fatalf("%d queries for 3 countries in 2 zones, want 4", got)
	}
}

func TestTheOverviewOfOneCountryUsesItsZone(t *testing.T) {
	client := tests.New(t)
	cyprus, california, customer := twoZones(t, client)
	a, b := vendorOfCountry(t, client, cyprus), vendorOfCountry(t, client, california)
	bookedFor(t, client, a, customer, "2027-03-10T22:30:00Z") // 11 March in Nicosia, 10 March in Los Angeles
	bookedFor(t, client, b, customer, "2027-03-11T07:30:00Z") // 10 March 23:30 in Los Angeles

	boss := admin(client)
	id := strconv.FormatInt(california.ID, 10)
	actingAdmin(client, &boss).Get("/admin/overview?country="+id+"&from=2027-03-10&to=2027-03-10").AssertOK().
		AssertProp("stats.booked", 1).
		AssertProp("timezone", "America/Los_Angeles").
		AssertProp("rows.0.booked", 0). // the table keeps Nicosia's own 10 March: 22:30Z is already the 11th there
		AssertProp("rows.1.booked", 1)
	actingAdmin(client, &boss).Get("/admin/overview?country="+strconv.FormatInt(cyprus.ID, 10)+"&from=2027-03-11&to=2027-03-11").AssertOK().
		AssertProp("stats.booked", 1).
		AssertProp("timezone", "Asia/Nicosia")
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
		AssertProp("total.booked", 1).
		AssertProp("total.active_vendors", 1).
		AssertProp("total.users", 1).
		AssertProp("stats", nil).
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
		AssertProp("total.booked", 3).
		AssertProp("country", two.CountryID)
}

func TestOverviewFallsBackToAllCountriesForACountryThatIsNotSupported(t *testing.T) {
	client := tests.New(t)
	unsupported := client.Create(factories.Country)
	supported := client.Create(factories.Country, func(c *models.Country) { c.Supported = true })
	boss := admin(client)

	for _, value := range []string{strconv.FormatInt(unsupported.ID, 10), "999999"} {
		actingAdmin(client, &boss).Get("/admin/overview?country="+value).AssertOK().
			AssertProp("country", nil).
			AssertProp("stats", nil).
			AssertProp("country_unsupported", true)
	}

	actingAdmin(client, &boss).Get("/admin/overview?country="+strconv.FormatInt(supported.ID, 10)).AssertOK().
		AssertProp("country_unsupported", false)
}

func TestOverviewStillRefusesACountryThatIsNotANumber(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)

	for _, value := range []string{"abc", "1;drop", "1.5"} {
		actingAdmin(client, &boss).Get("/admin/overview?country=" + url.QueryEscape(value)).AssertInvalid("country")
	}
}

func TestOverviewShowsZerosForACountryWithoutAppointments(t *testing.T) {
	client := tests.New(t)
	empty := client.Create(factories.Country, func(c *models.Country) { c.Supported = true })

	boss := admin(client)
	actingAdmin(client, &boss).Get("/admin/overview?country="+strconv.FormatInt(empty.ID, 10)).AssertOK().
		AssertProp("stats.booked", 0).
		AssertProp("total.active_vendors", 0).
		AssertProp("total.users", 0)
}
