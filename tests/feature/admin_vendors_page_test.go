package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func vendorsURL(country int64, extra url.Values) string {
	query := url.Values{"country": {fmt.Sprint(country)}}
	for key, values := range extra {
		query[key] = values
	}

	return "/admin/vendors?" + query.Encode()
}

func adminVendorPage(id int64) string { return fmt.Sprintf("/admin/vendors/%d", id) }

func TestVendorsPageWithoutACountryOpensOnTheAdminsOwn(t *testing.T) {
	client := tests.New(t)
	supportAllCountries(t, client)
	staff := roleAdmin(client, models.VendorsView)

	browser := actingAdmin(client, &staff)
	own := fmt.Sprintf("/admin/vendors?country=%d", staff.CountryID)
	browser.Get("/admin/vendors").AssertRedirect(own)
	browser.Get("/admin/vendors?country=abc&category=2").AssertRedirect("/admin/vendors?category=2&country=" + fmt.Sprint(staff.CountryID))

	browser.Get(own + "&activated=no&search=shop").AssertRedirect(own + "&search=shop&status=pending")
	browser.Get(own + "&activated=yes").AssertRedirect(own + "&status=active")
	browser.Get(own + "&blocked=yes&status=disabled").AssertRedirect(own + "&status=disabled")
}

func TestVendorsPageWithNoSupportedCountryIsAnEmptyState(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.VendorsView)
	directoryVendor(t, client, client.Create(factories.Country).ID, models.VendorStatusActive, nil)
	if _, err := db.Table("countries").Update(client.Context(), db.Values{"supported": false}); err != nil {
		t.Fatal(err)
	}

	actingAdmin(client, &staff).Get("/admin/vendors").AssertOK().
		AssertInertia("admin/vendors/Index").
		AssertPropCount("countries", 0).
		AssertPropCount("vendors", 0)
}

func TestVendorsPageRefusesBadValues(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.VendorsView)
	country := client.Create(factories.Country)
	supportAllCountries(t, client)
	directoryVendor(t, client, country.ID, models.VendorStatusActive, nil)

	browser := actingAdmin(client, &staff)
	unsupported := client.Create(factories.Country)
	if _, err := dbUnsupport(client, unsupported.ID); err != nil {
		t.Fatal(err)
	}
	browser.Get(vendorsURL(unsupported.ID, nil)).AssertOK().
		AssertPropCount("vendors", 0).
		AssertProp("errors.country", "Choose a supported country.")
	browser.Get(vendorsURL(country.ID, url.Values{"status": {"frozen"}})).AssertOK().
		AssertPropCount("vendors", 0).
		AssertProp("errors.status", "The selected status is invalid.")
	browser.Get(vendorsURL(country.ID, url.Values{"status": {"blocked"}})).AssertOK().
		AssertProp("errors.status", "The selected status is invalid.")
	browser.Get(vendorsURL(country.ID, url.Values{"category": {"999999"}})).AssertOK().
		AssertPropCount("vendors", 0).
		AssertProp("errors.category", "The selected category is invalid.")
}

func TestVendorsPageDefaultsTheDateToTodayInTheCountryZone(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.VendorsView)
	country := client.Create(factories.Country)
	supportAllCountries(t, client)
	setZone(t, client, country.ID, "Asia/Nicosia")
	zone := mustZone(t, "Asia/Nicosia")
	today := directoryVendor(t, client, country.ID, models.VendorStatusActive, nil)
	directoryVendor(t, client, country.ID, models.VendorStatusActive, db.Values{"created_at": client.Now().AddDate(0, 0, 2)})

	actingAdmin(client, &staff).Get(vendorsURL(country.ID, nil)).AssertOK().
		AssertProp("filters.created_before", client.Now().In(zone).Format(time.DateOnly)).
		AssertPropCount("vendors.data", 1).
		AssertProp("vendors.data.0.id", today.ID)
}

