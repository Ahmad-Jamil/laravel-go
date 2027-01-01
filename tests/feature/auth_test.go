package feature_test

import (
	"net/url"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

const validPassword = "Secret#123"

func registrationForm(email, password string, countryID int64) url.Values {
	return url.Values{
		"name":                  {"Taylor"},
		"email":                 {email},
		"password":              {password},
		"password_confirmation": {password},
		"country_id":            {strconv.FormatInt(countryID, 10)},
		"terms":                 {"1"},
	}
}

func TestUsersCanRegister(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	country := client.Create(factories.Country.State(factories.Supported))

	client.Post("/register", registrationForm("Taylor@Example.com", validPassword, country.ID)).
		AssertRedirect("/email/verify").
		AssertAuthenticated()

	client.AssertDatabaseHas("users", db.Values{"email": "taylor@example.com", "country_id": country.ID})
	client.AssertDatabaseMissing("users", db.Values{"password": validPassword})
	if got := len(emails.QueuedEmails()); got != 1 {
		t.Fatalf("queued %d emails, want 1", got)
	}
}

func TestRegistrationRejectsWeakPasswords(t *testing.T) {
	client := tests.New(t)
	country := client.Create(factories.Country.State(factories.Supported))

	for _, password := range []string{"short1A", "alllowercase1", "NoNumbersHere", "NoSymbols123", "Secret#123"} {
		client.NewBrowser().
			Post("/register", registrationForm("secret@example.com", password, country.ID)).
			AssertInvalid("password").
			AssertGuest()
	}
}

func TestRegistrationRejectsPasswordsContainingNameOrEmail(t *testing.T) {
	client := tests.New(t)
	country := client.Create(factories.Country.State(factories.Supported))

	for _, c := range []struct{ name, email, password string }{
		{"Taylor Otwell", "taylor@example.com", "Taylor#1234"},
		{"Taylor Otwell", "a@example.com", "XOTWELL#1234"},
		{"Taylor Otwell", "shane.smith@example.com", "Smith!Pass1"},
		{"Taylor Otwell", "jsmith2020@example.com", "Jsmith#99!"},
		{"Taylor Otwell", "taylor2020@example.com", "Secret#2020"},
	} {
		form := registrationForm(c.email, c.password, country.ID)
		form.Set("name", c.name)

		client.NewBrowser().
			Post("/register", form).
			AssertInvalid("password").
			AssertGuest()
	}
}

func TestRegistrationIgnoresShortNameAndEmailParts(t *testing.T) {
	client := tests.New(t)
	country := client.Create(factories.Country.State(factories.Supported))

	form := registrationForm("a@example.com", validPassword, country.ID)
	form.Set("name", "Jo Li")

	client.Post("/register", form).AssertRedirect("/email/verify")
}

func TestRegistrationRequiresAcceptingTheTerms(t *testing.T) {
	client := tests.New(t)
	country := client.Create(factories.Country.State(factories.Supported))

	for _, terms := range []string{"", "0", "false"} {
		form := registrationForm("a@example.com", validPassword, country.ID)
		if terms == "" {
			form.Del("terms")
		} else {
			form.Set("terms", terms)
		}

		client.NewBrowser().
			Post("/register", form).
			AssertInvalid("terms").
			AssertGuest()
	}

	client.AssertDatabaseCount("users", 0)
}

func TestRegistrationValidatesNames(t *testing.T) {
	client := tests.New(t)
	country := client.Create(factories.Country.State(factories.Supported))

	for i, name := range []string{"Zoë O'Brien-Smith", "李雷", "Madonna", "Jean\u2011Luc Picard"} {
		form := registrationForm("person"+strconv.Itoa(i)+"@example.com", validPassword, country.ID)
		form.Set("name", name)

		client.NewBrowser().Post("/register", form).AssertRedirect("/email/verify")
	}

	for _, name := range []string{"12345", "!!!", "   ", "John 3rd"} {
		form := registrationForm("someone@example.com", validPassword, country.ID)
		form.Set("name", name)

		client.NewBrowser().Post("/register", form).AssertInvalid("name")
	}
}

func TestRegistrationReportsPasswordMismatchOnThePasswordField(t *testing.T) {
	client := tests.New(t)
	country := client.Create(factories.Country.State(factories.Supported))

	form := registrationForm("a@example.com", validPassword, country.ID)
	form.Set("password_confirmation", "Different#123")

	client.Post("/register", form).
		AssertInvalid("password").
		AssertGuest()
}

func TestRegistrationRejectsUnknownCountry(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", registrationForm("a@example.com", validPassword, 999999)).
		AssertInvalid("country_id").
		AssertGuest()
}

func TestRegistrationRejectsExistingEmails(t *testing.T) {
	client := tests.New(t)
	country := client.Create(factories.Country.State(factories.Supported))
	existing := client.Create(factories.User)

	client.NewBrowser().
		Post("/register", registrationForm(existing.Email, validPassword, country.ID)).
		AssertInvalid("email").
		AssertGuest()

	client.AssertDatabaseCount("users", 1)
}

func TestRegistrationTellsSuspendedUsersTheirAccountIsSuspended(t *testing.T) {
	client := tests.New(t)
	country := client.Create(factories.Country.State(factories.Supported))
	user := client.Create(factories.User)
	suspend(t, client, admin(client), user)
	before := storedUser(t, client, user.ID)

	client.NewBrowser().
		Post("/register", registrationForm(" "+strings.ToUpper(user.Email)+" ", validPassword, country.ID)).
		AssertInvalidMessage("email", models.SuspendedMessage).
		AssertDontSee("has already been taken").
		AssertGuest()

	client.AssertDatabaseCount("users", 1)
	after := storedUser(t, client, user.ID)
	if after.SuspendedAt == nil || !after.SuspendedAt.Equal(*before.SuspendedAt) || !after.EmailVerifiedAt.Equal(*before.EmailVerifiedAt) {
		t.Errorf("suspended user changed: before %+v, after %+v", before, after)
	}
}

func TestRegistrationDoesNotRevealBlockedAccounts(t *testing.T) {
	client := tests.New(t)
	country := client.Create(factories.Country.State(factories.Supported))
	blocked := blockedUser(t, client)
	existing := client.Create(factories.User)
	const taken = "The email has already been taken."

	client.NewBrowser().
		Post("/register", registrationForm(existing.Email, validPassword, country.ID)).
		AssertInvalidMessage("email", taken)

	client.NewBrowser().
		Post("/register", registrationForm(blocked.Email, validPassword, country.ID)).
		AssertInvalidMessage("email", taken).
		AssertDontSee(models.BlockedMessage).
		AssertGuest()

	client.AssertDatabaseCount("users", 2)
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

func TestVerificationResendIsThrottled(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}})

	for range 6 {
		client.Post("/email/verification-notification", nil).AssertSessionPresent("status")
	}

	client.Post("/email/verification-notification", nil).AssertStatus(429)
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
