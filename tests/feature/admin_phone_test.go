package feature_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func invitation(country int64, phone string) map[string]any {
	return map[string]any{
		"name": "Ada Analyst", "email": "ada@example.com", "phone": phone, "country_id": country,
		"role_ids": []int64{}, "reason": fraudReason,
	}
}

func TestInvitingAnAdminNeedsAPhone(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	boss := admin(client)
	browser := actingAdmin(client, &boss)

	body := invitation(boss.CountryID, "")
	browser.PostJSON("/admin/admins", body).AssertInvalid("phone")
	delete(body, "phone")
	browser.PostJSON("/admin/admins", body).AssertInvalid("phone")
	client.AssertDatabaseMissing("admins", db.Values{"email": "ada@example.com"})
}

func TestThePhoneIsJoinedToTheCountryExtensionAndStoredNormalised(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	boss := admin(client) // the factory country's extension is +20
	browser := actingAdmin(client, &boss)

	browser.PostJSON("/admin/admins", invitation(boss.CountryID, "010 (123) 456-78")).AssertRedirectContains("/admin/admins/")
	client.AssertDatabaseHas("admins", db.Values{"email": "ada@example.com", "phone": "+2010123456" + "78"})

	other := invitation(boss.CountryID, "+30 690-000-0009")
	other["email"] = "bo@example.com"
	browser.PostJSON("/admin/admins", other).AssertRedirectContains("/admin/admins/")
	client.AssertDatabaseHas("admins", db.Values{"email": "bo@example.com", "phone": "+306900000009"})
}

func TestAnInvalidOrDuplicatePhoneIsRefused(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	boss := admin(client)
	browser := actingAdmin(client, &boss)

	for _, phone := range []string{"abc", "12", "+0123456789", "+1234567890123456", "12345678901234567890", "++201012345678", "+20 1012 34x678"} {
		browser.PostJSON("/admin/admins", invitation(boss.CountryID, phone)).AssertInvalid("phone")
	}
	client.AssertDatabaseMissing("admins", db.Values{"email": "ada@example.com"})

	browser.PostJSON("/admin/admins", invitation(boss.CountryID, "+201012345678")).AssertRedirectContains("/admin/admins/")
	again := invitation(boss.CountryID, "01012345678")
	again["email"] = "other@example.com"
	browser.PostJSON("/admin/admins", again).AssertInvalid("phone")
	client.AssertDatabaseMissing("admins", db.Values{"email": "other@example.com"})

	// The boss's own phone is taken too.
	mine := invitation(boss.CountryID, *boss.Phone)
	mine["email"] = "third@example.com"
	browser.PostJSON("/admin/admins", mine).AssertInvalid("phone")
}

func TestTheInvitationAndItsResendNeedAReasonAndKeepOnlyAMaskedPhone(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	boss := admin(client)
	browser := actingAdmin(client, &boss)

	short := invitation(boss.CountryID, "+201012345678")
	short["reason"] = "short"
	browser.PostJSON("/admin/admins", short).AssertInvalid("reason")
	delete(short, "reason")
	browser.PostJSON("/admin/admins", short).AssertInvalid("reason")
	client.AssertDatabaseMissing("admins", db.Values{"email": "ada@example.com"})

	browser.PostJSON("/admin/admins", invitation(boss.CountryID, "+201012345678")).AssertRedirectContains("/admin/admins/")
	invited, err := model.Query[models.Admin]().WhereEq("email", "ada@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	rows, err := db.Table("audit_logs").WhereEq("action", "admin.invited").Get[struct {
		Reason  *string `db:"reason"`
		Changes *string `db:"changes"`
	}](client.Context())
	if err != nil || len(rows) != 1 {
		t.Fatalf("rows = %v, %v", rows, err)
	}
	if rows[0].Reason == nil || *rows[0].Reason != fraudReason {
		t.Fatalf("reason = %v", rows[0].Reason)
	}
	var changes map[string]any
	if err := json.Unmarshal([]byte(*rows[0].Changes), &changes); err != nil {
		t.Fatal(err)
	}
	if changes["phone"] != "+201*******78" || strings.Contains(*rows[0].Changes, "1012345678") {
		t.Fatalf("the audit row has %v, want the masked phone only", changes["phone"])
	}

	base := fmt.Sprintf("/admin/admins/%d/invitation", invited.ID)
	browser.PostJSON(base, map[string]any{}).AssertInvalid("reason")
	browser.PostJSON(base, map[string]any{"reason": fraudReason}).AssertRedirectContains("/admin/admins/")
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "admin.invitation_resent", "subject_id": invited.ID, "reason": fraudReason})
}

