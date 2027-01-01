package feature_test

import (
	"html"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

// vendorFixtures are the reference rows a vendor form refers to.
type vendorFixtures struct {
	category models.Category
	country  models.Country
	language models.Language
}

func newVendorFixtures(client *laraveltest.Client) vendorFixtures {
	return vendorFixtures{
		category: client.Create(factories.Category),
		country:  client.Create(factories.Country),
		language: client.Create(factories.Language),
	}
}

// newSupportedVendorFixtures is for tests that post the vendor form, which only accepts supported countries.
func newSupportedVendorFixtures(client *laraveltest.Client) vendorFixtures {
	fx := newVendorFixtures(client)
	fx.country = client.Create(factories.Country.State(factories.Supported))

	return fx
}

func (f vendorFixtures) form(email string) url.Values {
	return url.Values{
		"name":           {"Acme Plumbing"},
		"type":           {"company"},
		"category_id":    {strconv.FormatInt(f.category.ID, 10)},
		"country_id":     {strconv.FormatInt(f.country.ID, 10)},
		"email":          {email},
		"phone":          {"5551234567"},
		"language_ids[]": {strconv.FormatInt(f.language.ID, 10)},
	}
}

func findVendor(t *testing.T, client *laraveltest.Client, userID int64) models.Vendor {
	t.Helper()

	vendor, err := model.Query[models.Vendor]().WhereEq("user_id", userID).First(client.Context())
	if err != nil {
		t.Fatalf("vendor not found: %v", err)
	}

	return vendor
}

var linkPattern = regexp.MustCompile(`https?://\S+/vendor/verify/\S+`)

func vendorLink(t *testing.T, emails *mailtest.Fake) *url.URL {
	t.Helper()

	queued := emails.QueuedEmails()
	if len(queued) == 0 {
		t.Fatal("no email was queued")
	}

	link, err := url.Parse(linkPattern.FindString(queued[len(queued)-1].Text))
	if err != nil || link.Path == "" {
		t.Fatalf("no link in email %q", queued[len(queued)-1].Text)
	}

	return link
}

func TestGuestsAndUnverifiedUsersCannotUseVendors(t *testing.T) {
	client := tests.New(t)
	unverified := client.Create(factories.User.State(factories.Unverified))

	client.Get("/vendor").AssertRedirect("/login")
	client.ActingAs(&unverified).Get("/vendor").AssertRedirect("/email/verify")
}

func TestUsersWithoutAVendorSeeTheCreateButton(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/vendor").
		AssertOK().
		AssertInertia("vendor/Show").
		AssertProp("vendor", nil)
	client.ActingAs(&user).Get("/vendor/create").AssertOK().AssertInertia("vendor/Create")
	client.ActingAs(&user).Get("/vendor/edit").AssertRedirect("/vendor/create")
}

func TestUsersCanRegisterAVendor(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	fx := newSupportedVendorFixtures(client)

	form := fx.form("Biz@Example.com")
	form.Set("street", "1 Main St")
	form.Set("sin", "123456789")

	client.ActingAs(&user).
		Upload("/vendor", form, webtest.FakeImage("logo", "logo.png", 64, 64)).
		AssertRedirect("/vendor")

	vendor := findVendor(t, client, user.ID)
	if vendor.Status != models.VendorStatusPending || vendor.EmailVerifiedAt != nil {
		t.Fatalf("new vendor is %q verified=%v, want pending and unverified", vendor.Status, vendor.EmailVerifiedAt)
	}
	client.AssertDatabaseHas("vendors", db.Values{"id": vendor.ID, "email": "biz@example.com", "street": "1 Main St"})
	client.AssertDatabaseHas("vendor_language", db.Values{"vendor_id": vendor.ID, "language_id": fx.language.ID})
	client.Disk("public").AssertExists(*vendor.LogoPath)

	// The SIN is stored encrypted, and the page never receives it.
	client.AssertDatabaseMissing("vendors", db.Values{"id": vendor.ID, "sin": "123456789"})
	if vendor.SIN == nil || vendor.SIN.Value != "123456789" {
		t.Fatal("SIN did not round-trip through encryption")
	}
	client.ActingAs(&user).Get("/vendor/edit").
		AssertOK().
		AssertProp("sin_masked", "•••••6789")

	if got := len(emails.QueuedEmails()); got != 1 {
		t.Fatalf("queued %d emails, want 1", got)
	}
	if !emails.QueuedEmails()[0].HasTo("biz@example.com") {
		t.Fatal("verification email was not sent to the business email")
	}
}

func TestUsersCannotRegisterASecondVendor(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	fx := newSupportedVendorFixtures(client)

	client.ActingAs(&user).Post("/vendor", fx.form("one@example.com")).AssertRedirect("/vendor")
	client.ActingAs(&user).Post("/vendor", fx.form("two@example.com")).AssertRedirect("/vendor")

	client.AssertDatabaseCount("vendors", 1)
	client.ActingAs(&user).Get("/vendor/create").AssertRedirect("/vendor")
}

func TestVendorRegistrationRejectsInvalidInput(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	fx := newSupportedVendorFixtures(client)
	client.ActingAs(&other).Post("/vendor", fx.form("taken@example.com")).AssertRedirect("/vendor")

	cases := map[string]struct{ field, value, invalid string }{
		"empty name":       {"name", "", "name"},
		"bad type":         {"type", "agency", "type"},
		"unknown category": {"category_id", "999999", "category_id"},
		"unknown country":  {"country_id", "999999", "country_id"},
		"email taken":      {"email", "taken@example.com", "email"},
		"bad email":        {"email", "nope", "email"},
		"phone prefix":     {"phone", "+305551234567", "phone"},
		"no phone":         {"phone", "", "phone"},
		"unknown language": {"language_ids[]", "999999", "language_ids.0"},
		"blank language":   {"language_ids[]", "", "language_ids.0"},
		"long sin":         {"sin", "123456789012345678901", "sin"},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			form := fx.form("biz@example.com")
			form.Set(c.field, c.value)

			client.NewBrowser().ActingAs(&user).Post("/vendor", form).AssertInvalid(c.invalid)
		})
	}

	t.Run("no languages", func(t *testing.T) {
		form := fx.form("biz@example.com")
		form.Del("language_ids[]")

		client.NewBrowser().ActingAs(&user).Post("/vendor", form).AssertInvalid("language_ids")
	})

	client.AssertDatabaseCount("vendors", 1)
}

