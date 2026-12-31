package feature_test

import (
	"net/url"
	"regexp"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"

	"app/models"
	"app/tests"
)

var resetLinkPattern = regexp.MustCompile(`https?://\S+(/admin/reset-password/[^\s"<>]+)`)

const forgotMessage = "If this email belongs to an admin, we sent a link to reset the password."

func lastResetPath(t *testing.T, emails *mailtest.Fake) string {
	t.Helper()

	queued := emails.QueuedEmails()
	if len(queued) == 0 {
		t.Fatal("no email was queued")
	}
	found := resetLinkPattern.FindStringSubmatch(queued[len(queued)-1].Text)
	if found == nil {
		t.Fatalf("no reset link in %q", queued[len(queued)-1].Text)
	}

	return found[1]
}

func resetForm(code string) url.Values {
	return url.Values{"password": {newPassword}, "password_confirmation": {newPassword}, "code": {code}}
}

func forgot(client *laraveltest.Client, email string) {
	client.Post("/admin/forgot-password", url.Values{"email": {email}}).
		AssertRedirect("/admin/forgot-password").
		AssertProp("status", forgotMessage)
}

func TestAnAdminResetsAForgottenPassword(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	staff := readyAdmin(t, client)
	device := client.NewBrowser()
	adminLogin(t, device, staff).AssertRedirect("/admin/overview")

	client.Get("/admin/login").AssertOK()
	forgot(client, staff.Email)
	path := lastResetPath(t, emails)

	client.Get(path).AssertOK().AssertInertia("admin/auth/ResetPassword")
	client.Put(path, resetForm(validCode(t, client))).
		AssertRedirect("/admin/login").
		AssertProp("status", "Your password was changed. Log in with your new password.")

	client.AssertDatabaseHas("admins", db.Values{"id": staff.ID, "invitation_token_hash": nil})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "admin.password_reset", "subject_id": staff.ID})
	device.WithoutRedirects().Get("/admin/account").AssertRedirect("/admin/login")
	client.Get(path).AssertStatus(404).AssertInertia("admin/auth/ResetExpired")

	fresh := client.NewBrowser()
	fresh.Post("/admin/login", url.Values{"email": {staff.Email}, "password": {"password"}}).
		AssertInvalidMessage("email", "These credentials do not match our records.")
	fresh.Post("/admin/login", url.Values{"email": {staff.Email}, "password": {newPassword}}).AssertRedirect("/admin/login/code")
}

func TestTheResetNeedsTheCodeToo(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	staff := readyAdmin(t, client)

	forgot(client, staff.Email)
	path := lastResetPath(t, emails)

	client.Put(path, resetForm(wrongCode(t, client))).AssertInvalid("code")

	client.AssertDatabaseHas("admins", db.Values{"id": staff.ID, "failed_logins": 1})
	if found := client.Find[models.Admin](staff.ID); *found.Password != *staff.Password || found.InvitationTokenHash == nil {
		t.Fatal("a wrong code changed the password or used the link")
	}
	client.Get(path).AssertOK().AssertInertia("admin/auth/ResetPassword")
}

func TestResetAndSetupLinksDoNotMix(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	staff := readyAdmin(t, client)
	_, invitation := invitedAdmin(t, client)

	forgot(client, staff.Email)
	path := lastResetPath(t, emails)

	token := path[len("/admin/reset-password/"):]
	client.Get("/admin/invitations/" + token).AssertStatus(404).AssertInertia("admin/auth/InvitationExpired")
	client.Get("/admin/reset-password/" + invitation).AssertStatus(404).AssertInertia("admin/auth/ResetExpired")

	client.Travel(61 * time.Minute)
	client.Get(path).AssertStatus(404).AssertInertia("admin/auth/ResetExpired")
}

func TestAResetLinkWorksForSixtyMinutes(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	staff := readyAdmin(t, client)

	forgot(client, staff.Email)
	path := lastResetPath(t, emails)

	client.Travel(59 * time.Minute)
	client.Get(path).AssertOK().AssertInertia("admin/auth/ResetPassword")
}

func TestForgotPasswordRevealsNothing(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	gone := readyAdmin(t, client, func(a *models.Admin) { a.DeactivatedAt = new(time.Now()) })
	invited, _ := invitedAdmin(t, client)

	for _, email := range []string{"nobody@example.com", gone.Email, invited.Email} {
		forgot(client, email)
	}

	emails.AssertNothingSent()
	client.AssertDatabaseHas("admins", db.Values{"id": gone.ID, "invitation_token_hash": nil})
}
