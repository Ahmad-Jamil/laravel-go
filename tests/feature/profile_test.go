package feature_test

import (
	"net/url"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

func profileForm(user models.User, countryID int64) url.Values {
	return url.Values{
		"name":       {"Taylor"},
		"email":      {user.Email},
		"country_id": {strconv.FormatInt(countryID, 10)},
	}
}

func TestGuestsCannotSeeTheProfile(t *testing.T) {
	client := tests.New(t)

	client.Get("/profile").AssertRedirect("/login")
}

func TestUnverifiedUsersCannotSeeTheProfile(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).Get("/profile").AssertRedirect("/email/verify")
}

func TestUsersSeeTheirProfile(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/profile").
		AssertOK().
		AssertInertia("profile/Edit").
		AssertProp("user.email", user.Email).
		AssertPropMissing("user.password")
}

func TestUsersCanSetTheirProfile(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	country := client.Create(factories.Country.State(factories.Supported))
	language := client.Create(factories.Language)

	form := profileForm(user, country.ID)
	form.Set("name", "Taylor Otwell")
	form.Set("phone", "5551234567")
	form.Set("street", "1 Main St")
	form.Set("area", "Downtown")
	form.Set("city", "Athens")
	form.Set("postal_code", "10431")
	form.Set("language_id", strconv.FormatInt(language.ID, 10))

	client.ActingAs(&user).Post("/profile", form).AssertRedirect("/profile")

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "name": "Taylor Otwell", "country_id": country.ID})
	client.AssertDatabaseHas("profiles", db.Values{
		"user_id":     user.ID,
		"phone":       "5551234567",
		"street":      "1 Main St",
		"area":        "Downtown",
		"city":        "Athens",
		"postal_code": "10431",
		"language_id": language.ID,
	})
}

func TestUsersCanUpdateAndClearTheirProfile(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	country := client.Create(factories.Country.State(factories.Supported))

	form := profileForm(user, country.ID)
	form.Set("city", "Athens")
	client.ActingAs(&user).Post("/profile", form).AssertRedirect("/profile")

	form.Set("city", "")
	client.ActingAs(&user).Post("/profile", form).AssertRedirect("/profile")

	client.AssertDatabaseCount("profiles", 1)
	client.AssertDatabaseHas("profiles", db.Values{"user_id": user.ID, "city": nil})
}

func TestChangingTheEmailRequiresTheCurrentPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	country := client.Create(factories.Country.State(factories.Supported))

	form := profileForm(user, country.ID)
	form.Set("email", "new@example.com")

	client.ActingAs(&user).Post("/profile", form).AssertInvalid("current_password")

	form.Set("current_password", "not-the-password")
	client.ActingAs(&user).Post("/profile", form).AssertInvalid("current_password")

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "email": user.Email})
}

func TestChangingTheEmailRequiresVerificationAgain(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	country := client.Create(factories.Country.State(factories.Supported))

	form := profileForm(user, country.ID)
	form.Set("email", "New@Example.com")
	form.Set("current_password", "password")

	client.ActingAs(&user).Post("/profile", form).AssertRedirect("/email/verify")

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "email": "new@example.com", "email_verified_at": nil})
	sent := emails.Queued[auth.VerificationEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d verification emails, want 1", len(sent))
	}

	reloaded, err := model.Query[models.User]().WhereEq("id", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&reloaded).Get("/profile").AssertRedirect("/email/verify")
}

func TestChangingTheEmailTellsTheOldAddress(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	country := client.Create(factories.Country.State(factories.Supported))

	form := profileForm(user, country.ID)
	form.Set("email", "new@example.com")
	form.Set("current_password", "password")
	client.ActingAs(&user).Post("/profile", form).AssertRedirect("/email/verify")

	if got := len(emails.Queued[mails.EmailChanged]()); got != 1 {
		t.Fatalf("queued %d email-changed notices, want 1", got)
	}
	emails.AssertQueued(func(m mails.EmailChanged, email mail.QueuedEmail) bool {
		return email.HasTo(user.Email) && !email.HasTo("new@example.com") && m.NewEmail == "new@example.com"
	})
}

