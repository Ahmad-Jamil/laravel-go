package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/models"
	"app/tests"
)

const newPassword = "Fresh-horse-4242"

func passwordForm(client *laraveltest.Client, current, code, next string) url.Values {
	return url.Values{
		"current_password": {current}, "code": {code}, "password": {next}, "password_confirmation": {next},
	}
}

func TestChangingThePasswordKeepsThisTabOnly(t *testing.T) {
	client := tests.New(t)
	staff := readyAdmin(t, client)
	other := client.NewBrowser()
	adminLogin(t, client, staff).AssertRedirect("/admin/overview")
	adminLogin(t, other, staff).AssertRedirect("/admin/overview")

	client.Put("/admin/account/password", passwordForm(client, "password", validCode(t, client), newPassword)).
		AssertRedirect("/admin/account").
		AssertProp("status", "Your password was changed.")

	client.Get("/admin/account").AssertOK().AssertInertia("admin/account/Show")
	other.WithoutRedirects().Get("/admin/account").AssertRedirect("/admin/login")

	client.AssertDatabaseHas("audit_logs", db.Values{"action": "admin.password_changed", "subject_id": staff.ID, "actor_id": staff.ID})

	fresh := client.NewBrowser()
	fresh.Post("/admin/login", url.Values{"email": {staff.Email}, "password": {"password"}}).
		AssertInvalidMessage("email", "These credentials do not match our records.")
	fresh.Post("/admin/login", url.Values{"email": {staff.Email}, "password": {newPassword}}).AssertRedirect("/admin/login/code")
}

func TestAWrongCurrentPasswordOrCodeChangesNothing(t *testing.T) {
	client := tests.New(t)
	staff := readyAdmin(t, client)
	adminLogin(t, client, staff).AssertRedirect("/admin/overview")

	client.Put("/admin/account/password", passwordForm(client, "not-my-password", validCode(t, client), newPassword)).
		AssertInvalid("current_password")
	client.Put("/admin/account/password", passwordForm(client, "password", wrongCode(t, client), newPassword)).
		AssertInvalid("code")
	client.Put("/admin/account/password", passwordForm(client, "password", validCode(t, client), "short")).
		AssertInvalid("password")

	if found := client.Find[models.Admin](staff.ID); *found.Password != *staff.Password {
		t.Fatal("the password changed")
	}
	client.AssertDatabaseMissing("audit_logs", db.Values{"action": "admin.password_changed"})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "admin.two_factor_failed", "subject_id": staff.ID})
}

func TestNewRecoveryCodesReplaceTheOldOnes(t *testing.T) {
	client := tests.New(t)
	staff := readyAdmin(t, client)
	adminLogin(t, client, staff).AssertRedirect("/admin/overview")

	client.Post("/admin/account/recovery-codes", url.Values{"code": {wrongCode(t, client)}}).AssertInvalid("code")

	first := client.Post("/admin/account/recovery-codes", url.Values{"code": {validCode(t, client)}}).
		AssertRedirect("/admin/account").
		AssertInertia("admin/account/Show").
		AssertPropCount("new_recovery_codes", 10).
		Prop[[]string]("new_recovery_codes")
	client.Get("/admin/account").AssertProp("account.recovery_codes_left", 10)

	second := client.Post("/admin/account/recovery-codes", url.Values{"code": {validCode(t, client)}}).
		AssertRedirect("/admin/account").
		Prop[[]string]("new_recovery_codes")

	// The codes are shown once.
	client.Get("/admin/account").AssertProp("new_recovery_codes", nil)

	old := client.NewBrowser()
	adminPassword(old, staff).AssertRedirect("/admin/login/code")
	old.Post("/admin/login/code", url.Values{"code": {first[0]}}).AssertInvalid("code")

	fresh := client.NewBrowser()
	adminPassword(fresh, staff).AssertRedirect("/admin/login/code")
	fresh.Post("/admin/login/code", url.Values{"code": {second[0]}}).AssertRedirect("/admin/overview")

	client.AssertDatabaseHas("audit_logs", db.Values{"action": "admin.recovery_codes_regenerated", "subject_id": staff.ID})
}

func TestLoggingOutOtherDevices(t *testing.T) {
	client := tests.New(t)
	staff := readyAdmin(t, client)
	other := client.NewBrowser()
	adminLogin(t, client, staff).AssertRedirect("/admin/overview")
	adminLogin(t, other, staff).AssertRedirect("/admin/overview")

	client.Delete("/admin/account/sessions").AssertRedirect("/admin/account")

	client.Get("/admin/account").AssertOK()
	other.WithoutRedirects().Get("/admin/account").AssertRedirect("/admin/login")

	client.AssertDatabaseHas("audit_logs", db.Values{"action": "admin.sessions_ended", "subject_id": staff.ID, "actor_id": staff.ID})
	changes, err := db.Table("audit_logs").WhereEq("action", "admin.sessions_ended").Pluck[string](client.Context(), "changes")
	if err != nil || len(changes) != 1 || changes[0] != `{"own": true}` {
		t.Fatalf("changes = %v, %v", changes, err)
	}
}
