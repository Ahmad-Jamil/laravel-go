package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

func readyAdmin(t *testing.T, client *laraveltest.Client, changes ...func(*models.Admin)) models.Admin {
	t.Helper()

	country := client.Create(factories.Country)

	staff := client.Create(factories.Admin, append([]func(*models.Admin){func(a *models.Admin) { a.CountryID = country.ID }}, changes...)...)

	role, err := models.SuperAdminRole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := models.AssignRole(client.Context(), staff.ID, role.ID, nil); err != nil {
		t.Fatal(err)
	}

	return staff
}

// validCode stores a fresh code for the admin, as the emailed one is stored, and returns it. The code emailed
// before stops working.
func validCode(t *testing.T, client *laraveltest.Client, admin models.Admin) string {
	t.Helper()

	code, err := actions.IssueAdminCode(client.Context(), &admin)
	if err != nil {
		t.Fatal(err)
	}

	return code
}

// wrongCode stores a fresh code for the admin and returns a different six-digit code.
func wrongCode(t *testing.T, client *laraveltest.Client, admin models.Admin) string {
	t.Helper()

	if validCode(t, client, admin) == "000000" {
		return "111111"
	}

	return "000000"
}

func adminPassword(client *laraveltest.Client, admin models.Admin) *webtest.Response {
	return client.Post("/admin/login", url.Values{"email": {admin.Email}, "password": {"password"}})
}

func adminLogin(t *testing.T, client *laraveltest.Client, admin models.Admin) *webtest.Response {
	t.Helper()

	adminPassword(client, admin).AssertRedirect("/admin/login/code")

	return client.Post("/admin/login/code", url.Values{"code": {validCode(t, client, admin)}})
}

func TestAnAdminLogsInWithPasswordAndCode(t *testing.T) {
	client := tests.New(t)
	admin := readyAdmin(t, client)

	client.Get("/admin").AssertRedirect("/admin/login")

	adminPassword(client, admin).AssertRedirect("/admin/login/code").AssertInertia("admin/auth/Code")
	client.Post("/admin/login/code", url.Values{"code": {validCode(t, client, admin)}}).AssertRedirect("/admin/overview")
	client.WithoutRedirects().Get("/admin").AssertRedirect("/admin/overview")

	for _, path := range []string{"/admin/login", "/admin/invitations/x"} {
		client.Get(path).
			AssertHeader("Cache-Control", "no-store").
			AssertHeader("Referrer-Policy", "no-referrer").
			AssertHeader("X-Robots-Tag", "noindex")
	}

	client.AssertDatabaseHas("audit_logs", db.Values{"action": "admin.login", "actor_type": "admin", "actor_id": admin.ID})
	client.AssertDatabaseHas("admins", db.Values{"id": admin.ID, "failed_logins": 0})
	if found := client.Find[models.Admin](admin.ID); found.LastLoginAt == nil || found.LastLoginIP == nil {
		t.Fatalf("the login was not recorded: %v, %v", found.LastLoginAt, found.LastLoginIP)
	}
}

func TestTheLoginCodeComesByEmail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	admin := readyAdmin(t, client)

	adminPassword(client, admin).AssertRedirect("/admin/login/code")
	queued := emails.Queued[mails.AdminCode]()
	if len(queued) != 1 || !queued[0].HasTo(admin.Email) || len(queued[0].Mailable.Code) != 6 {
		t.Fatalf("queued codes = %+v, want one six-digit code to %s", queued, admin.Email)
	}
	code := queued[0].Mailable.Code
	client.AssertDatabaseMissing("admins", db.Values{"id": admin.ID, "email_code_hash": code})

	client.Post("/admin/login/code", url.Values{"code": {code}}).AssertRedirect("/admin/overview")
	client.AssertDatabaseHas("admins", db.Values{"id": admin.ID, "email_code_hash": nil, "email_code_expires_at": nil})

	// The code works once.
	client.Post("/admin/logout", nil).AssertRedirect("/admin/login")
	client.Travel(time.Minute)
	adminPassword(client, admin).AssertRedirect("/admin/login/code")
	client.Post("/admin/login/code", url.Values{"code": {code}}).AssertInvalid("code")
	client.WithoutRedirects().Get("/admin").AssertRedirect("/admin/login")
}

