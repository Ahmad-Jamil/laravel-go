package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/commands"
	"app/database/factories"
	"app/tests"
)

func TestTheAdminCommandGrantsAdminAccess(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Command("user:admin " + user.Email).
		AssertSuccessful().
		AssertErrorOutputContains("is now an admin")

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "is_admin": true})
}

func TestTheAdminCommandCanRevokeAdminAccess(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Command("user:admin " + user.Email)

	client.Command("user:admin " + user.Email + " --revoke").AssertSuccessful()

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "is_admin": false})
}

func TestTheAdminCommandFailsForUnknownUsers(t *testing.T) {
	client := tests.New(t)

	client.Command("user:admin nobody@example.com").AssertFailed()
}

func TestTheE2ESeedCommandCreatesABookableVendor(t *testing.T) {
	client := tests.New(t)
	client.Seed("countries", "languages", "categories")

	client.Command("e2e:seed").AssertSuccessful()

	client.AssertDatabaseHas("users", db.Values{"email": "customer@example.test"})
	client.AssertDatabaseHas("vendors", db.Values{"name": "Athens Plumbing Co", "status": "active", "booking_enabled": true})
	client.AssertDatabaseCount("vendor_working_hours", 7)

	client.Post("/login", url.Values{"email": {"customer@example.test"}, "password": {commands.E2EPassword}}).
		AssertRedirect("/")
}
