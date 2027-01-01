package feature_test

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

func deleteAccountForm(password string) map[string]string {
	return map[string]string{"password": password}
}

func deleteAccount(t *testing.T, client *laraveltest.Client, user models.User) {
	t.Helper()

	client.ActingAs(&user).DeleteJSON("/account", deleteAccountForm("password")).AssertRedirect("/").AssertGuest()
}

func storedUser(t *testing.T, client *laraveltest.Client, id int64) models.User {
	t.Helper()

	user, err := model.Find[models.User](client.Context(), id)
	if err != nil {
		t.Fatalf("user %d: %v", id, err)
	}

	return user
}

func maskedEmail(user models.User) string {
	return fmt.Sprintf("deleted-%d@deleted.invalid", user.ID)
}

func blockedUser(t *testing.T, client *laraveltest.Client) models.User {
	t.Helper()

	now := time.Now()
	return client.Create(factories.User, func(u *models.User) { u.BlockedAt = &now })
}

const blockedText = "Your account has been blocked because you did not show up to your appointments."

func TestGuestsCannotDeleteAnAccount(t *testing.T) {
	client := tests.New(t)

	client.DeleteJSON("/account", deleteAccountForm("password")).AssertUnauthorized()
}

func TestDeletingAnAccountRequiresTheCurrentPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).DeleteJSON("/account", deleteAccountForm("wrong")).
		AssertInvalid("password")

	if got := storedUser(t, client, user.ID); got.DeletedAt != nil || got.Email != user.Email {
		t.Errorf("user = %+v, want untouched", got)
	}
}

func TestDeletingAnAccountDisablesItAndMasksTheUser(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)

	deleteAccount(t, client, user)

	got := storedUser(t, client, user.ID)
	if got.DeletedAt == nil || got.Name != "" || got.Email != maskedEmail(user) {
		t.Errorf("user = %+v, want deleted, nameless and masked", got)
	}
	if got.EmailVerifiedAt != nil || got.RememberToken != nil || got.CountryID != nil {
		t.Errorf("user = %+v, want verification, token and country cleared", got)
	}
	if got.Password == user.Password {
		t.Error("the password hash was kept")
	}
	if kept := storedUser(t, client, other.ID); kept.Email != other.Email || kept.DeletedAt != nil {
		t.Errorf("another user changed: %+v", kept)
	}

	client.NewBrowser().Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertGuest()
	client.NewBrowser().Post("/login", url.Values{"email": {maskedEmail(user)}, "password": {"password"}}).AssertGuest()
}

func TestUnverifiedUsersCanDeleteTheirAccount(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Unverified))

	deleteAccount(t, client, user)

	if got := storedUser(t, client, user.ID); got.DeletedAt == nil {
		t.Error("the account was not deleted")
	}
}

func TestDeletingAnAccountMasksTheProfileAndVendor(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	user := client.Create(factories.User)
	country := client.Create(factories.Country.State(factories.Supported))
	fx := newSupportedVendorFixtures(client)

	form := profileForm(user, country.ID)
	for field, value := range map[string]string{"phone": "6912345678", "street": "Odos 1", "area": "Plaka", "city": "Athens", "postal_code": "10558"} {
		form.Set(field, value)
	}
	client.ActingAs(&user).Upload("/profile", form, webtest.FakeImage("picture", "me.png", 64, 64))
	client.ActingAs(&user).
		Upload("/vendor", withSIN(fx.form("biz@example.com"), "123456789"), webtest.FakeImage("logo", "logo.png", 64, 64)).
		AssertRedirect("/vendor")
	picture := storedPicture(t, client, user.ID)
	vendor := findVendor(t, client, user.ID)
	if err := model.Update(client.Context(), &vendor, db.Values{
		"status": models.VendorStatusActive, "street": "Odos 2", "area": "Psiri", "city": "Athens", "postal_code": "10554",
		"description": "Pipes", "show_contact": true, "booking_enabled": true, "ical_token": strings.Repeat("a", 40),
	}); err != nil {
		t.Fatal(err)
	}
	client.Get(vendorPage(vendor)).AssertOK()

	deleteAccount(t, client, user)

	client.AssertDatabaseHas("profiles", db.Values{
		"user_id": user.ID, "phone": nil, "street": nil, "area": nil, "city": nil, "postal_code": nil, "picture_path": nil,
	})
	client.AssertDatabaseHas("vendors", db.Values{
		"id": vendor.ID, "name": "Acme Plumbing", "email": fmt.Sprintf("deleted-vendor-%d@deleted.invalid", vendor.ID),
		"email_verified_at": nil, "phone": "", "street": nil, "area": nil, "city": nil, "postal_code": nil, "sin": nil,
		"logo_path": nil, "description": nil, "ical_token": nil, "show_contact": false, "booking_enabled": false,
		"status": models.VendorStatusDisabled,
	})
	if got := reloadVendor(t, client, vendor); got.DeletedAt == nil {
		t.Error("the vendor has no deleted_at")
	}
	client.Disk("public").AssertMissing(picture)
	client.Disk("public").AssertMissing(*vendor.LogoPath)

	client.Get(vendorPage(vendor)).AssertNotFound()
	search(client, url.Values{"q": {"Acme"}}).AssertOK().AssertPropCount("vendors.data", 0)
}

