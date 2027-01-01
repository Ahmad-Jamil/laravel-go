package feature_test

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/pagination"

	"app/actions"
	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

// directoryVendor is a vendor of the given country with a new owner in the same country. values change its columns.
func directoryVendor(t *testing.T, client *laraveltest.Client, country int64, status string, values db.Values) models.Vendor {
	t.Helper()

	owner := client.Create(factories.User)
	countryOf(t, client, owner, country)
	vendor := vendorWithStatus(t, client, owner, status)
	if values == nil {
		values = db.Values{}
	}
	values["country_id"] = country
	if _, err := db.Table("vendors").WhereEq("id", vendor.ID).Update(client.Context(), values); err != nil {
		t.Fatal(err)
	}

	return reloadVendor(t, client, vendor)
}

func searchVendors(t *testing.T, client *laraveltest.Client, f models.VendorFilter) []models.VendorRow {
	t.Helper()

	vendors, err := models.SearchVendors(client.Context(), f, time.UTC, pagination.Page{Number: 1, Size: 25})
	if err != nil {
		t.Fatal(err)
	}

	return vendors.Items()
}

func vendorIDs(rows []models.VendorRow) []int64 {
	ids := []int64{}
	for _, row := range rows {
		ids = append(ids, row.ID)
	}

	return ids
}

func countryFilter(id int64) models.VendorFilter {
	return models.VendorFilter{DirectoryFilter: models.DirectoryFilter{Country: id}}
}

func TestVendorsAreListedForOneCountry(t *testing.T) {
	client := tests.New(t)
	here, there := client.Create(factories.Country), client.Create(factories.Country)
	supportAllCountries(t, client)
	mine := directoryVendor(t, client, here.ID, models.VendorStatusActive, nil)
	directoryVendor(t, client, there.ID, models.VendorStatusActive, nil)

	if ids := vendorIDs(searchVendors(t, client, countryFilter(here.ID))); len(ids) != 1 || ids[0] != mine.ID {
		t.Fatalf("ids = %v, want only %d", ids, mine.ID)
	}
}

func TestVendorStatusFilters(t *testing.T) {
	client := tests.New(t)
	country := client.Create(factories.Country)
	active := directoryVendor(t, client, country.ID, models.VendorStatusActive, nil)
	pending := directoryVendor(t, client, country.ID, models.VendorStatusPending, nil)
	disabled := directoryVendor(t, client, country.ID, models.VendorStatusDisabled, nil)

	filter := countryFilter(country.ID)
	filter.Status = models.VendorStatusPending
	if ids := vendorIDs(searchVendors(t, client, filter)); len(ids) != 1 || ids[0] != pending.ID {
		t.Fatalf("pending = %v", ids)
	}
	if ids := vendorIDs(searchVendors(t, client, countryFilter(country.ID))); len(ids) != 3 {
		t.Fatalf("all = %v", ids)
	}

	filter = countryFilter(country.ID)
	filter.Status = models.VendorStatusDisabled
	if ids := vendorIDs(searchVendors(t, client, filter)); len(ids) != 1 || ids[0] != disabled.ID {
		t.Fatalf("disabled = %v", ids)
	}
	filter.Status = models.VendorStatusActive
	if ids := vendorIDs(searchVendors(t, client, filter)); len(ids) != 1 || ids[0] != active.ID {
		t.Fatalf("active = %v", ids)
	}
}

func TestVendorCategoryFilter(t *testing.T) {
	client := tests.New(t)
	country := client.Create(factories.Country)
	plumbing := client.Create(factories.Category)
	directoryVendor(t, client, country.ID, models.VendorStatusActive, nil)
	chosen := directoryVendor(t, client, country.ID, models.VendorStatusActive, db.Values{"category_id": plumbing.ID})

	filter := countryFilter(country.ID)
	filter.Category = plumbing.ID
	if ids := vendorIDs(searchVendors(t, client, filter)); len(ids) != 1 || ids[0] != chosen.ID {
		t.Fatalf("ids = %v, want only %d", ids, chosen.ID)
	}
}

func TestVendorSearchByNameOrEmailPrefix(t *testing.T) {
	client := tests.New(t)
	country := client.Create(factories.Country)
	byName := directoryVendor(t, client, country.ID, models.VendorStatusActive, db.Values{"name": "Blue Boiler Repairs", "email": "info@one.example"})
	byEmail := directoryVendor(t, client, country.ID, models.VendorStatusActive, db.Values{"name": "Other", "email": "boiler-desk@two.example"})
	directoryVendor(t, client, country.ID, models.VendorStatusActive, db.Values{"name": "Roofing", "email": "x@boiler.example"})
	directoryVendor(t, client, country.ID, models.VendorStatusActive, db.Values{"name": "100% Roofing", "email": "y@three.example"})

	filter := countryFilter(country.ID)
	filter.Search = "boiler"
	ids := vendorIDs(searchVendors(t, client, filter))
	if len(ids) != 2 || !(ids[0] == byName.ID || ids[1] == byName.ID) || !(ids[0] == byEmail.ID || ids[1] == byEmail.ID) {
		t.Fatalf("ids = %v, want the name match and the email prefix match only", ids)
	}

	filter.Search = "%"
	if ids := vendorIDs(searchVendors(t, client, filter)); len(ids) != 1 {
		t.Fatalf("a percent sign matched %v, want only the name that contains one", ids)
	}
}

