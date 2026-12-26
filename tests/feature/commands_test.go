package feature_test

import (
	"testing"

	"go.laravel.com/db"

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