func TestDeletingAnAccountMasksTheUserInEveryVendorsCustomerList(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	first := vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusActive)
	second := vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusActive)
	own := vendorWithStatus(t, client, user, models.VendorStatusActive)

	atFirst := phoneCustomer(t, client, first, "Taylor Otwell", &user.ID)
	atSecond := phoneCustomer(t, client, second, "Taylor O.", &user.ID)
	theirs := phoneCustomer(t, client, own, "Someone Else", nil)
	stranger := phoneCustomer(t, client, first, "Not Taylor", nil)

	notes := []models.VendorCustomerNote{
		{VendorID: first.ID, Person: fmt.Sprintf("u%d", user.ID), Body: "Prefers mornings"},
		{VendorID: second.ID, Person: fmt.Sprintf("c%d", atSecond.ID), Body: "Has a dog"},
		{VendorID: own.ID, Person: fmt.Sprintf("c%d", theirs.ID), Body: "About someone else"},
		{VendorID: first.ID, Person: fmt.Sprintf("c%d", stranger.ID), Body: "Kept"},
	}
	for i := range notes {
		if err := model.Create(client.Context(), &notes[i]); err != nil {
			t.Fatal(err)
		}
	}

	deleteAccount(t, client, user)

	for _, customer := range []models.VendorCustomer{atFirst, atSecond, theirs} {
		client.AssertDatabaseHas("vendor_customers", db.Values{"id": customer.ID, "name": "", "phone": fmt.Sprintf("deleted-%d", customer.ID)})
	}
	client.AssertDatabaseHas("vendor_customers", db.Values{"id": stranger.ID, "name": "Not Taylor", "phone": stranger.Phone})

	for _, note := range notes[:3] {
		client.AssertDatabaseMissing("vendor_customer_notes", db.Values{"id": note.ID})
	}
	client.AssertDatabaseHas("vendor_customer_notes", db.Values{"id": notes[3].ID})
}

func TestDeletingAnAccountRemovesSessionsLoginsWaitlistAndExports(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk(models.ExportDisk))
	user := client.Create(factories.User)
	vendor := availableVendor(t, client)

	client.NewBrowser().Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticatedAs(&user)
	waiting(t, client, vendor, user, "2027-03-08")
	client.ActingAs(&user).Post(favouriteURL(vendor), nil).AssertRedirect(vendorPage(vendor))
	export, _ := requestExport(t, client, user)

	deleteAccount(t, client, user)

	client.AssertDatabaseMissing("user_last_login", db.Values{"user_id": user.ID})
	client.AssertDatabaseMissing("waitlist_entries", db.Values{"user_id": user.ID})
	client.AssertDatabaseMissing("data_exports", db.Values{"user_id": user.ID})
	client.AssertDatabaseMissing("sessions", db.Values{"user_id": user.ID})
	client.AssertDatabaseMissing("favourite_vendors", db.Values{"user_id": user.ID})
	client.Disk(models.ExportDisk).AssertMissing(models.ExportPath(export.ID))
}

func TestAnOpenSessionIsLoggedOutAfterDeletion(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	elsewhere := client.NewBrowser()
	elsewhere.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticatedAs(&user)
	elsewhere.Get("/profile").AssertOK()

	deleteAccount(t, client, user)

	elsewhere.Get("/profile").AssertRedirect("/login")
}