func TestVendorsPageListsTheChosenCountry(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.VendorsView)
	here, there := client.Create(factories.Country), client.Create(factories.Country)
	supportAllCountries(t, client)
	mine := directoryVendor(t, client, here.ID, models.VendorStatusActive, nil)
	pending := directoryVendor(t, client, here.ID, models.VendorStatusPending, nil)
	directoryVendor(t, client, there.ID, models.VendorStatusActive, nil)

	browser := actingAdmin(client, &staff)
	browser.Get(vendorsURL(here.ID, nil)).AssertOK().
		AssertPropCount("vendors.data", 2).
		AssertProp("vendors.data.0.id", pending.ID).
		AssertProp("vendors.data.1.id", mine.ID).
		AssertProp("vendors.data.1.owner_id", mine.UserID)

	browser.Get(vendorsURL(here.ID, url.Values{"status": {"pending"}})).AssertOK().
		AssertPropCount("vendors.data", 1).
		AssertProp("vendors.data.0.id", pending.ID).
		AssertProp("filters.status", "pending")
}

func TestVendorPageShowsTheVendorAndItsOwner(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.VendorsView)
	country := client.Create(factories.Country)
	vendor := directoryVendor(t, client, country.ID, models.VendorStatusActive, db.Values{"email": "shop@example.com"})
	owner := storedUser(t, client, vendor.UserID)
	workOn(t, client, vendor, 1, "09:00", "11:00")
	if err := model.Create(client.Context(), &models.VendorService{VendorID: vendor.ID, Name: "Boiler repair", DurationMinutes: 60, Active: true}); err != nil {
		t.Fatal(err)
	}
	customer := client.Create(factories.User)
	bookedFor(t, client, vendor, customer, "2027-03-08T07:00:00Z")
	if _, err := db.Table("vendors").WhereEq("id", vendor.ID).Update(client.Context(), db.Values{"review_count": 2, "review_sum": 9}); err != nil {
		t.Fatal(err)
	}

	actingAdmin(client, &staff).Get(adminVendorPage(vendor.ID)).AssertOK().
		AssertInertia("admin/vendors/Show").
		AssertProp("vendor.id", vendor.ID).
		AssertProp("vendor.name", vendor.Name).
		AssertProp("vendor.country", country.CountryName).
		AssertProp("vendor.owner.id", owner.ID).
		AssertProp("vendor.owner.name", owner.Name).
		AssertProp("vendor.owner_deleted", false).
		AssertProp("vendor.appointments.booked", 1).
		AssertProp("vendor.average_rating", 4.5).
		AssertProp("vendor.reviews", 2).
		AssertPropCount("vendor.services", 1).
		AssertPropCount("vendor.hours", 1).
		AssertProp("vendor.has_tax_number", false).
		AssertPropMissing("admin.vendor")
}

func TestVendorPageNeverShowsTheTaxNumber(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.VendorsView, models.UsersViewContact, models.AppointmentsView)
	boss := admin(client)
	country := client.Create(factories.Country)
	supportAllCountries(t, client)
	vendor := directoryVendor(t, client, country.ID, models.VendorStatusActive, nil)
	if err := model.Update(client.Context(), &vendor, db.Values{"sin": "987654321"}); err != nil {
		t.Fatal(err)
	}

	for _, browser := range []*models.Admin{&staff, &boss} {
		page := actingAdmin(client, browser).Get(adminVendorPage(vendor.ID)).AssertOK().AssertProp("vendor.has_tax_number", true)
		if containsAny(page.Body, "987654321") {
			t.Fatalf("the vendor page leaks the tax number: %s", page.Body)
		}
		list := actingAdmin(client, browser).Get(vendorsURL(country.ID, nil)).AssertOK()
		if containsAny(list.Body, "987654321") {
			t.Fatalf("the vendor list leaks the tax number: %s", list.Body)
		}
		history := actingAdmin(client, browser).Get(adminVendorPage(vendor.ID) + "/appointments").AssertOK()
		if containsAny(history.Body, "987654321") {
			t.Fatalf("the history leaks the tax number: %s", history.Body)
		}
	}
}

