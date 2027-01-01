package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/tests"
)

func registrationForm(email, password string, countryID int64) url.Values {
	return url.Values{
		"name":                  {"Taylor"},
		"email":                 {email},
		"password":              {password},
		"password_confirmation": {password},
		"country_id":            {strconv.FormatInt(countryID, 10)},
	}
}

func TestUsersCanRegister(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	country := client.Create(factories.Country.State(factories.Supported))

	client.Post("/register", registrationForm("Taylor@Example.com", "Secret123", country.ID)).
		AssertRedirect("/email/verify").
		AssertAuthenticated()

	client.AssertDatabaseHas("users", db.Values{"email": "taylor@example.com", "country_id": country.ID})
	client.AssertDatabaseMissing("users", db.Values{"password": "Secret123"})
	if got := len(emails.QueuedEmails()); got != 1 {
		t.Fatalf("queued %d emails, want 1", got)
	}
}

func TestRegistrationRejectsWeakPasswords(t *testing.T) {
	client := tests.New(t)
	country := client.Create(factories.Country.State(factories.Supported))

	for _, password := range []string{"short1A", "alllowercase1", "NoNumbersHere"} {
		client.NewBrowser().
			Post("/register", registrationForm("a@example.com", password, country.ID)).
			AssertInvalid("password").
			AssertGuest()
	}
}

func TestRegistrationRejectsUnknownCountry(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", registrationForm("a@example.com", "Secret123", 999999)).
		AssertInvalid("country_id").
		AssertGuest()
}

func TestRegistrationRejectsExistingEmails(t *testing.T) {
	client := tests.New(t)
	country := client.Create(factories.Country.State(factories.Supported))
	existing := client.Create(factories.User)

	client.NewBrowser().
		Post("/register", registrationForm(existing.Email, "Secret123", country.ID)).
		AssertInvalid("email").
		AssertGuest()

	client.AssertDatabaseCount("users", 1)
}

func TestRegistrationIsThrottled(t *testing.T) {
	client := tests.New(t)

	for range 10 {
		client.Post("/register", url.Values{})
	}

	client.Post("/register", url.Values{}).AssertStatus(429)
}

func TestUsersCanLogIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/").
		AssertAuthenticatedAs(&user)

	client.AssertDatabaseHas("user_last_login", db.Values{"user_id": user.ID})
}

func TestLoginRemembersUsersOnRequest(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.WithoutRedirects().Post("/login", url.Values{"email": {user.Email}, "password": {"password"}, "remember": {"true"}}).
		AssertAuthenticatedAs(&user).
		AssertCookiePresent("remember_web")
}

func TestLoginDoesNotRememberUsersByDefault(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.WithoutRedirects().Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertAuthenticatedAs(&user).
		AssertCookieMissing("remember_web")
}

func TestUnverifiedUsersAreSentToVerification(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Unverified))

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/email/verify")
}

func TestLoginFailsWithWrongPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong"}}).
		AssertInvalid("email").
		AssertGuest()
}

func TestLoginIsThrottledPerEmail(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for range 5 {
		client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong"}})
	}

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertInvalid("email").
		AssertGuest()
}

func TestUsersCanLogOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/logout", nil).
		AssertRedirect("/login").
		AssertGuest()
}

func TestUnverifiedUsersCanResendTheVerificationLink(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).Post("/email/verification-notification", nil).
		AssertSessionPresent("status")

	if got := len(emails.QueuedEmails()); got != 1 {
		t.Fatalf("queued %d emails, want 1", got)
	}
}

func TestGuestsCanVerifyEmailByLoggingInAfterOpeningTheLink(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).Post("/email/verification-notification", nil)
	sent := emails.Queued[auth.VerificationEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d verification emails, want 1", len(sent))
	}
	link, _ := url.Parse(sent[0].Mailable.URL)
	client.Post("/logout", nil).AssertGuest()

	client.Get(link.RequestURI()).AssertRedirect("/login")

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect(link.RequestURI())

	client.Get(link.RequestURI()).AssertRedirect("/")
	client.AssertDatabaseMissing("users", db.Values{"id": user.ID, "email_verified_at": nil})
}