func TestTheSamePersonCanRegisterAgainWithTheSameEmailAndPhone(t *testing.T) {
	client := tests.New(t)
	country := client.Create(factories.Country.State(factories.Supported))
	user := client.Create(factories.User, func(u *models.User) { u.CountryID = &country.ID })
	phone := "6912345678"
	setProfile(t, client, user, &phone)
	fx := newSupportedVendorFixtures(client)
	client.ActingAs(&user).Post("/vendor", fx.form("biz@example.com")).AssertRedirect("/vendor")
	shop := vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusActive)
	known := models.VendorCustomer{VendorID: shop.ID, UserID: &user.ID, Name: "Taylor", CountryID: country.ID, Phone: phone}
	if err := model.Create(client.Context(), &known); err != nil {
		t.Fatal(err)
	}

	deleteAccount(t, client, user)

	browser := client.NewBrowser()
	browser.Post("/register", registrationForm(user.Email, "Secret123", country.ID)).AssertRedirect("/email/verify")
	again, err := model.Query[models.User]().WhereEq("email", user.Email).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if again.ID == user.ID {
		t.Fatal("the old account was reused")
	}
	again.EmailVerifiedAt = &again.CreatedAt
	if err := model.Update(client.Context(), &again, db.Values{"email_verified_at": again.CreatedAt}); err != nil {
		t.Fatal(err)
	}

	form := profileForm(again, country.ID)
	form.Set("phone", phone)
	client.ActingAs(&again).Post("/profile", form).AssertRedirect("/profile")
	client.ActingAs(&again).Post("/vendor", fx.form("biz@example.com")).AssertRedirect("/vendor")

	fresh := models.VendorCustomer{VendorID: shop.ID, Name: "Taylor", CountryID: country.ID, Phone: phone}
	if err := model.Create(client.Context(), &fresh); err != nil {
		t.Fatalf("the phone is still taken at the shop: %v", err)
	}
}

func TestDeletingACustomerAccountCancelsTheirUpcomingAppointmentsAndTellsTheVendor(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer := client.Create(factories.User)
	upcoming := bookedFor(t, client, vendor, customer, slotA)
	past := bookedFor(t, client, vendor, customer, "2027-02-22T07:00:00Z")
	if err := model.Update(client.Context(), &past, db.Values{"status": models.AppointmentCompleted, "note": "Kitchen sink"}); err != nil {
		t.Fatal(err)
	}
	mailtest.New(client)

	deleteAccount(t, client, customer)

	got := reload(t, client, upcoming)
	if got.Status != models.AppointmentCancelled || got.CancelledBy == nil || *got.CancelledBy != models.CancelledByUser {
		t.Errorf("upcoming = %+v, want cancelled by the user", got)
	}
	found := notificationsOf(t, client, owner)
	if len(found) != 1 || found[0].Type != models.NotificationCancelled {
		t.Fatalf("notifications = %+v, want one cancellation", found)
	}

	kept := reload(t, client, past)
	if kept.UserID == nil || *kept.UserID != customer.ID || kept.Note != nil || kept.Status != models.AppointmentCompleted {
		t.Errorf("past = %+v, want kept with the user and no note", kept)
	}
}

func TestDeletingAVendorAccountTellsEachCustomerOnce(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	first, second := client.Create(factories.User), client.Create(factories.User)
	bookedFor(t, client, vendor, first, slotA)
	bookedFor(t, client, vendor, second, slotB)
	emails := mailtest.New(client)

	deleteAccount(t, client, owner)

	for _, customer := range []models.User{first, second} {
		found := notificationsOf(t, client, customer)
		if len(found) != 1 || found[0].Type != models.NotificationCancelled || found[0].Audience != models.AudienceCustomer {
			t.Errorf("notifications of %d = %+v, want one cancellation", customer.ID, found)
		}
	}
	emails.AssertQueuedTimes[mails.AppointmentNotice](2)

	client.AssertDatabaseHas("vendors", db.Values{"id": vendor.ID, "status": models.VendorStatusDisabled})
}

