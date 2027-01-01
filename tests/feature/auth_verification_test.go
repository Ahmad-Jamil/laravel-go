package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// verificationLink logs the user in, has them request a verification email, and returns its link's path and query.
func verificationLink(t *testing.T, client *laraveltest.Client, emails *mailtest.Fake, user models.User) string {
	t.Helper()

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticatedAs(&user)
	client.Post("/email/verification-notification", nil)
	sent := emails.Queued[auth.VerificationEmail]()
	if len(sent) == 0 {
		t.Fatal("no verification email was queued")
	}
	link, err := url.Parse(sent[len(sent)-1].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}

	return link.RequestURI()
}

func TestExpiredVerificationLinkShowsARecoveryPage(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))
	link := verificationLink(t, client, emails, user)

	client.Travel(61 * time.Minute).Get(link).
		AssertStatus(403).
		AssertInertia("auth/VerificationLinkInvalid")

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "email_verified_at": nil})
}

func TestTamperedVerificationLinkShowsTheRecoveryPage(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))
	link := verificationLink(t, client, emails, user)

	last := link[len(link)-1:]
	swap := "0"
	if last == "0" {
		swap = "1"
	}

	client.Get(strings.TrimSuffix(link, last) + swap).
		AssertStatus(403).
		AssertInertia("auth/VerificationLinkInvalid")

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "email_verified_at": nil})
}

func TestVerificationLinkCannotVerifyAnotherUser(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	owner := client.Create(factories.User.State(factories.Unverified))
	other := client.Create(factories.User.State(factories.Unverified))
	link := verificationLink(t, client, emails, owner)

	browser := client.NewBrowser()
	browser.Post("/login", url.Values{"email": {other.Email}, "password": {"password"}}).AssertAuthenticatedAs(&other)
	browser.Get(link).
		AssertStatus(403).
		AssertInertia("auth/VerificationLinkInvalid")

	client.AssertDatabaseHas("users", db.Values{"id": owner.ID, "email_verified_at": nil})
	client.AssertDatabaseHas("users", db.Values{"id": other.ID, "email_verified_at": nil})
}

func TestUsedVerificationLinkDoesNotChangeAnything(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))
	link := verificationLink(t, client, emails, user)

	client.Get(link).AssertRedirect("/")
	verified := storedUser(t, client, user.ID).EmailVerifiedAt
	if verified == nil {
		t.Fatal("the first visit did not verify the email")
	}

	client.Travel(time.Minute).Get(link).AssertRedirect("/")

	if again := storedUser(t, client, user.ID).EmailVerifiedAt; again == nil || !again.Equal(*verified) {
		t.Errorf("email_verified_at = %v after the second visit, want %v", again, verified)
	}
}

func TestResendingFromTheRecoveryPageLeadsToTheVerificationNotice(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))
	link := verificationLink(t, client, emails, user)

	client.Travel(61 * time.Minute).Get(link).AssertInertia("auth/VerificationLinkInvalid")

	client.WithHeader("Referer", link).Post("/email/verification-notification", nil).
		AssertOK().
		AssertInertia("auth/VerifyEmail").
		AssertSee("We've sent you a new verification link.")
}

func TestVerifiedUsersOpeningAnExpiredLinkGoHome(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))
	link := verificationLink(t, client, emails, user)
	client.Get(link).AssertRedirect("/")

	client.Travel(61 * time.Minute).Get(link).AssertRedirect("/")
}
