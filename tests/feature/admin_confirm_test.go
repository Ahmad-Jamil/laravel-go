package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

const fraudReason = "Fraud reported by three customers"

// confirmation is what a critical action of the admin posts: a reason and a valid emailed code.
func confirmation(t *testing.T, client *laraveltest.Client, admin models.Admin) url.Values {
	t.Helper()

	return url.Values{"reason": {fraudReason}, "code": {validCode(t, client, admin)}}
}

func TestACriticalActionNeedsAReasonAndACode(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	vendor := vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusActive)
	path := fmt.Sprintf("/admin/vendors/%d/disabled", vendor.ID)
	browser := actingAdmin(client, &boss)

	browser.Post(path, url.Values{}).AssertInvalid("reason", "code")
	browser.Post(path, url.Values{"reason": {"too short"}, "code": {validCode(t, client, boss)}}).AssertInvalid("reason")
	client.AssertDatabaseHas("vendors", db.Values{"id": vendor.ID, "status": "active"})

	browser.Post(path, url.Values{"reason": {fraudReason}, "code": {wrongCode(t, client, boss)}}).AssertInvalid("code")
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
	browser.Post(path(first), confirmation(t, client, boss)).AssertRedirect(fmt.Sprintf("/admin/vendors/%d", first.ID))
	client.AssertDatabaseHas("vendors", db.Values{"id": first.ID, "status": "disabled"})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "admin.reauthenticated", "actor_id": boss.ID})
	browser.Get("/admin/vendors").AssertProp("admin.confirmed", true)

	browser.Post(path(second), url.Values{"reason": {fraudReason}}).AssertRedirect(fmt.Sprintf("/admin/vendors/%d", second.ID))
	client.AssertDatabaseHas("vendors", db.Values{"id": second.ID, "status": "disabled"})

	client.Travel(11 * time.Minute)
	browser.Post(path(third), url.Values{"reason": {fraudReason}}).AssertInvalid("code")
	client.AssertDatabaseHas("vendors", db.Values{"id": third.ID, "status": "active"})
}

func TestTheDialogGetsItsCodeByEmail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	boss := admin(client)
	first := vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusActive)
	second := vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusActive)
	browser := actingAdmin(client, &boss)
	path := func(v models.Vendor) string { return fmt.Sprintf("/admin/vendors/%d/disabled", v.ID) }

	browser.PostJSON("/admin/confirmation-code", nil).AssertOK()
	queued := emails.Queued[mails.AdminCode]()
	if len(queued) != 1 || !queued[0].HasTo(boss.Email) {
		t.Fatalf("queued codes = %+v, want one to %s", queued, boss.Email)
	}
	code := queued[0].Mailable.Code
	client.AssertDatabaseMissing("admins", db.Values{"id": boss.ID, "email_code_hash": code})

	// A second code within a minute is refused, and the first one keeps working.
	browser.PostJSON("/admin/confirmation-code", nil).AssertUnprocessable().AssertDontSee(code)
	emails.AssertQueuedTimes[mails.AdminCode](1)

	browser.Post(path(first), url.Values{"reason": {fraudReason}, "code": {code}}).AssertRedirect(fmt.Sprintf("/admin/vendors/%d", first.ID))
	client.AssertDatabaseHas("vendors", db.Values{"id": first.ID, "status": "disabled"})
	client.AssertDatabaseHas("admins", db.Values{"id": boss.ID, "email_code_hash": nil})

	// The code is used up, so it does not work again once the confirmation runs out.
	client.Travel(11 * time.Minute)
	browser.Post(path(second), url.Values{"reason": {fraudReason}, "code": {code}}).AssertInvalid("code")

	browser.PostJSON("/admin/confirmation-code", nil).AssertOK().AssertDontSee(emails.Queued[mails.AdminCode]()[1].Mailable.Code)
	emails.AssertQueuedTimes[mails.AdminCode](2)
}

func TestAnEmailedCodeRunsOutAfterTenMinutes(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	vendor := vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusActive)
	browser := actingAdmin(client, &boss)
	path := fmt.Sprintf("/admin/vendors/%d/disabled", vendor.ID)

	code := validCode(t, client, boss)
	client.Travel(10*time.Minute + time.Second)
	browser.Post(path, url.Values{"reason": {fraudReason}, "code": {code}}).AssertInvalid("code")
	client.AssertDatabaseHas("vendors", db.Values{"id": vendor.ID, "status": "active"})
}

func TestANewCodeReplacesTheLastOne(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	vendor := vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusActive)
	browser := actingAdmin(client, &boss)
	path := fmt.Sprintf("/admin/vendors/%d/disabled", vendor.ID)

	old := validCode(t, client, boss)
	fresh := validCode(t, client, boss)
	if old != fresh {
		browser.Post(path, url.Values{"reason": {fraudReason}, "code": {old}}).AssertInvalid("code")
	}
	browser.Post(path, url.Values{"reason": {fraudReason}, "code": {fresh}}).AssertRedirect(fmt.Sprintf("/admin/vendors/%d", vendor.ID))
}
