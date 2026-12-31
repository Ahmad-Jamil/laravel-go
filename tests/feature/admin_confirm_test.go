package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

const fraudReason = "Fraud reported by three customers"

// confirmation is what a critical action posts: a reason and a valid two-factor code.
func confirmation(t *testing.T, client *laraveltest.Client) url.Values {
	t.Helper()

	return url.Values{"reason": {fraudReason}, "code": {validCode(t, client)}}
}

func TestACriticalActionNeedsAReasonAndACode(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	vendor := vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusActive)
	path := fmt.Sprintf("/admin/vendors/%d/disabled", vendor.ID)
	browser := actingAdmin(client, &boss)

	browser.Post(path, url.Values{}).AssertInvalid("reason", "code")
	browser.Post(path, url.Values{"reason": {"too short"}, "code": {validCode(t, client)}}).AssertInvalid("reason")
	client.AssertDatabaseHas("vendors", db.Values{"id": vendor.ID, "status": "active"})

	browser.Post(path, url.Values{"reason": {fraudReason}, "code": {wrongCode(t, client)}}).AssertInvalid("code")
	client.AssertDatabaseHas("vendors", db.Values{"id": vendor.ID, "status": "active"})
	client.AssertDatabaseHas("admins", db.Values{"id": boss.ID, "failed_logins": 1})
}

func TestAConfirmationLastsTenMinutes(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	first := vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusActive)
	second := vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusActive)
	third := vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusActive)
	browser := actingAdmin(client, &boss)
	path := func(v models.Vendor) string { return fmt.Sprintf("/admin/vendors/%d/disabled", v.ID) }

	browser.Get("/admin/vendors").AssertProp("admin.confirmed", false)
	browser.Post(path(first), confirmation(t, client)).AssertRedirect("/admin/vendors")
	client.AssertDatabaseHas("vendors", db.Values{"id": first.ID, "status": "disabled"})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "admin.reauthenticated", "actor_id": boss.ID})
	browser.Get("/admin/vendors").AssertProp("admin.confirmed", true)

	browser.Post(path(second), url.Values{"reason": {fraudReason}}).AssertRedirect("/admin/vendors")
	client.AssertDatabaseHas("vendors", db.Values{"id": second.ID, "status": "disabled"})

	client.Travel(11 * time.Minute)
	browser.Post(path(third), url.Values{"reason": {fraudReason}}).AssertInvalid("code")
	client.AssertDatabaseHas("vendors", db.Values{"id": third.ID, "status": "active"})
}
