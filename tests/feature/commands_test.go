package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/commands"
	"app/database/factories"
	"app/models"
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

func TestTheE2ESeedCommandRefusesADatabaseThatIsNotForBrowserTests(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "local"}))
	client.Seed("countries", "languages", "categories")

	client.Command("e2e:seed").AssertFailed()

	client.AssertDatabaseMissing("users", db.Values{"email": "customer@example.test"})
}

func TestThePruneCommandDeletesOnlyOldReadNotifications(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	old := time.Now().AddDate(0, 0, -91)

	oldRead := client.Create(factories.Notification.State(factories.Read), func(n *models.Notification) {
		n.UserID, n.CreatedAt = user.ID, old
	})
	oldUnread := client.Create(factories.Notification, func(n *models.Notification) {
		n.UserID, n.CreatedAt = user.ID, old
	})
	recentRead := client.Create(factories.Notification.State(factories.Read), func(n *models.Notification) {
		n.UserID, n.CreatedAt = user.ID, time.Now().AddDate(0, 0, -89)
	})

	client.Command("notifications:prune").AssertSuccessful().AssertErrorOutputContains("Deleted 1 read")

	client.AssertDatabaseMissing("notifications", db.Values{"id": oldRead.ID})
	client.AssertDatabaseHas("notifications", db.Values{"id": oldUnread.ID})
	client.AssertDatabaseHas("notifications", db.Values{"id": recentRead.ID})
}