func TestVerifyingTheBusinessEmailActivatesTheVendor(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	fx := newSupportedVendorFixtures(client)
	client.ActingAs(&user).Post("/vendor", fx.form("biz@example.com"))
	link := vendorLink(t, emails)

	// A guest is sent to login first.
	client.Get(link.RequestURI()).AssertRedirect("/login")

	client.ActingAs(&user).Get(link.RequestURI()).AssertRedirect("/vendor")

	vendor := findVendor(t, client, user.ID)
	if vendor.Status != models.VendorStatusActive || vendor.EmailVerifiedAt == nil {
		t.Fatalf("vendor is %q verified=%v, want active and verified", vendor.Status, vendor.EmailVerifiedAt)
	}

	// Opening the link again changes nothing.
	client.ActingAs(&user).Get(link.RequestURI()).AssertRedirect("/vendor")
}

func TestVendorVerificationLinksAreBoundToTheOwnerAndTheEmail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	owner := client.Create(factories.User)
	stranger := client.Create(factories.User)
	fx := newSupportedVendorFixtures(client)
	client.ActingAs(&owner).Post("/vendor", fx.form("biz@example.com"))
	link := vendorLink(t, emails)

	client.ActingAs(&stranger).Get(link.RequestURI()).AssertForbidden()

	tampered := *link
	query := tampered.Query()
	query.Set("signature", "nope")
	tampered.RawQuery = query.Encode()
	client.ActingAs(&owner).Get(tampered.RequestURI()).AssertForbidden()

	client.AssertDatabaseHas("vendors", db.Values{"user_id": owner.ID, "email_verified_at": nil, "status": "pending"})
}

func TestUsersCanResendTheVendorVerificationEmail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	fx := newSupportedVendorFixtures(client)
	client.ActingAs(&user).Post("/vendor", fx.form("biz@example.com"))

	client.ActingAs(&user).Post("/vendor/verification-notification", nil).AssertRedirect("/vendor")

	if got := len(emails.QueuedEmails()); got != 2 {
		t.Fatalf("queued %d emails, want 2", got)
	}
}

