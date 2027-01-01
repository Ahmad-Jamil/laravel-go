package feature_test

import (
	"errors"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestSupportingKeepsTheStoredCapitalZone(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	by := models.AdminActor{AdminID: boss.ID}
	country := client.Create(factories.Country, func(c *models.Country) { c.Timezone = new("Asia/Kabul") })

	if err := actions.UpdateCountrySupport(client.Context(), &country, by, fraudReason); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("countries", db.Values{"id": country.ID, "supported": true, "timezone": "Asia/Kabul"})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "country.supported", "subject_type": "country", "subject_id": country.ID, "actor_id": boss.ID, "reason": fraudReason})

	err := actions.UpdateCountrySupport(client.Context(), &country, by, fraudReason)
	if _, ok := errors.AsType[*web.InputError](err); !ok {
		t.Fatalf("supporting twice: want a validation error, got %v", err)
	}
}

func TestABrokenStoredZoneIsAServerError(t *testing.T) {
	client := tests.New(t)
	by := models.AdminActor{AdminID: admin(client).ID}

	for _, zone := range []*string{nil, new(""), new("Local"), new("Asia/Nicosiaa")} {
		country := client.Create(factories.Country, func(c *models.Country) { c.Timezone = zone })

		err := actions.UpdateCountrySupport(client.Context(), &country, by, fraudReason)
		if err == nil {
			t.Fatalf("zone %v: want an error", zone)
		}
		if _, ok := errors.AsType[*web.InputError](err); ok {
			t.Fatalf("zone %v: a data problem must not be a user error: %v", zone, err)
		}
		client.AssertDatabaseHas("countries", db.Values{"id": country.ID, "supported": false})
		client.AssertDatabaseMissing("audit_logs", db.Values{"subject_id": country.ID, "subject_type": "country"})
	}
}
