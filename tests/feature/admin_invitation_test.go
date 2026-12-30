package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func invitedAdmin(t *testing.T, client *laraveltest.Client) (models.Admin, string) {
	t.Helper()

	country := client.Create(factories.Country, func(c *models.Country) {
		c.Supported = true
		c.Timezone = new("Europe/Athens")
	})
	admin, token, err := actions.CreateAdmin(client.Context(), actions.NewAdmin{
		Name: "Ada", Email: "ada@example.com", CountryID: country.ID,
	})
	if err != nil {
		t.Fatal(err)
	}

	return admin, token
}

func TestAnInvitedAdminSetsUpTheirAccount(t *testing.T) {
	client := tests.New(t)
	admin, token := invitedAdmin(t, client)

	page := client.Get("/admin/invitations/" + token).AssertOK().AssertInertia("admin/auth/Invitation")
	secret := strings.ReplaceAll(page.Prop[string]("secret"), " ", "")
	code, _ := actions.TOTPCode(secret, client.Now())

	client.Put("/admin/invitations/"+token, url.Values{
		"password": {"Correct-horse-42"}, "password_confirmation": {"Correct-horse-42"}, "code": {code},
	}).AssertRedirect("/admin/recovery-codes").AssertInertia("admin/auth/RecoveryCodes").AssertPropCount("codes", 10)

	client.AssertDatabaseHas("admins", db.Values{"id": admin.ID, "invitation_token_hash": nil})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "admin.invitation_accepted", "subject_id": admin.ID})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "admin.two_factor_enrolled", "subject_id": admin.ID})
	client.Get("/admin/recovery-codes").AssertRedirect("/admin/login") // shown once only
}

func TestAWrongCodeOrWeakPasswordKeepsTheInvitation(t *testing.T) {
	client := tests.New(t)
	admin, token := invitedAdmin(t, client)

	page := client.Get("/admin/invitations/" + token).AssertOK()
	secret := strings.ReplaceAll(page.Prop[string]("secret"), " ", "")
	code, _ := actions.TOTPCode(secret, client.Now())

	client.Put("/admin/invitations/"+token, url.Values{
		"password": {"short"}, "password_confirmation": {"short"}, "code": {code},
	}).AssertInvalid("password")

	client.Put("/admin/invitations/"+token, url.Values{
		"password": {"Correct-horse-42"}, "password_confirmation": {"Correct-horse-42"}, "code": {"000000"},
	}).AssertInvalid("code")

	client.AssertDatabaseHas("admins", db.Values{"id": admin.ID, "password": nil})
	client.Get("/admin/invitations/" + token).AssertOK().AssertInertia("admin/auth/Invitation")
}

func TestAUsedOrExpiredInvitationShowsTheExpiredPage(t *testing.T) {
	client := tests.New(t)
	admin, token := invitedAdmin(t, client)

	page := client.Get("/admin/invitations/" + token).AssertOK()
	secret := strings.ReplaceAll(page.Prop[string]("secret"), " ", "")
	code, _ := actions.TOTPCode(secret, client.Now())
	client.Put("/admin/invitations/"+token, url.Values{
		"password": {"Correct-horse-42"}, "password_confirmation": {"Correct-horse-42"}, "code": {code},
	}).AssertRedirect("/admin/recovery-codes")

	client.Get("/admin/invitations/" + token).AssertStatus(404).AssertInertia("admin/auth/InvitationExpired")

	_, fresh, err := actions.CreateAdmin(client.Context(), actions.NewAdmin{Name: "Bo", Email: "bo@example.com", CountryID: admin.CountryID})
	if err != nil {
		t.Fatal(err)
	}
	client.Travel(49 * time.Hour)

	client.Get("/admin/invitations/" + fresh).AssertStatus(404).AssertInertia("admin/auth/InvitationExpired")
	client.Put("/admin/invitations/"+fresh, url.Values{
		"password": {"Correct-horse-42"}, "password_confirmation": {"Correct-horse-42"}, "code": {"123456"},
	}).AssertStatus(404)
	client.AssertDatabaseHas("admins", db.Values{"email": "bo@example.com", "password": nil})
}

func TestAnInvitationCanBeAcceptedOnlyOnce(t *testing.T) {
	client := tests.New(t)
	admin, token := invitedAdmin(t, client)
	if _, err := actions.FindInvitation(client.Context(), token); err != nil {
		t.Fatal(err)
	}

	stale := admin // what a second request holds after reading the invitation before the first one saved
	if _, err := actions.AcceptInvitation(client.Context(), &admin, "Correct-horse-42", "JBSWY3DPEHPK3PXP"); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.AcceptInvitation(client.Context(), &stale, "Another-horse-42", "JBSWY3DPEHPK3PXP"); !db.IsNotFound(err) {
		t.Fatalf("the second acceptance returned %v, want not found", err)
	}

	rows, err := db.Table("audit_logs").WhereEq("action", "admin.invitation_accepted").Count(client.Context())
	if err != nil || rows != 1 {
		t.Fatalf("got %d audit rows, %v", rows, err)
	}
}