func TestANewLoginCodeCanBeAskedForOnceAMinute(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	admin := readyAdmin(t, client)

	client.Post("/admin/login/code/resend", nil).AssertRedirect("/admin/login")
	emails.AssertNothingSent()

	adminPassword(client, admin).AssertRedirect("/admin/login/code")
	first := emails.Queued[mails.AdminCode]()[0].Mailable.Code

	client.Post("/admin/login/code/resend", nil).AssertInvalid("code")
	emails.AssertQueuedTimes[mails.AdminCode](1)

	// Logging in again within the minute sends nothing new: the first code still works.
	adminPassword(client, admin).AssertRedirect("/admin/login/code")
	emails.AssertQueuedTimes[mails.AdminCode](1)

	client.Travel(time.Minute)
	client.Post("/admin/login/code/resend", nil).
		AssertRedirect("/admin/login/code").
		AssertProp("status", "We emailed you a new code.")
	emails.AssertQueuedTimes[mails.AdminCode](2)
	second := emails.Queued[mails.AdminCode]()[1].Mailable.Code

	if first != second {
		client.Post("/admin/login/code", url.Values{"code": {first}}).AssertInvalid("code")
	}
	client.Post("/admin/login/code", url.Values{"code": {second}}).AssertRedirect("/admin/overview")
}

func TestTheCodeStepNeedsAFreshPasswordStep(t *testing.T) {
	client := tests.New(t)
	admin := readyAdmin(t, client)

	client.Post("/admin/login/code", url.Values{"code": {validCode(t, client, admin)}}).AssertRedirect("/admin/login")
	client.Get("/admin/login/code").AssertRedirect("/admin/login")
	client.WithoutRedirects().Get("/admin").AssertRedirect("/admin/login")

	adminPassword(client, admin).AssertRedirect("/admin/login/code")
	client.Travel(6 * time.Minute)
	client.Get("/admin/login/code").AssertRedirect("/admin/login")
	client.Post("/admin/login/code", url.Values{"code": {validCode(t, client, admin)}}).AssertRedirect("/admin/login")
	client.WithoutRedirects().Get("/admin").AssertRedirect("/admin/login")
	client.AssertDatabaseMissing("audit_logs", db.Values{"action": "admin.login"})
}

func TestWrongPasswordsAndCodesLockTheAccount(t *testing.T) {
	client := tests.New(t)
	admin := readyAdmin(t, client)
	other := client.NewBrowser()

	for range 9 {
		client.Post("/admin/login", url.Values{"email": {admin.Email}, "password": {"wrong-password"}}).
			AssertInvalidMessage("email", "These credentials do not match our records.")
	}
	client.AssertDatabaseHas("admins", db.Values{"id": admin.ID, "failed_logins": 9})
	client.Travel(time.Minute)

	// A second browser passes the password step before the lock-out, and must not finish after it.
	adminPassword(other, admin).AssertRedirect("/admin/login/code")

	adminPassword(client, admin).AssertRedirect("/admin/login/code")
	client.Post("/admin/login/code", url.Values{"code": {wrongCode(t, client, admin)}}).
		AssertRedirect("/admin/login").
		AssertProp("status", "Too many failed attempts. Try again in 15 minutes.")
	client.AssertDatabaseHas("admins", db.Values{"id": admin.ID, "failed_logins": 0})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "admin.locked", "subject_id": admin.ID})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "admin.two_factor_failed", "subject_id": admin.ID})

	other.Post("/admin/login/code", url.Values{"code": {validCode(t, client, admin)}}).AssertRedirect("/admin/login")
	other.WithoutRedirects().Get("/admin").AssertRedirect("/admin/login")

	adminPassword(client, admin).AssertInvalidMessage("email", "Too many failed attempts. Try again in 15 minutes.")
	client.AssertDatabaseMissing("audit_logs", db.Values{"action": "admin.login"})

	client.Travel(16 * time.Minute)
	adminLogin(t, client, admin).AssertRedirect("/admin/overview")
	client.WithoutRedirects().Get("/admin").AssertRedirect("/admin/overview")
}

