package feature_test

import (
	"errors"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestSupportingACountryNeedsARealTimeZone(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	by := models.AdminActor{AdminID: boss.ID}
	country := client.Create(factories.Country)

	err := actions.UpdateCountrySupport(client.Context(), &country, actions.CountrySupport{Supported: true, Timezone: "Asia/Nicosia"}, by, fraudReason)
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("countries", db.Values{"id": country.ID, "supported": true, "timezone": "Asia/Nicosia"})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "country.supported", "subject_type": "country", "subject_id": country.ID, "actor_id": boss.ID})

	other := client.Create(factories.Country)
	for _, timezone := range []string{"Asia/Nicosiaa", ""} {
		err := actions.UpdateCountrySupport(client.Context(), &other, actions.CountrySupport{Supported: true, Timezone: timezone}, by, fraudReason)
		if _, ok := errors.AsType[*web.InputError](err); !ok {
			t.Fatalf("timezone %q: want a validation error, got %v", timezone, err)
		}
	}
	client.AssertDatabaseHas("countries", db.Values{"id": other.ID, "supported": false})
	client.AssertDatabaseMissing("audit_logs", db.Values{"subject_id": other.ID, "subject_type": "country"})
}

func TestACountryWithAdminsStaysSupported(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	by := models.AdminActor{AdminID: boss.ID}
	used := client.Create(factories.Country, func(c *models.Country) {
		c.Supported = true
		c.Timezone = new("Asia/Nicosia")
	})
	client.Create(factories.Admin, func(a *models.Admin) { a.CountryID = used.ID })
	if _, err := db.Table("admins").WhereEq("country_id", used.ID).Update(client.Context(), db.Values{"deactivated_at": client.Now()}); err != nil {
		t.Fatal(err)
	}

	err := actions.UpdateCountrySupport(client.Context(), &used, actions.CountrySupport{Supported: false}, by, fraudReason)
	if inUse, ok := errors.AsType[actions.ErrCountryInUse](err); !ok || inUse.Admins != 1 {
		t.Fatalf("want ErrCountryInUse{1}, got %v", err)
	}
	client.AssertDatabaseHas("countries", db.Values{"id": used.ID, "supported": true})

	// The logged-in admin's own country is refused too.
	own, err := model.Find[models.Country](client.Context(), boss.CountryID)
	if err != nil {
		t.Fatal(err)
	}
	err = actions.UpdateCountrySupport(client.Context(), &own, actions.CountrySupport{Supported: false}, by, fraudReason)
	if inUse, ok := errors.AsType[actions.ErrCountryInUse](err); !ok || inUse.Admins != 1 {
		t.Fatalf("want ErrCountryInUse{1}, got %v", err)
	}

	free := client.Create(factories.Country, func(c *models.Country) {
		c.Supported = true
		c.Timezone = new("Asia/Nicosia")
	})
	if err := actions.UpdateCountrySupport(client.Context(), &free, actions.CountrySupport{Supported: false}, by, fraudReason); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("countries", db.Values{"id": free.ID, "supported": false})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "country.unsupported", "subject_id": free.ID})
}

func TestChangingTheTimeZoneMovesItsAdminsDates(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	country, err := model.Find[models.Country](client.Context(), boss.CountryID)
	if err != nil {
		t.Fatal(err)
	}
	browser := actingAdmin(client, &boss)
	browser.Get("/admin/vendors").AssertProp("admin.timezone", "Asia/Nicosia")

	err = actions.UpdateCountrySupport(client.Context(), &country, actions.CountrySupport{Supported: true, Timezone: "Europe/Athens"}, models.AdminActor{AdminID: boss.ID}, fraudReason)
	if err != nil {
		t.Fatal(err)
	}

	browser.Get("/admin/vendors").AssertProp("admin.timezone", "Europe/Athens")
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "country.timezone_changed", "subject_id": country.ID, "reason": fraudReason})
}
