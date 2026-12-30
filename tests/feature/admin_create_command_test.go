package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestCreatingTheMainSuperAdmin(t *testing.T) {
	client := tests.New(t)
	cy := client.Create(factories.Country, func(c *models.Country) { c.CountryCode = "CY" })

	client.Command("admin:create Boss@Example.com --super --country=CY --timezone=Asia/Nicosia").
		AssertSuccessful().
		AssertOutputContains("/admin/invitations/")

	client.AssertDatabaseHas("countries", db.Values{"id": cy.ID, "supported": true, "timezone": "Asia/Nicosia"})
	client.AssertDatabaseHas("admins", db.Values{"email": "boss@example.com", "name": "boss", "country_id": cy.ID, "password": nil})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "admin.created_by_cli", "actor_type": "cli"})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "country.supported", "country_id": cy.ID})

	admin, err := model.Query[models.Admin]().WhereEq("email", "boss@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	role, err := models.SuperAdminRole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("admin_roles", db.Values{"admin_id": admin.ID, "role_id": role.ID, "assigned_by": nil})
}

func TestTheCommandRefusesWhatItCannotDo(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Country, func(c *models.Country) { c.CountryCode = "CY"; c.Supported = false; c.Timezone = nil })
	client.Create(factories.Country, func(c *models.Country) { c.CountryCode = "GR"; c.Supported = true; c.Timezone = new("Europe/Athens") })

	for _, line := range []string{
		"admin:create a@example.com --country=GR",
		"admin:create a@example.com --super --country=ZZ",
		"admin:create a@example.com --super --country=GR --timezone=Mars/Base",
		"admin:create a@example.com --super --country=CY",
		"admin:create a@example.com --super",
	} {
		client.Command(line).AssertFailed()
	}
	client.AssertDatabaseCount("admins", 0)

	client.Command("admin:create dup@example.com --super --country=GR").AssertSuccessful()
	client.Command("admin:create DUP@example.com --super --country=GR").AssertFailed()
	client.AssertDatabaseCount("admins", 1)
}
