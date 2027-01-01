package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/models"
	"app/tests"
)

func blockPath(id int64) string { return fmt.Sprintf("/admin/users/%d/block", id) }

func TestUnblockFromTheUserPage(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	user := blockedUser(t, client)

	actingAdmin(client, &boss).DeleteJSON(blockPath(user.ID), reasonBody).
		AssertRedirect(userPage(user.ID)).
		AssertSessionHas("status", "User unblocked.")

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "blocked_at": nil})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "user.unblocked", "actor_id": boss.ID, "subject_type": "user", "subject_id": user.ID})
	client.NewBrowser().Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticatedAs(&user)
}

func TestUnblockingAUserWhoIsNotBlockedChangesNothing(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	user := directoryUser(t, client, boss.CountryID)

	actingAdmin(client, &boss).DeleteJSON(blockPath(user.ID), reasonBody).
		AssertRedirect(userPage(user.ID)).
		AssertSessionHas("status", "This user is not blocked.")
	client.AssertDatabaseMissing("audit_logs", db.Values{"action": "user.unblocked"})
}

func TestUnblockNeedsItsPermission(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.UsersView)
	user := blockedUser(t, client)

	if status := actingAdmin(client, &staff).WithoutRedirects().DeleteJSON(blockPath(user.ID), reasonBody).Status; status != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", status)
	}
	if got := storedUser(t, client, user.ID); got.BlockedAt == nil {
		t.Fatal("the user was unblocked without users.unblock")
	}
}

func TestOldBlockedUsersPageRedirectsToTheFilter(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.UsersView)

	actingAdmin(client, &staff).Get("/admin/blocked-users").
		AssertRedirect(fmt.Sprintf("/admin/users?country=%d&status=blocked", staff.CountryID))
}
