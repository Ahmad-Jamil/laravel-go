package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// testRoot is the origin webtest sends requests from.
const testRoot = "http://example.com"

func TestTheCountriesPageHasTwoLists(t *testing.T) {
	client := tests.New(t)
	cyprus := client.Create(factories.Country, func(c *models.Country) {
		c.CountryName = "Cyprus"
		factories.Supported(nil, c)
	})
	egypt := client.Create(factories.Country, func(c *models.Country) { c.CountryName = "Egypt" })
	client.Create(factories.Country, func(c *models.Country) { c.CountryName = "Greece" })

	manager := roleAdmin(client, models.CountriesManage)
	browser := actingAdmin(client, &manager)

	// The manager's own country is supported too, so filter the lists by name.
	browser.Get("/admin/countries?supported_search=cyp&available_search=egy").
		AssertOK().
		AssertProp("filters.supported_search", "cyp").
		AssertProp("filters.available_search", "egy").
		AssertProp("supported.total", 1).
		AssertProp("supported.data.0.id", cyprus.ID).
		AssertProp("supported.data.0.timezone", "Asia/Nicosia").
		AssertProp("available.total", 1).
		AssertProp("available.data.0.id", egypt.ID)

	browser.Get("/admin/countries?available_search=zzz").AssertProp("available.total", 0)
}

func TestTheCountriesListsPageOnTheirOwn(t *testing.T) {
	client := tests.New(t)
	for range 30 {
		client.Create(factories.Country)
	}
	manager := roleAdmin(client, models.CountriesManage)
	browser := actingAdmin(client, &manager)

	browser.Get("/admin/countries").
		AssertProp("available.per_page", 25).
		AssertProp("available.last_page", 2).
		AssertProp("supported.last_page", 1)
	browser.Get("/admin/countries?available_page=2").
		AssertProp("available.current_page", 2).
		AssertProp("supported.current_page", 1)
}

func TestSupportingACountryMovesItAndAuditsTheReason(t *testing.T) {
	client := tests.New(t)
	egypt := client.Create(factories.Country, func(c *models.Country) {
		c.CountryName = "Egypt"
		c.Timezone = new("Africa/Cairo")
	})
	path := fmt.Sprintf("/admin/countries/%d", egypt.ID)
	supports := func() url.Values {
		values := withReason()
		values.Set("supported", "1")

		return values
	}

	viewer := roleAdmin(client, models.RolesView)
	without := actingAdmin(client, &viewer)
	without.Get("/admin/countries").AssertForbidden()
	without.Put(path, supports()).AssertForbidden()
	client.AssertDatabaseHas("countries", db.Values{"id": egypt.ID, "supported": false})

	manager := roleAdmin(client, models.CountriesManage)
	browser := actingAdmin(client, &manager)

	noReason := url.Values{"supported": {"1"}}
	browser.Put(path, noReason).AssertInvalid("reason")
	short := url.Values{"supported": {"1"}, "reason": {"short"}}
	browser.Put(path, short).AssertInvalid("reason")
	client.AssertDatabaseHas("countries", db.Values{"id": egypt.ID, "supported": false})

	browser.Put(path, supports()).AssertSessionHas("status", "Country saved.")
	client.AssertDatabaseHas("countries", db.Values{"id": egypt.ID, "supported": true, "timezone": "Africa/Cairo"})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "country.supported", "subject_id": egypt.ID, "actor_id": manager.ID, "reason": fraudReason})

	browser.Get("/admin/countries?supported_search=egy").AssertProp("supported.data.0.id", egypt.ID)
	browser.Get("/admin/countries?available_search=egy").AssertProp("available.total", 0)
}

func TestAPostedTimeZoneIsIgnored(t *testing.T) {
	client := tests.New(t)
	afghanistan := client.Create(factories.Country, func(c *models.Country) {
		c.CountryName = "Afghanistan"
		c.Timezone = new("Asia/Kabul")
	})
	manager := roleAdmin(client, models.CountriesManage)
	browser := actingAdmin(client, &manager)

	values := withReason()
	values.Set("supported", "1")
	values.Set("timezone", "America/Los_Angeles")
	browser.Put(fmt.Sprintf("/admin/countries/%d", afghanistan.ID), values).AssertSessionHas("status", "Country saved.")

	client.AssertDatabaseHas("countries", db.Values{"id": afghanistan.ID, "supported": true, "timezone": "Asia/Kabul"})
}

func TestASupportedCountryCannotBeUnsupported(t *testing.T) {
	client := tests.New(t)
	manager := roleAdmin(client, models.CountriesManage)
	browser := actingAdmin(client, &manager)
	free := client.Create(factories.Country, func(c *models.Country) { factories.Supported(nil, c) })

	for _, country := range []models.Country{{ID: free.ID}, {ID: manager.CountryID}} {
		path := fmt.Sprintf("/admin/countries/%d", country.ID)

		for _, flag := range []string{"0", "", "false"} {
			values := withReason()
			values.Set("supported", flag)
			browser.Put(path, values).AssertInvalid("supported")
		}
		browser.Put(path, withReason()).AssertInvalid("supported")

		// Supporting it again is refused too, and nothing is audited.
		again := withReason()
		again.Set("supported", "1")
		browser.Put(path, again).AssertInvalid("supported")

		client.AssertDatabaseHas("countries", db.Values{"id": country.ID, "supported": true})
		client.AssertDatabaseMissing("audit_logs", db.Values{"subject_id": country.ID, "subject_type": "country", "action": "country.unsupported"})
	}
}