func TestUsersCanUpdateTheirVendor(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	fx := newSupportedVendorFixtures(client)
	spoken := client.Create(factories.Language)

	client.ActingAs(&user).
		Upload("/vendor", withSIN(fx.form("biz@example.com"), "123456789"), webtest.FakeImage("logo", "a.png", 64, 64))
	verifyVendor(t, client, emails, &user)
	first := findVendor(t, client, user.ID)

	form := fx.form("biz@example.com")
	form.Set("name", "Acme Electric")
	form.Add("language_ids[]", strconv.FormatInt(spoken.ID, 10))
	client.ActingAs(&user).
		Upload("/vendor/update", form, webtest.FakeImage("logo", "b.png", 64, 64)).
		AssertRedirect("/vendor")

	vendor := findVendor(t, client, user.ID)
	if vendor.Name != "Acme Electric" || vendor.Status != models.VendorStatusActive {
		t.Fatalf("vendor is %q %q, want updated and still active", vendor.Name, vendor.Status)
	}
	client.AssertDatabaseCount("vendor_language", 2)

	// Same email keeps verification, an empty SIN keeps the stored one, and the logo is replaced.
	if vendor.EmailVerifiedAt == nil || vendor.SIN == nil || vendor.SIN.Value != "123456789" {
		t.Fatal("update lost the verification or the SIN")
	}
	client.Disk("public").AssertMissing(*first.LogoPath)
	client.Disk("public").AssertExists(*vendor.LogoPath)
	if got := len(emails.QueuedEmails()); got != 1 {
		t.Fatalf("queued %d emails, want only the original 1", got)
	}
}

func TestChangingTheBusinessEmailDeactivatesTheVendorUntilVerified(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	fx := newSupportedVendorFixtures(client)
	client.ActingAs(&user).Post("/vendor", fx.form("old@example.com"))
	oldLink := vendorLink(t, emails)
	verifyVendor(t, client, emails, &user)

	client.ActingAs(&user).Post("/vendor/update", fx.form("new@example.com")).AssertRedirect("/vendor")

	vendor := findVendor(t, client, user.ID)
	if vendor.Status != models.VendorStatusPending || vendor.EmailVerifiedAt != nil {
		t.Fatalf("vendor is %q verified=%v, want pending and unverified", vendor.Status, vendor.EmailVerifiedAt)
	}

	// The link for the old address is dead, the new one works.
	client.ActingAs(&user).Get(oldLink.RequestURI()).AssertForbidden()
	client.ActingAs(&user).Get(vendorLink(t, emails).RequestURI()).AssertRedirect("/vendor")
	if findVendor(t, client, user.ID).Status != models.VendorStatusActive {
		t.Fatal("new email did not reactivate the vendor")
	}
}

