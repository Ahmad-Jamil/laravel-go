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

func TestTheCountriesPage(t *testing.T) {
	client := tests.New(t)
	cyprus := client.Create(factories.Country, func(c *models.Country) {
		c.CountryName = "Cyprus"
		c.Supported = true
		c.Timezone = new("Asia/Nicosia")
	})
	egypt := client.Create(factories.Country, func(c *models.Country) { c.CountryName = "Egypt" })
	path := fmt.Sprintf("/admin/countries/%d", egypt.ID)
	body := func(t *testing.T, who models.Admin) url.Values {
		values := confirmation(t, client, who)
		values.Set("supported", "1")
		values.Set("timezone", "Africa/Cairo")

		return values
	}

	viewer := roleAdmin(client, models.RolesView)
	without := actingAdmin(client, &viewer)
	without.Get("/admin/countries").AssertForbidden()
	without.Put(path, body(t, viewer)).AssertForbidden()
	client.AssertDatabaseHas("countries", db.Values{"id": egypt.ID, "supported": false})

	manager := roleAdmin(client, models.CountriesManage)
	browser := actingAdmin(client, &manager)

	browser.Get("/admin/countries?supported=yes").
		AssertProp("filters.supported", "yes").
		AssertProp("countries.data.0.name", "Cyprus").
		AssertProp("countries.data.0.supported", true)
	browser.Get("/admin/countries?supported=no").AssertProp("countries.data.0.name", "Egypt")
	browser.Get("/admin/countries?search=cyp").
		AssertProp("countries.data.0.id", cyprus.ID).
		AssertProp("countries.total", 1)

	browser.Put(path, body(t, manager)).AssertSessionHas("status", "Country saved.")
	client.AssertDatabaseHas("countries", db.Values{"id": egypt.ID, "supported": true, "timezone": "Africa/Cairo"})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "country.supported", "actor_id": manager.ID, "reason": fraudReason})
}

func TestACraftedTimeZoneAndAnUsedCountryAreRefused(t *testing.T) {
	client := tests.New(t)
	manager := roleAdmin(client, models.CountriesManage)
	browser := actingAdmin(client, &manager)
	free := client.Create(factories.Country)

	values := confirmation(t, client, manager)
	values.Set("supported", "1")
	values.Set("timezone", "Asia/Nicosiaa")
	browser.Put(fmt.Sprintf("/admin/countries/%d", free.ID), values).AssertInvalid("timezone")
	client.AssertDatabaseHas("countries", db.Values{"id": free.ID, "supported": false})

	// The admin's own country cannot be un-supported.
	own := confirmation(t, client, manager)
	own.Set("supported", "0")
	browser.Put(fmt.Sprintf("/admin/countries/%d", manager.CountryID), own).AssertInvalid("supported")
	client.AssertDatabaseHas("countries", db.Values{"id": manager.CountryID, "supported": true})
}

func TestTheCountriesPageStillListsEveryCountry(t *testing.T) {
	client := tests.New(t)
	manager := roleAdmin(client, models.CountriesManage)
	client.Create(factories.Country)
	client.Create(factories.Country)
	total, err := db.Table("countries").Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	actingAdmin(client, &manager).Get("/admin/countries").AssertOK().AssertProp("countries.total", total)
}
