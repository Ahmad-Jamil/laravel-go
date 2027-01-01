package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

const fraudReason = "Fraud reported by three customers"

// withReason is what a state-changing action of the admin posts: a reason and nothing else.
func withReason() url.Values {
	return url.Values{"reason": {fraudReason}}
}

func TestAnAdminActionNeedsAReasonAndNothingElse(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	vendor := vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusActive)
	path := fmt.Sprintf("/admin/vendors/%d/disabled", vendor.ID)
	browser := actingAdmin(client, &boss)

	browser.Post(path, url.Values{}).AssertInvalid("reason")
	browser.Post(path, url.Values{"reason": {"too short"}}).AssertInvalid("reason")
	browser.Post(path, url.Values{"reason": {"          x          "}}).AssertInvalid("reason")
	browser.Post(path, url.Values{"reason": {strings.Repeat("a", 1001)}}).AssertInvalid("reason")
	client.AssertDatabaseHas("vendors", db.Values{"id": vendor.ID, "status": "active"})
	client.AssertDatabaseMissing("audit_logs", db.Values{"action": "vendor.disabled"})

	browser.Post(path, withReason()).AssertRedirect(fmt.Sprintf("/admin/vendors/%d", vendor.ID))
	client.AssertDatabaseHas("vendors", db.Values{"id": vendor.ID, "status": "disabled"})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "vendor.disabled", "actor_id": boss.ID, "reason": fraudReason})
}

func TestTheConfirmationCodeEndpointIsGone(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)

	actingAdmin(client, &boss).PostJSON("/admin/confirmation-code", nil).AssertNotFound()
}

func TestEveryUserAndVendorActionNeedsItsReason(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	boss := admin(client)
	browser := actingAdmin(client, &boss)
	blocked := blockedUser(t, client)
	other := client.Create(factories.User)
	disabled := vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusDisabled)
	enablePath := fmt.Sprintf("/admin/vendors/%d/disabled", disabled.ID)

	browser.DeleteJSON(blockPath(blocked.ID), map[string]string{}).AssertInvalid("reason")
	browser.DeleteJSON(enablePath, map[string]string{"reason": "short"}).AssertInvalid("reason")
	browser.Post(passwordResetPath(other.ID), url.Values{}).AssertInvalid("reason")

	client.AssertDatabaseMissing("users", db.Values{"id": blocked.ID, "blocked_at": nil})
	client.AssertDatabaseHas("vendors", db.Values{"id": disabled.ID, "status": "disabled"})
	for _, action := range []string{"user.unblocked", "vendor.enabled", "user.password_reset_sent"} {
		client.AssertDatabaseMissing("audit_logs", db.Values{"action": action})
	}

	browser.DeleteJSON(blockPath(blocked.ID), reasonBody).AssertRedirect(userPage(blocked.ID))
	browser.DeleteJSON(enablePath, reasonBody).AssertRedirect(fmt.Sprintf("/admin/vendors/%d", disabled.ID))
	browser.Post(passwordResetPath(other.ID), withReason()).AssertRedirect(userPage(other.ID))

	for _, action := range []string{"user.unblocked", "vendor.enabled", "user.password_reset_sent"} {
		client.AssertDatabaseHas("audit_logs", db.Values{"action": action, "actor_id": boss.ID, "reason": fraudReason})
	}
}

// reasonBody is the JSON body of a DELETE that carries only a reason.
var reasonBody = map[string]string{"reason": fraudReason}