func TestVerifyingNeverReenablesADisabledVendor(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	fx := newSupportedVendorFixtures(client)
	client.ActingAs(&user).Post("/vendor", fx.form("biz@example.com"))
	link := vendorLink(t, emails)

	vendor := findVendor(t, client, user.ID)
	if err := model.Update(client.Context(), &vendor, db.Values{"status": models.VendorStatusDisabled}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Get(link.RequestURI()).AssertRedirect("/vendor")

	if got := findVendor(t, client, user.ID); got.Status != models.VendorStatusDisabled || got.EmailVerifiedAt == nil {
		t.Fatalf("vendor is %q verified=%v, want disabled but verified", got.Status, got.EmailVerifiedAt)
	}
}

func TestUsersCanClearTheirSIN(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	fx := newSupportedVendorFixtures(client)
	client.ActingAs(&user).Post("/vendor", withSIN(fx.form("biz@example.com"), "123456789"))

	form := fx.form("biz@example.com")
	form.Set("clear_sin", "1")
	client.ActingAs(&user).Post("/vendor/update", form).AssertRedirect("/vendor")

	client.AssertDatabaseHas("vendors", db.Values{"user_id": user.ID, "sin": nil})
}

func TestUsersCannotChangeTheirVendorStatus(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	fx := newSupportedVendorFixtures(client)

	form := fx.form("biz@example.com")
	form.Set("status", "active")
	form.Set("email_verified_at", "2026-01-01")
	form.Set("user_id", "999")
	client.ActingAs(&user).Post("/vendor", form).AssertRedirect("/vendor")

	client.AssertDatabaseHas("vendors", db.Values{"user_id": user.ID, "status": "pending", "email_verified_at": nil})
}

func withSIN(form url.Values, sin string) url.Values {
	form.Set("sin", sin)

	return form
}

// verifyVendor opens the latest verification link as the vendor's owner.
func verifyVendor(t *testing.T, client *laraveltest.Client, emails *mailtest.Fake, user *models.User) {
	t.Helper()

	client.ActingAs(user).Get(vendorLink(t, emails).RequestURI()).AssertRedirect("/vendor")
}

func TestVendorsCanDescribeThemselvesAndListServices(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	fx := newSupportedVendorFixtures(client)

	form := fx.form("biz@example.com")
	form.Set("description", "Family run since 1998.")
	form.Add("services[]", "Boiler repair")
	form.Add("services[]", "Leak detection")

	client.ActingAs(&user).Post("/vendor", form).AssertRedirect("/vendor")

	vendor := findVendor(t, client, user.ID)
	client.AssertDatabaseHas("vendors", db.Values{"id": vendor.ID, "description": "Family run since 1998."})
	client.AssertDatabaseHas("vendor_services", db.Values{"vendor_id": vendor.ID, "name": "Boiler repair"})
	client.AssertDatabaseHas("vendor_services", db.Values{"vendor_id": vendor.ID, "name": "Leak detection"})

	client.ActingAs(&user).Get("/vendor").
		AssertProp("vendor.description", "Family run since 1998.").
		AssertPropCount("vendor.services", 2)
}

func TestUpdatingAVendorReplacesItsServices(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	fx := newSupportedVendorFixtures(client)

	form := fx.form("biz@example.com")
	form.Add("services[]", "Boiler repair")
	form.Add("services[]", "Leak detection")
	client.ActingAs(&user).Post("/vendor", form)

	update := fx.form("biz@example.com")
	update.Add("services[]", "Leak detection")
	update.Add("services[]", "Drain cleaning")
	client.ActingAs(&user).Post("/vendor/update", update).AssertRedirect("/vendor")

	vendor := findVendor(t, client, user.ID)
	client.AssertDatabaseCount("vendor_services", 2)
	client.AssertDatabaseMissing("vendor_services", db.Values{"vendor_id": vendor.ID, "name": "Boiler repair"})
	client.AssertDatabaseHas("vendor_services", db.Values{"vendor_id": vendor.ID, "name": "Drain cleaning"})

	client.ActingAs(&user).Post("/vendor/update", fx.form("biz@example.com"))
	client.AssertDatabaseCount("vendor_services", 0)
}

func TestVendorDescriptionAndServicesAreValidated(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	fx := newSupportedVendorFixtures(client)

	t.Run("long description", func(t *testing.T) {
		form := fx.form("biz@example.com")
		form.Set("description", strings.Repeat("a", 2001))

		client.NewBrowser().ActingAs(&user).Post("/vendor", form).AssertInvalid("description")
	})

	t.Run("blank service", func(t *testing.T) {
		form := fx.form("biz@example.com")
		form.Add("services[]", "")

		client.NewBrowser().ActingAs(&user).Post("/vendor", form).AssertInvalid("services.0")
	})

	t.Run("long service", func(t *testing.T) {
		form := fx.form("biz@example.com")
		form.Add("services[]", strings.Repeat("a", 101))

		client.NewBrowser().ActingAs(&user).Post("/vendor", form).AssertInvalid("services.0")
	})

	t.Run("too many services", func(t *testing.T) {
		form := fx.form("biz@example.com")
		for i := range 21 {
			form.Add("services[]", "Service "+strconv.Itoa(i))
		}

		client.NewBrowser().ActingAs(&user).Post("/vendor", form).AssertInvalid("services")
	})

	client.AssertDatabaseCount("vendors", 0)
}

func TestTheVendorPageListsUpcomingBookings(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)

	bookedFor(t, client, vendor, customer, slotB)
	bookedFor(t, client, vendor, customer, slotA)

	vendorOwner, err := model.Query[models.User]().WhereEq("id", vendor.UserID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&vendorOwner).Get("/vendor").
		AssertOK().
		AssertPropCount("upcoming", 2).
		AssertProp("upcoming_total", 2).
		AssertProp("upcoming.0.starts_at", slotA).
		AssertProp("upcoming.0.name", customer.Name)
}

func TestTheBusinessEmailIsABrandedMessageWithAButtonAndAFallbackLink(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	fx := newSupportedVendorFixtures(client)

	client.ActingAs(&user).Post("/vendor", fx.form("biz@example.com"))

	emails.AssertQueued(func(m mails.VendorVerification, email mail.QueuedEmail) bool {
		return email.HasTo("biz@example.com") &&
			strings.Contains(email.HTML, `class="button button-primary"`) &&
			strings.Count(email.HTML, html.EscapeString(m.URL)) >= 2 && // the button and the address to copy
			strings.Contains(email.HTML, "Acme Plumbing") &&
			strings.Contains(email.Text, m.URL)
	})
}