func TestClosedVendorsAreLeftOut(t *testing.T) {
	client := tests.New(t)
	country := client.Create(factories.Country)
	directoryVendor(t, client, country.ID, models.VendorStatusDisabled, db.Values{"deleted_at": client.Now()})
	open := directoryVendor(t, client, country.ID, models.VendorStatusActive, nil)

	if ids := vendorIDs(searchVendors(t, client, countryFilter(country.ID))); len(ids) != 1 || ids[0] != open.ID {
		t.Fatalf("ids = %v, want only %d", ids, open.ID)
	}
}

func TestVendorRowsCarryTheOwner(t *testing.T) {
	client := tests.New(t)
	country := client.Create(factories.Country)
	vendor := directoryVendor(t, client, country.ID, models.VendorStatusActive, db.Values{"email": "shop@example.com"})

	rows := searchVendors(t, client, countryFilter(country.ID))
	if len(rows) != 1 {
		t.Fatalf("rows = %d", len(rows))
	}
	owner := storedUser(t, client, vendor.UserID)
	if rows[0].OwnerID != owner.ID || rows[0].OwnerName != owner.Name {
		t.Fatalf("owner = %d %q, want %d %q", rows[0].OwnerID, rows[0].OwnerName, owner.ID, owner.Name)
	}
	if rows[0].Email != "s***@example.com" {
		t.Fatalf("email = %q, want it masked", rows[0].Email)
	}
}

func TestUnknownStatusIsRefused(t *testing.T) {
	client := tests.New(t)
	country := client.Create(factories.Country)
	supportAllCountries(t, client)

	filter := countryFilter(country.ID)
	filter.Status = "frozen"
	if err := filter.Validate(client.Context()); err == nil {
		t.Fatal("an unknown status was accepted")
	}

	filter = countryFilter(country.ID)
	filter.Category = 999999
	if err := filter.Validate(client.Context()); err == nil {
		t.Fatal("an unknown category was accepted")
	}

	for _, userOnly := range []string{models.UserStatusBlocked, models.UserStatusActivated, models.UserStatusNotActivated, models.UserStatusSuspended} {
		filter = countryFilter(country.ID)
		filter.Status = userOnly
		if err := filter.Validate(client.Context()); err == nil {
			t.Fatalf("the user status %q was accepted for vendors", userOnly)
		}
	}

	filter = countryFilter(country.ID)
	filter.Status = models.VendorStatusPending
	if err := filter.Validate(client.Context()); err != nil {
		t.Fatalf("a good filter was refused: %v", err)
	}
}

func TestSendVendorVerificationDoesNothingWhenVerified(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	country := client.Create(factories.Country)
	vendor := directoryVendor(t, client, country.ID, models.VendorStatusActive, nil)

	if err := actions.SendVendorVerification(client.Context(), &vendor); err != nil {
		t.Fatal(err)
	}
	if got := len(emails.QueuedEmails()); got != 0 {
		t.Fatalf("queued %d emails, want 0", got)
	}
}

func TestSendVendorVerificationQueuesTheLink(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	country := client.Create(factories.Country)
	vendor := directoryVendor(t, client, country.ID, models.VendorStatusPending, nil)

	if err := actions.SendVendorVerification(client.Context(), &vendor); err != nil {
		t.Fatal(err)
	}
	emails.AssertQueued(func(m mails.VendorVerification, _ mail.QueuedEmail) bool {
		return strings.Contains(m.URL, "/vendor/verify/")
	})
}

func TestVendorCreatedBeforeIncludesTheChosenDayInTheCountryZone(t *testing.T) {
	client := tests.New(t)
	country := client.Create(factories.Country)
	zone, err := time.LoadLocation("Asia/Nicosia")
	if err != nil {
		t.Fatal(err)
	}
	inside := directoryVendor(t, client, country.ID, models.VendorStatusActive, db.Values{"created_at": time.Date(2027, 2, 28, 21, 59, 0, 0, time.UTC)})
	directoryVendor(t, client, country.ID, models.VendorStatusActive, db.Values{"created_at": time.Date(2027, 2, 28, 22, 0, 0, 0, time.UTC)})

	filter := countryFilter(country.ID)
	filter.CreatedBefore = "2027-02-28"
	vendors, err := models.SearchVendors(client.Context(), filter, zone, pagination.Page{Number: 1, Size: 25})
	if err != nil {
		t.Fatal(err)
	}
	if ids := vendorIDs(vendors.Items()); len(ids) != 1 || ids[0] != inside.ID {
		t.Fatalf("ids = %v, want only %d", ids, inside.ID)
	}
}