func TestUnknownEmailAndDeactivatedAdminGetTheSameMessage(t *testing.T) {
	client := tests.New(t)
	deactivated := readyAdmin(t, client, func(a *models.Admin) { a.DeactivatedAt = new(time.Now()) })
	notSetUp := readyAdmin(t, client, func(a *models.Admin) { a.Password = nil })

	for _, email := range []string{"nobody@example.com", deactivated.Email, notSetUp.Email} {
		client.Post("/admin/login", url.Values{"email": {email}, "password": {"password"}}).
			AssertInvalidMessage("email", "These credentials do not match our records.")
	}
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "admin.login_failed", "actor_id": nil})
	client.WithoutRedirects().Get("/admin").AssertRedirect("/admin/login")
}

func TestTheAdminSessionExpires(t *testing.T) {
	client := tests.New(t)
	admin := readyAdmin(t, client)

	adminLogin(t, client, admin)
	client.WithoutRedirects().Get("/admin").AssertRedirect("/admin/overview")
	client.Travel(31 * time.Minute)
	client.WithoutRedirects().Get("/admin").AssertRedirect("/admin/login")

	adminLogin(t, client, admin)
	for elapsed := 20 * time.Minute; elapsed <= 11*time.Hour+40*time.Minute; elapsed += 20 * time.Minute {
		client.Travel(20 * time.Minute)
		client.WithoutRedirects().Get("/admin").AssertRedirect("/admin/overview")
	}
	client.Travel(20 * time.Minute)
	client.WithoutRedirects().Get("/admin").AssertRedirect("/admin/login")
}

func TestAnAdminWhoIsDeactivatedIsLoggedOut(t *testing.T) {
	client := tests.New(t)
	admin := readyAdmin(t, client)

	adminLogin(t, client, admin)
	if _, err := db.Table("admins").WhereEq("id", admin.ID).Update(client.Context(), db.Values{"deactivated_at": client.Now()}); err != nil {
		t.Fatal(err)
	}

	client.WithoutRedirects().Get("/admin").AssertRedirect("/admin/login")
	client.GetJSON("/admin").AssertUnauthorized()
}

func TestACustomerSessionIsNotAnAdminSession(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	admin := readyAdmin(t, client)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertRedirect("/")
	client.WithoutRedirects().Get("/admin").AssertRedirect("/admin/login")

	adminLogin(t, client, admin)
	client.Post("/admin/logout", nil).AssertRedirect("/admin/login")
	client.Get("/profile").AssertOK()
	client.WithoutRedirects().Get("/admin").AssertRedirect("/admin/login")

	adminLogin(t, client, admin)
	client.Post("/logout", nil).AssertRedirect("/login")
	client.WithoutRedirects().Get("/profile").AssertRedirect("/login")
	client.WithoutRedirects().Get("/admin").AssertRedirect("/admin/overview")
}

func TestCustomerAndAdminLoginsStayApart(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	admin := readyAdmin(t, client)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}})
	client.Get("/admin/overview").AssertRedirect("/admin/login")

	adminLogin(t, client, admin).AssertRedirect("/admin/overview").AssertOK()
	client.Post("/admin/logout", nil).AssertRedirect("/admin/login")
	client.Get("/profile").AssertOK()
	client.Get("/admin/overview").AssertRedirect("/admin/login")
}

func TestAGuestIsSentBackToThePageTheyAskedFor(t *testing.T) {
	client := tests.New(t)
	admin := readyAdmin(t, client)

	client.Get("/admin/vendors").AssertRedirect("/admin/login")
	adminLogin(t, client, admin).AssertRedirect("/admin/vendors")
}

func TestRevokedSessionsAreLoggedOut(t *testing.T) {
	client := tests.New(t)
	staff := readyAdmin(t, client)

	adminLogin(t, client, staff)
	client.WithoutRedirects().Get("/admin").AssertRedirect("/admin/overview")

	if err := actions.RevokeAdminSessions(client.Context(), &staff, client.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	client.Travel(time.Second)
	client.WithoutRedirects().Get("/admin").AssertRedirect("/admin/login")

	adminLogin(t, client, staff)
	client.WithoutRedirects().Get("/admin").AssertRedirect("/admin/overview")
}