func TestTheEditFormChangesThePhoneAndAuditsItMasked(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	target := readyAdmin(t, client)
	browser := actingAdmin(client, &boss)
	base := fmt.Sprintf("/admin/admins/%d", target.ID)

	browser.Get(base+"/edit").AssertOK().AssertProp("target.phone", *target.Phone).AssertProp("countries.0.phone_extension", "+20")
	browser.Get(base).AssertOK().AssertProp("target.phone_masked", target.MaskedPhone()).AssertPropMissing("target.phone")

	browser.PutJSON(base, map[string]any{"country_id": target.CountryID, "phone": "nope", "role_ids": roleIDsOf(t, client, target), "reason": fraudReason}).
		AssertInvalid("phone")
	browser.PutJSON(base, map[string]any{"country_id": target.CountryID, "phone": *boss.Phone, "role_ids": roleIDsOf(t, client, target), "reason": fraudReason}).
		AssertInvalid("phone")

	browser.PutJSON(base, map[string]any{"country_id": target.CountryID, "phone": "+35799123456", "role_ids": roleIDsOf(t, client, target), "reason": fraudReason}).
		AssertRedirect(base)
	client.AssertDatabaseHas("admins", db.Values{"id": target.ID, "phone": "+35799123456"})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "admin.phone_changed", "subject_id": target.ID, "reason": fraudReason})
	changed, err := db.Table("audit_logs").WhereEq("action", "admin.phone_changed").Pluck[string](client.Context(), "changes")
	if err != nil || len(changed) != 1 || strings.Contains(changed[0], "99123456") || strings.Contains(changed[0], *target.Phone) {
		t.Fatalf("the phone audit row is %v, %v; want masked numbers", changed, err)
	}

	// An empty phone keeps the number.
	browser.PutJSON(base, map[string]any{"country_id": target.CountryID, "phone": "", "role_ids": roleIDsOf(t, client, target), "reason": fraudReason}).
		AssertRedirect(base)
	client.AssertDatabaseHas("admins", db.Values{"id": target.ID, "phone": "+35799123456"})
}

func roleIDsOf(t *testing.T, client *laraveltest.Client, target models.Admin) []int64 {
	t.Helper()

	ids, err := db.Table("admin_roles").WhereEq("admin_id", target.ID).OrderBy("role_id").Pluck[int64](client.Context(), "role_id")
	if err != nil {
		t.Fatal(err)
	}
	if ids == nil {
		ids = []int64{}
	}

	return ids
}

func TestNormalizingPhones(t *testing.T) {
	country := models.Country{PhoneExtension: "+971"}
	good := map[string]string{
		"050 123 4567":       "+971501234567",
		"501234567":          "+971501234567",
		"+44 (20) 7946.0958": "+442079460958",
		" +306900000009 ":    "+306900000009",
	}
	for raw, want := range good {
		if got, err := actions.NormalizePhone(country, raw); err != nil || got != want {
			t.Errorf("%q = %q, %v; want %q", raw, got, err, want)
		}
	}
	for _, raw := range []string{"", "   ", "abc", "+", "+12", "+0501234567", "12-34", "+1234567890123456", "+44 20 7946 09xx"} {
		if got, err := actions.NormalizePhone(country, raw); err == nil {
			t.Errorf("%q was accepted as %q", raw, got)
		}
	}
}

func TestTheAdminPhoneIsMaskedForDisplay(t *testing.T) {
	phone := "+35799123456"
	if got := (models.Admin{Phone: &phone}).MaskedPhone(); got != "+357******56" {
		t.Fatalf("masked = %q", got)
	}
	if got := (models.Admin{}).MaskedPhone(); got != "" {
		t.Fatalf("masked = %q", got)
	}
}

func TestTheCommandNeedsAPhone(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Country, func(c *models.Country) { c.CountryCode = "GR"; c.Supported = true; c.Timezone = new("Europe/Athens") })

	client.Command("admin:create a@example.com --super --country=GR").AssertFailed()
	client.Command("admin:create a@example.com --super --country=GR --phone=abc").AssertFailed()
	client.AssertDatabaseCount("admins", 0)

	client.Command("admin:create a@example.com --super --country=GR --phone=+35799123456").AssertSuccessful()
	client.AssertDatabaseHas("admins", db.Values{"email": "a@example.com", "phone": "+35799123456"})
	client.Command("admin:create b@example.com --super --country=GR --phone=+35799123456").AssertFailed()
	client.AssertDatabaseCount("admins", 1)
}
