package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func userSpeaking(t *testing.T, client *laraveltest.Client, code string) models.User {
	t.Helper()

	user := client.Create(factories.User)
	language := client.Create(factories.Language, func(l *models.Language) { l.Code = code })

	profile := models.Profile{UserID: user.ID, LanguageID: &language.ID}
	if err := model.Create(client.Context(), &profile); err != nil {
		t.Fatalf("creating a profile: %v", err)
	}

	return user
}

func TestThePreferredLanguageSetsTheInterfaceLanguage(t *testing.T) {
	client := tests.New(t)
	user := userSpeaking(t, client, "el")

	client.ActingAs(&user).Get("/profile").
		AssertProp("locale", "el").
		AssertProp("dir", "ltr").
		AssertProp("translations.Profile", "Προφίλ")
}

func TestArabicIsRightToLeft(t *testing.T) {
	client := tests.New(t)
	user := userSpeaking(t, client, "ar")

	client.ActingAs(&user).Get("/profile").
		AssertProp("locale", "ar").
		AssertProp("dir", "rtl").
		AssertProp("translations.Profile", "الملف الشخصي")
}

func TestUsersWithoutAPreferredLanguageGetEnglish(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/profile").
		AssertProp("locale", "en").
		AssertProp("dir", "ltr").
		AssertPropMissing("translations.Profile")
}

func TestGuestsGetEnglish(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").
		AssertProp("locale", "en").
		AssertPropMissing("translations.Profile")
}

func TestTheRootViewCarriesTheLanguageAndDirection(t *testing.T) {
	client := tests.New(t)
	user := userSpeaking(t, client, "ar")

	client.ActingAs(&user).Get("/profile").AssertSee(`lang="ar" dir="rtl"`)
}

func TestFlashMessagesUseThePreferredLanguage(t *testing.T) {
	client := tests.New(t)
	user := userSpeaking(t, client, "el")

	client.ActingAs(&user).Put("/profile/password", url.Values{
		"current_password":      {"password"},
		"password":              {"NewSecret123"},
		"password_confirmation": {"NewSecret123"},
	}).AssertSessionHas("status", "Ο κωδικός πρόσβασης ενημερώθηκε.")
}

func TestValidationMessagesUseThePreferredLanguage(t *testing.T) {
	client := tests.New(t)
	user := userSpeaking(t, client, "el")

	client.ActingAs(&user).Put("/profile/password", url.Values{
		"current_password":      {"wrong"},
		"password":              {"NewSecret123"},
		"password_confirmation": {"NewSecret123"},
	}).AssertInvalidMessage("current_password", "Ο κωδικός πρόσβασης είναι λανθασμένος.")
}

func TestChangingTheLanguageTakesEffectOnTheNextPage(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	country := client.Create(factories.Country.State(factories.Supported))
	language := client.Create(factories.Language, func(l *models.Language) { l.Code = "el" })

	form := profileForm(user, country.ID)
	form.Set("language_id", strconv.FormatInt(language.ID, 10))

	client.ActingAs(&user).Post("/profile", form).
		AssertSessionHas("status", "Το προφίλ ενημερώθηκε.").
		AssertProp("locale", "el")
}

func TestRemovingThePictureUsesThePreferredLanguage(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	user := userSpeaking(t, client, "ar")
	country := client.Create(factories.Country.State(factories.Supported))

	profile, err := model.Query[models.Profile]().WhereEq("user_id", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	form := profileForm(user, country.ID)
	form.Set("language_id", strconv.FormatInt(*profile.LanguageID, 10))
	client.ActingAs(&user).Upload("/profile", form, webtest.FakeImage("picture", "me.png", 64, 64))

	client.ActingAs(&user).DeleteJSON("/profile/picture").
		AssertSessionHas("status", "تمت إزالة صورة الملف الشخصي.")
}

// speaks gives an existing user a profile in the language code.
func speaks(t *testing.T, client *laraveltest.Client, user models.User, code string) {
	t.Helper()

	language := client.Create(factories.Language, func(l *models.Language) { l.Code = code })
	if err := model.Create(client.Context(), &models.Profile{UserID: user.ID, LanguageID: &language.ID}); err != nil {
		t.Fatal(err)
	}
}

func TestATakenSlotIsReportedInArabic(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	bookedFor(t, client, vendor, client.Create(factories.User), slotA)
	customer := userSpeaking(t, client, "ar")

	client.ActingAs(&customer).Post(bookURL(vendor), url.Values{"starts_at": {slotA}}).
		AssertInvalidMessage("starts_at", "هذا الوقت لم يعد متاحًا.")
}

func TestVendorErrorsAreTranslated(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	speaks(t, client, owner, "el")

	client.ActingAs(&owner).GetJSON("/vendor/customers/lookup?phone=6912345678").
		AssertInvalidMessage("country_id", "Επιλέξτε τη χώρα του τηλεφώνου.")
	client.ActingAs(&owner).GetJSON("/vendor/calendar?from=2027-03-01&to=2027-05-01").
		AssertInvalidMessage("to", "Το διάστημα πρέπει να είναι από 1 έως 42 ημέρες.")
}