func TestDeletingAnAccountThatIsCustomerAndVendorCancelsBothSides(t *testing.T) {
	client := tests.New(t)
	own := availableVendor(t, client)
	owner := vendorOwner(t, client, own)
	elsewhere := availableVendor(t, client)
	otherOwner := vendorOwner(t, client, elsewhere)
	customer := client.Create(factories.User)

	theirs := bookedFor(t, client, own, customer, slotA)
	mine := bookedFor(t, client, elsewhere, owner, slotA)

	deleteAccount(t, client, owner)

	if got := reload(t, client, theirs); got.Status != models.AppointmentCancelled || *got.CancelledBy != models.CancelledByVendor {
		t.Errorf("own vendor's appointment = %+v, want cancelled by the vendor", got)
	}
	if got := reload(t, client, mine); got.Status != models.AppointmentCancelled || *got.CancelledBy != models.CancelledByUser {
		t.Errorf("own booking = %+v, want cancelled by the user", got)
	}
	if found := notificationsOf(t, client, customer); len(found) != 1 {
		t.Errorf("customer notifications = %+v, want one", found)
	}
	if found := notificationsOf(t, client, otherOwner); len(found) != 1 {
		t.Errorf("other vendor notifications = %+v, want one", found)
	}
}

func TestAReviewOfADeletedCustomerStaysVerifiedAndCounted(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	_, written := reviewed(t, client, vendor, customer, slotA, "4", "Great work")
	before := vendorNow(t, client, vendor).ReviewCount

	deleteAccount(t, client, customer)

	client.AssertDatabaseHas("reviews", db.Values{"id": written.ID, "user_id": customer.ID, "status": "published"})
	client.Get(vendorPage(vendor)).
		AssertPropCount("vendor.reviews", 1).
		AssertPropCount("vendor.community_reviews", 0).
		AssertProp("vendor.reviews.0.author", "")
	if after := vendorNow(t, client, vendor).ReviewCount; after != before {
		t.Errorf("review count = %d, want %d", after, before)
	}
}

func TestTheVendorStillSeesAppointmentsOfADeletedCustomer(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer := client.Create(factories.User)
	kept := bookedFor(t, client, vendor, customer, slotA)
	bookedFor(t, client, vendor, customer, slotB)
	feed := feedOf(t, client, owner)

	// The kept appointment is in the past by the time the customer leaves, so it is not cancelled.
	client.TravelTo(slotAStart.Add(10 * time.Minute))
	if err := model.Update(client.Context(), &kept, db.Values{"status": models.AppointmentCompleted}); err != nil {
		t.Fatal(err)
	}
	deleteAccount(t, client, customer)

	client.ActingAs(&owner).Get("/appointments?tab=with-me&view=list").AssertOK()
	client.ActingAs(&owner).Get("/vendor/customers").AssertOK()
	client.ActingAs(&owner).Get("/vendor/dashboard").AssertOK()

	rows := exportOf(t, client.ActingAs(&owner).Get("/vendor/appointments/export.csv?from=2027-03-01&to=2027-03-31").AssertOK().Body)
	for _, row := range rows[1:] {
		if row[3] != "Former customer" {
			t.Errorf("row = %v, want Former customer", row)
		}
	}

	body := client.Get(feed).AssertOK().Body
	if !strings.Contains(body, "SUMMARY:Former customer") {
		t.Errorf("feed has no Former customer summary:\n%s", body)
	}
}

func TestDeletingAnAccountFreesTheWaitlistedDay(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	booked := fullDay(t, client, vendor)
	waiter := client.Create(factories.User)
	waiting(t, client, vendor, waiter, "2027-03-08")
	leaving := storedUser(t, client, *booked[0].UserID)

	deleteAccount(t, client, leaving)

	found := notificationsOf(t, client, waiter)
	if len(found) != 1 || found[0].Type != models.NotificationSlotFree {
		t.Fatalf("notifications = %+v, want one free-time notice", found)
	}
}

func TestAnAdminCannotReEnableADeletedVendor(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	boss := admin(client)

	deleteAccount(t, client, owner)

	actingAdmin(client, &boss).DeleteJSON(fmt.Sprintf("/admin/vendors/%d/disabled", vendor.ID), reasonBody).AssertNotFound()
	client.AssertDatabaseHas("vendors", db.Values{"id": vendor.ID, "status": models.VendorStatusDisabled})
}