func TestChangingOnlyTheEmailCaseNeedsNoPassword(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	country := client.Create(factories.Country.State(factories.Supported))

	form := profileForm(user, country.ID)
	form.Set("email", strings.ToUpper(user.Email))
	client.ActingAs(&user).Post("/profile", form).AssertRedirect("/profile")

	if got := len(emails.Queued[mails.EmailChanged]()); got != 0 {
		t.Fatalf("queued %d email-changed notices, want 0", got)
	}
}

func TestKeepingTheEmailKeepsTheUserVerified(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	country := client.Create(factories.Country.State(factories.Supported))

	client.ActingAs(&user).Post("/profile", profileForm(user, country.ID)).AssertRedirect("/profile")

	client.AssertDatabaseMissing("users", db.Values{"id": user.ID, "email_verified_at": nil})
	if got := len(emails.QueuedEmails()); got != 0 {
		t.Fatalf("queued %d emails, want 0", got)
	}
}

func TestProfileRejectsInvalidInput(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	country := client.Create(factories.Country.State(factories.Supported))

	cases := map[string]struct {
		field string
		value string
	}{
		"email taken":      {"email", other.Email},
		"bad email":        {"email", "nope"},
		"empty name":       {"name", ""},
		"unknown country":  {"country_id", "999999"},
		"unknown language": {"language_id", "999999"},
		"prefix in phone":  {"phone", "+305551234567"},
		"short phone":      {"phone", "12"},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			form := profileForm(user, country.ID)
			form.Set(c.field, c.value)

			client.NewBrowser().ActingAs(&user).Post("/profile", form).AssertInvalid(c.field)
		})
	}
}

func TestUsersCanUploadAndReplaceTheirPicture(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	user := client.Create(factories.User)
	country := client.Create(factories.Country.State(factories.Supported))

	form := profileForm(user, country.ID)
	client.ActingAs(&user).
		Upload("/profile", form, webtest.FakeImage("picture", "me.png", 64, 64)).
		AssertRedirect("/profile")

	first := storedPicture(t, client, user.ID)
	client.Disk("public").AssertExists(first)

	client.ActingAs(&user).
		Upload("/profile", form, webtest.FakeImage("picture", "me2.png", 64, 64)).
		AssertRedirect("/profile")

	second := storedPicture(t, client, user.ID)
	if first == second {
		t.Fatal("picture path did not change")
	}
	client.Disk("public").AssertExists(second)
	client.Disk("public").AssertMissing(first)
}

func TestSavingWithoutAPictureKeepsTheCurrentOne(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	user := client.Create(factories.User)
	country := client.Create(factories.Country.State(factories.Supported))

	form := profileForm(user, country.ID)
	client.ActingAs(&user).Upload("/profile", form, webtest.FakeImage("picture", "me.png", 64, 64))
	path := storedPicture(t, client, user.ID)

	client.ActingAs(&user).Post("/profile", form).AssertRedirect("/profile")

	client.Disk("public").AssertExists(path)
	client.AssertDatabaseHas("profiles", db.Values{"user_id": user.ID, "picture_path": path})
}

func TestProfilePictureMustBeAnImage(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	user := client.Create(factories.User)
	country := client.Create(factories.Country.State(factories.Supported))

	client.ActingAs(&user).
		Upload("/profile", profileForm(user, country.ID), webtest.FakeFile("picture", "me.pdf", 10)).
		AssertInvalid("picture")
}

func TestProfilePictureCannotBeAnSVG(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	user := client.Create(factories.User)
	country := client.Create(factories.Country.State(factories.Supported))
	svg := webtest.File{Field: "picture", Name: "me.png", Content: []byte(`<svg xmlns="http://www.w3.org/2000/svg" onload="alert(1)"></svg>`)}

	client.ActingAs(&user).Upload("/profile", profileForm(user, country.ID), svg).AssertInvalid("picture")
}

func storedPicture(t *testing.T, client *laraveltest.Client, userID int64) string {
	t.Helper()

	profile, err := model.Query[models.Profile]().WhereEq("user_id", userID).First(client.Context())
	if err != nil || profile.PicturePath == nil {
		t.Fatalf("no stored picture: %v", err)
	}

	return *profile.PicturePath
}

func TestUsersCanChangeTheirPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Put("/profile/password", url.Values{
		"current_password":      {"password"},
		"password":              {"NewSecret123"},
		"password_confirmation": {"NewSecret123"},
	}).AssertRedirect("/profile")

	client.NewBrowser().Post("/login", url.Values{"email": {user.Email}, "password": {"NewSecret123"}}).
		AssertAuthenticatedAs(&user)
}

func TestPasswordChangeRequiresTheCurrentPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Put("/profile/password", url.Values{
		"current_password":      {"wrong"},
		"password":              {"NewSecret123"},
		"password_confirmation": {"NewSecret123"},
	}).AssertInvalid("current_password")
}

func TestPasswordChangeRejectsWeakPasswords(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Put("/profile/password", url.Values{
		"current_password":      {"password"},
		"password":              {"weak"},
		"password_confirmation": {"weak"},
	}).AssertInvalid("password")
}

func TestNavigationAccountIsSharedOnlyWithSignedInUsers(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	user := client.Create(factories.User)
	country := client.Create(factories.Country.State(factories.Supported))

	client.Get("/login").AssertProp("auth", nil)

	client.ActingAs(&user).Get("/").
		AssertProp("auth.name", user.Name).
		AssertProp("auth.email", user.Email).
		AssertProp("auth.picture_url", nil)

	client.ActingAs(&user).
		Upload("/profile", profileForm(user, country.ID), webtest.FakeImage("picture", "me.png", 64, 64))
	path := storedPicture(t, client, user.ID)

	client.ActingAs(&user).Get("/").AssertInertiaMatches(func(props *webtest.JSON) {
		props.Where("auth.picture_url", func(value any) bool {
			url, _ := value.(string)
			return strings.HasSuffix(url, path)
		})
	})
}

func TestUsersCanRemoveTheirPicture(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	user := client.Create(factories.User)
	country := client.Create(factories.Country.State(factories.Supported))

	client.ActingAs(&user).
		Upload("/profile", profileForm(user, country.ID), webtest.FakeImage("picture", "me.png", 64, 64))
	path := storedPicture(t, client, user.ID)

	client.ActingAs(&user).DeleteJSON("/profile/picture").AssertRedirect("/profile")

	client.AssertDatabaseHas("profiles", db.Values{"user_id": user.ID, "picture_path": nil})
	client.Disk("public").AssertMissing(path)
}

func TestRemovingAPictureKeepsTheRestOfTheProfile(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	user := client.Create(factories.User)
	country := client.Create(factories.Country.State(factories.Supported))

	form := profileForm(user, country.ID)
	form.Set("city", "Nicosia")
	client.ActingAs(&user).Upload("/profile", form, webtest.FakeImage("picture", "me.png", 64, 64))

	client.ActingAs(&user).DeleteJSON("/profile/picture")

	client.AssertDatabaseHas("profiles", db.Values{"user_id": user.ID, "city": "Nicosia"})
}

func TestRemovingAPictureWithoutOneIsHarmless(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).DeleteJSON("/profile/picture").AssertRedirect("/profile")
}

func TestGuestsCannotRemoveAPicture(t *testing.T) {
	client := tests.New(t)

	client.DeleteJSON("/profile/picture").AssertUnauthorized()
}

func TestAFailedOldPictureRemovalStillSavesTheProfile(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	user := client.Create(factories.User)
	country := client.Create(factories.Country.State(factories.Supported))
	// The old picture's path is a folder that holds a file, which the disk cannot delete as a file.
	broken := "profile-pictures/old.png"
	if err := storage.Use("public").Put(client.Context(), broken+"/inside.png", []byte("x")); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.Profile{UserID: user.ID, PicturePath: &broken}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).
		Upload("/profile", profileForm(user, country.ID), webtest.FakeImage("picture", "me.png", 64, 64)).
		AssertRedirect("/profile")

	client.Disk("public").AssertExists(storedPicture(t, client, user.ID))
}