func TestUnsupportingAnUnsupportedCountryChangesNothing(t *testing.T) {
	client := tests.New(t)
	manager := roleAdmin(client, models.CountriesManage)
	browser := actingAdmin(client, &manager)
	egypt := client.Create(factories.Country, func(c *models.Country) { c.Timezone = new("Africa/Cairo") })

	values := withReason()
	values.Set("supported", "0")
	browser.Put(fmt.Sprintf("/admin/countries/%d", egypt.ID), values)

	client.AssertDatabaseHas("countries", db.Values{"id": egypt.ID, "supported": false})
	client.AssertDatabaseMissing("audit_logs", db.Values{"subject_id": egypt.ID, "subject_type": "country"})
}

func TestACountryBecomesAvailableForRegistrationOnceSupported(t *testing.T) {
	client := tests.New(t)
	greece := client.Create(factories.Country, func(c *models.Country) {
		c.CountryName = "Greece"
		c.Timezone = new("Europe/Athens")
	})
	client.Get("/register").AssertOK().AssertPropCount("countries", 0)
	client.Post("/register", registrationForm("a@example.com", validPassword, greece.ID)).AssertInvalid("country_id")
	client.AssertDatabaseMissing("users", db.Values{"email": "a@example.com"})

	manager := roleAdmin(client, models.CountriesManage)
	values := withReason()
	values.Set("supported", "1")
	actingAdmin(client, &manager).Put(fmt.Sprintf("/admin/countries/%d", greece.ID), values).AssertSessionHas("status", "Country saved.")

	client.Get("/register").AssertOK().
		AssertPropCount("countries", 2).
		AssertProp("countries.0.country_name", "Greece")
	client.Post("/register", registrationForm("a@example.com", validPassword, greece.ID))
	client.AssertDatabaseHas("users", db.Values{"email": "a@example.com", "country_id": greece.ID})
}

func TestTheCountrySearchTakesPercentAndUnderscoreLiterally(t *testing.T) {
	client := tests.New(t)
	percent := client.Create(factories.Country, func(c *models.Country) { c.CountryName = "Fifty% Land" })
	under := client.Create(factories.Country, func(c *models.Country) { c.CountryName = "Under_score Land" })
	client.Create(factories.Country, func(c *models.Country) { c.CountryName = "Underxscore Land" })
	client.Create(factories.Country, func(c *models.Country) { c.CountryName = "Plain Land" })

	manager := roleAdmin(client, models.CountriesManage)
	browser := actingAdmin(client, &manager)

	browser.Get("/admin/countries?available_search="+url.QueryEscape("%")).
		AssertProp("available.total", 1).AssertProp("available.data.0.id", percent.ID)
	browser.Get("/admin/countries?available_search="+url.QueryEscape("r_s")).
		AssertProp("available.total", 1).AssertProp("available.data.0.id", under.ID)
}

func TestSupportingWithoutAReferrerStaysInTheAdminArea(t *testing.T) {
	client := tests.New(t)
	egypt := client.Create(factories.Country, func(c *models.Country) {
		c.CountryName = "Egypt"
		c.Timezone = new("Africa/Cairo")
	})
	manager := roleAdmin(client, models.CountriesManage)
	browser := actingAdmin(client, &manager).WithoutRedirects()
	values := withReason()
	values.Set("supported", "1")

	browser.Put(fmt.Sprintf("/admin/countries/%d", egypt.ID), values).AssertRedirect("/admin/countries")
	client.AssertDatabaseHas("countries", db.Values{"id": egypt.ID, "supported": true})
	browser.Get("/admin/countries").AssertOK()

	// Saving "not supported" for a country that is not supported changes nothing and also stays put.
	turkey := client.Create(factories.Country, func(c *models.Country) { c.CountryName = "Turkey" })
	browser.Put(fmt.Sprintf("/admin/countries/%d", turkey.ID), url.Values{"reason": {fraudReason}}).
		AssertRedirect("/admin/countries")
	browser.Get("/admin/countries").AssertOK()
}

func TestSupportingReturnsToTheRefererWithItsQuery(t *testing.T) {
	client := tests.New(t)
	turkey := client.Create(factories.Country, func(c *models.Country) {
		c.CountryName = "Turkey"
		c.Timezone = new("Europe/Istanbul")
	})
	manager := roleAdmin(client, models.CountriesManage)
	browser := actingAdmin(client, &manager).WithoutRedirects()
	values := withReason()
	values.Set("supported", "1")

	browser.WithHeader("Referer", testRoot+"/admin/countries?available_search=tu").
		Put(fmt.Sprintf("/admin/countries/%d", turkey.ID), values).
		AssertRedirect("/admin/countries?available_search=tu")
}

func TestAHostileOrAuthRefererIsIgnored(t *testing.T) {
	client := tests.New(t)
	manager := roleAdmin(client, models.CountriesManage)
	browser := actingAdmin(client, &manager).WithoutRedirects()
	country := client.Create(factories.Country, func(c *models.Country) { c.Timezone = new("Europe/Istanbul") })
	path := fmt.Sprintf("/admin/countries/%d", country.ID)

	referers := []string{
		"/admin/login",
		"/admin/login?next=1",
		"/admin/forgot-password",
		"/admin/reset-password/abc",
		"/admin/invitations/abc",
		testRoot + "/admin/login",
		"https://evil.example/admin/countries",
		"http://evil.example/admin/countries",
		"//evil.example/admin/countries",
		"/\\evil.example",
		"/admin/\\evil.example",
		"/admin/countries\r\nX: y",
		"/admin/countries\t",
		"/admin/countries\x00",
		"/adminevil",
		"/vendors",
		"javascript:alert(1)",
	}
	for _, referer := range referers {
		// Each attempt is a no-op save of "not supported", which only redirects.
		browser.WithHeader("Referer", referer).Put(path, url.Values{"reason": {fraudReason}}).
			AssertRedirect("/admin/countries")
	}
}
