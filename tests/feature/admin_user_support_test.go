package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func passwordResetPath(id int64) string { return fmt.Sprintf("/admin/users/%d/password-reset", id) }
func sessionsPath(id int64) string      { return fmt.Sprintf("/admin/users/%d/sessions", id) }

// resetToken is the token in the only reset email queued so far.
func resetToken(t *testing.T, emails *mailtest.Fake) string {
	t.Helper()

	sent := emails.Queued[auth.ResetPasswordEmail]()
	if len(sent) != 1 {
		t.Fatalf("reset emails = %d, want 1", len(sent))
	}
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}

	return strings.TrimPrefix(link.Path, "/reset-password/")
}

func TestPasswordResetEmailIsSent(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	boss := admin(client)
	user := client.Create(factories.User)

	actingAdmin(client, &boss).Post(passwordResetPath(user.ID), url.Values{}).
		AssertRedirect(userPage(user.ID)).
		AssertSessionHas("status", "Password reset email sent.")

	emails.AssertQueued(func(m auth.ResetPasswordEmail, email mail.QueuedEmail) bool { return email.HasTo(user.Email) })
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "user.password_reset_sent", "actor_id": boss.ID, "subject_id": user.ID})

	// A second one within a minute is not sent.
	actingAdmin(client, &boss).Post(passwordResetPath(user.ID), url.Values{}).
		AssertSessionHas("status", "A reset email was sent less than a minute ago. Try again shortly.")
	countAudits(t, client, "user.password_reset_sent", 1)

	// It is the standard link: the user chooses the new password.
	client.NewBrowser().Post("/reset-password", url.Values{
		"token": {resetToken(t, emails)}, "email": {user.Email},
		"password": {"a-new-Passw0rd!"}, "password_confirmation": {"a-new-Passw0rd!"},
	}).AssertRedirect("/").AssertAuthenticatedAs(&user)
}

func TestPasswordResetForADeletedUserIsRefused(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	boss := admin(client)
	user := client.Create(factories.User, func(u *models.User) { u.DeletedAt = new(client.Now()) })

	actingAdmin(client, &boss).Post(passwordResetPath(user.ID), url.Values{}).AssertNotFound()
	emails.AssertNotSent[auth.ResetPasswordEmail]()
	client.AssertDatabaseMissing("audit_logs", db.Values{"action": "user.password_reset_sent"})
}

func TestEndingSessionsLogsTheUserOut(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"SESSION_DRIVER": "database"}))
	boss := admin(client)
	user := client.Create(factories.User)
	phone, laptop := client.NewBrowser(), client.NewBrowser()
	logIn(phone, user)
	logIn(laptop, user)
	phone.Get("/appointments").AssertAuthenticatedAs(&user)

	actingAdmin(client, &boss).DeleteJSON(sessionsPath(user.ID)).
		AssertRedirect(userPage(user.ID)).
		AssertSessionHas("status", "The user was logged out everywhere.")

	client.AssertDatabaseMissing("sessions", db.Values{"user_id": user.ID})
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "remember_token": nil})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "user.sessions_ended", "actor_id": boss.ID, "subject_id": user.ID})
	phone.Get("/appointments").AssertRedirect("/login").AssertGuest()
	laptop.Get("/appointments").AssertRedirect("/login").AssertGuest()

	// The user can still log in again.
	client.NewBrowser().Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticatedAs(&user)
}

func TestBothNeedTheirPermissions(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	staff := roleAdmin(client, models.UsersView)
	user := client.Create(factories.User)

	actingAdmin(client, &staff).Post(passwordResetPath(user.ID), url.Values{}).AssertForbidden()
	actingAdmin(client, &staff).Delete(sessionsPath(user.ID)).AssertForbidden()
	emails.AssertNotSent[auth.ResetPasswordEmail]()

	resetter := roleAdmin(client, models.UsersView, models.UsersSendPasswordReset)
	actingAdmin(client, &resetter).Post(passwordResetPath(user.ID), url.Values{}).AssertRedirect(userPage(user.ID))
	actingAdmin(client, &resetter).Delete(sessionsPath(user.ID)).AssertForbidden()

	ender := roleAdmin(client, models.UsersView, models.UsersLogoutEverywhere)
	actingAdmin(client, &ender).Delete(sessionsPath(user.ID)).AssertRedirect(userPage(user.ID))
}

func TestAdminNeverSeesAPassword(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	boss := admin(client)
	user := client.Create(factories.User)
	logIn(client.NewBrowser(), user)
	stored := storedUser(t, client, user.ID)
	browser := actingAdmin(client, &boss)

	responses := []string{
		browser.Get(userPage(user.ID)).Body,
		browser.Post(passwordResetPath(user.ID), url.Values{}).Body,
		browser.DeleteJSON(sessionsPath(user.ID)).Body,
		browser.Get(userPage(user.ID)).Body,
	}
	secrets := []string{stored.Password, resetToken(t, emails)}
	if stored.RememberToken != nil {
		secrets = append(secrets, *stored.RememberToken)
	}
	for _, body := range responses {
		for _, secret := range secrets {
			if secret != "" && strings.Contains(body, secret) {
				t.Fatalf("a response holds a secret of the user")
			}
		}
		if strings.Contains(body, `"password"`) || strings.Contains(body, `"remember_token"`) {
			t.Fatal("a response has a password or remember token field")
		}
	}
}