func TestDeletedUsersAreLeftOutOfAdminListsAndCandidates(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	leaving := client.Create(factories.User)
	supportAllCountries(t, client)
	countryOf(t, client, leaving, vendor.CountryID)
	countryOf(t, client, owner, vendor.CountryID)

	before := actingAdmin(client, &boss).Get("/admin/overview").Prop[float64]("total.users")
	deleteAccount(t, client, leaving)
	deleteAccount(t, client, owner)

	actingAdmin(client, &boss).Get("/admin/overview").AssertProp("total.users", before-2)
	actingAdmin(client, &boss).Get(vendorsURL(vendor.CountryID, nil)).AssertPropCount("vendors.data", 0)
}

func TestDeletingTwiceIsHarmless(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	if err := actions.DeleteAccount(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	if err := actions.DeleteAccount(client.Context(), &user); err != nil {
		t.Fatalf("second deletion: %v", err)
	}

	if got := storedUser(t, client, user.ID); got.Email != fmt.Sprintf("deleted-%d@deleted.invalid", user.ID) {
		t.Errorf("email = %q", got.Email)
	}
}

func TestABlockedAccountCannotBeDeleted(t *testing.T) {
	client := tests.New(t)
	user := blockedUser(t, client)

	err := actions.DeleteAccount(client.Context(), &user)
	if !errors.Is(err, actions.ErrAccountBlocked) {
		t.Fatalf("err = %v, want ErrAccountBlocked", err)
	}

	if got := storedUser(t, client, user.ID); got.DeletedAt != nil || got.Email != user.Email || got.Name != user.Name {
		t.Errorf("user = %+v, want untouched", got)
	}
}

func TestRegisteringWithABlockedUsersEmailShowsTheBlockedMessage(t *testing.T) {
	client := tests.New(t)
	user := blockedUser(t, client)
	country := client.Create(factories.Country.State(factories.Supported))

	client.Post("/register", registrationForm(user.Email, "Secret123", country.ID)).
		AssertInvalidMessage("email", blockedText)
}

func TestABlockedUsersPhoneCannotBeSavedOnAnotherProfile(t *testing.T) {
	client := tests.New(t)
	country := client.Create(factories.Country.State(factories.Supported))
	phone := "6912345678"
	blocked := blockedUser(t, client)
	livesIn(t, client, &blocked, country)
	setProfile(t, client, blocked, &phone)
	other := client.Create(factories.User)
	livesIn(t, client, &other, country)

	form := profileForm(other, country.ID)
	form.Set("phone", phone)
	client.ActingAs(&other).Post("/profile", form).AssertInvalidMessage("phone", blockedText)

	elsewhere := client.Create(factories.Country.State(factories.Supported))
	form = profileForm(other, elsewhere.ID)
	form.Set("phone", phone)
	client.ActingAs(&other).Post("/profile", form).AssertRedirect("/profile")
}

func TestAnUnblockedUserCanDeleteTheirAccount(t *testing.T) {
	client := tests.New(t)
	user := blockedUser(t, client)
	boss := admin(client)

	actingAdmin(client, &boss).DeleteJSON(blockPath(user.ID), reasonBody).AssertRedirect(userPage(user.ID))
	user = storedUser(t, client, user.ID)

	deleteAccount(t, client, user)

	if got := storedUser(t, client, user.ID); got.DeletedAt == nil || got.Email != maskedEmail(user) {
		t.Errorf("user = %+v, want deleted and masked", got)
	}
}

func TestNothingIsSentToADeletedCustomer(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer := client.Create(factories.User)
	appointment := startedAppointment(t, client, vendor, customer, slotA)
	deleteAccount(t, client, customer)
	emails := mailtest.New(client)

	client.ActingAs(&owner).Put(outcomeURL(appointment), url.Values{"outcome": {"no_show"}}).
		AssertRedirect("/appointments?tab=with-me")

	if found := notificationsOf(t, client, customer); len(found) != 0 {
		t.Errorf("notifications = %+v, want none", found)
	}
	emails.AssertQueuedTimes[mails.AppointmentNotice](0)
	if got := storedUser(t, client, customer.ID); got.BlockedAt != nil {
		t.Error("a deleted account was blocked")
	}
}