func TestVendorPageWithADeletedOwner(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.VendorsView)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	deleteAccount(t, client, owner)

	actingAdmin(client, &staff).Get(adminVendorPage(vendor.ID)).AssertOK().
		AssertProp("vendor.owner_deleted", true).
		AssertProp("vendor.owner.id", owner.ID).
		AssertProp("vendor.owner.email", "d***@deleted.invalid").
		AssertDontSee(owner.Email)
}

func TestVendorPageMasksContactWithoutThePermission(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.VendorsView)
	vendor := directoryVendor(t, client, client.Create(factories.Country).ID, models.VendorStatusActive,
		db.Values{"email": "shop@example.com", "phone": "35799123456"})

	page := actingAdmin(client, &staff).Get(adminVendorPage(vendor.ID)).AssertOK().
		AssertProp("vendor.email", "s***@example.com").
		AssertProp("vendor.revealed", false)
	if containsAny(page.Body, "shop@example.com", "99123456") {
		t.Fatalf("the response leaks contact data: %s", page.Body)
	}
	client.AssertDatabaseMissing("audit_logs", db.Values{"action": "vendor.contact_viewed"})
}

func TestVendorPageRevealsContactAndAuditsIt(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.VendorsView, models.UsersViewContact)
	vendor := directoryVendor(t, client, client.Create(factories.Country).ID, models.VendorStatusActive,
		db.Values{"email": "shop@example.com", "phone": "35799123456"})

	actingAdmin(client, &staff).Get(adminVendorPage(vendor.ID)).AssertOK().
		AssertProp("vendor.email", "shop@example.com").
		AssertProp("vendor.phone", "35799123456").
		AssertProp("vendor.revealed", true)

	client.AssertDatabaseHas("audit_logs", db.Values{
		"action": "vendor.contact_viewed", "actor_type": "admin", "actor_id": staff.ID,
		"subject_type": "vendor", "subject_id": vendor.ID,
	})
}

func TestVendorPageOpensForAnotherCountry(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.VendorsView)
	here, there := client.Create(factories.Country), client.Create(factories.Country)
	supportAllCountries(t, client)
	vendor := directoryVendor(t, client, there.ID, models.VendorStatusActive, nil)

	browser := actingAdmin(client, &staff)
	browser.Get(vendorsURL(here.ID, nil)).AssertOK().AssertPropCount("vendors.data", 0)
	browser.Get(adminVendorPage(vendor.ID)).AssertOK().AssertProp("vendor.id", vendor.ID)
	browser.Get(adminVendorPage(vendor.ID + 1000)).AssertNotFound()
}

func TestVendorsNeedTheirPermissions(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.RolesView)
	vendor := directoryVendor(t, client, client.Create(factories.Country).ID, models.VendorStatusActive, nil)

	browser := actingAdmin(client, &staff)
	browser.Get("/admin/vendors").AssertForbidden()
	browser.Get(adminVendorPage(vendor.ID)).AssertForbidden()
	browser.Get(adminVendorPage(vendor.ID) + "/appointments").AssertForbidden()
}

func TestDisablingFromTheVendorPageComesBackToIt(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	vendor := directoryVendor(t, client, client.Create(factories.Country).ID, models.VendorStatusActive, nil)

	browser := actingAdmin(client, &boss)
	browser.Post(adminVendorPage(vendor.ID)+"/disabled", withReason()).AssertRedirect(adminVendorPage(vendor.ID))
	browser.Get(adminVendorPage(vendor.ID)).AssertOK().
		AssertProp("vendor.status", "disabled").
		AssertProp("vendor.disabled_by", boss.Name).
		AssertProp("vendor.disabled_reason", fraudReason)
}
