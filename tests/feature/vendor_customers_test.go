package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// phoneCustomer is a customer the vendor made from a phone call, optionally linked to an account.
func phoneCustomer(t *testing.T, client *laraveltest.Client, vendor models.Vendor, name string, userID *int64) models.VendorCustomer {
	t.Helper()

	customer := models.VendorCustomer{VendorID: vendor.ID, UserID: userID, Name: name, CountryID: vendor.CountryID, Phone: fmt.Sprintf("69%08d", len(name)*7919)}
	if err := model.Create(client.Context(), &customer); err != nil {
		t.Fatal(err)
	}

	return customer
}

// bookedForPhoneCustomer books an appointment the vendor made for a phone customer.
func bookedForPhoneCustomer(t *testing.T, client *laraveltest.Client, vendor models.Vendor, customer models.VendorCustomer, startsAt string) models.Appointment {
	t.Helper()

	appointment := bookedFor(t, client, vendor, client.Create(factories.User), startsAt)
	err := model.Update(client.Context(), &appointment, db.Values{"user_id": nil, "vendor_customer_id": customer.ID})
	if err != nil {
		t.Fatal(err)
	}

	return appointment
}

func TestListOnlyOwnCustomers(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	other := vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusActive)
	mine := client.Create(factories.User, func(u *models.User) { u.Name = "Maria Mine" })
	theirs := client.Create(factories.User, func(u *models.User) { u.Name = "Nikos Theirs" })
	bookedFor(t, client, vendor, mine, "2027-03-08T07:00:00Z")
	bookedFor(t, client, other, theirs, "2027-03-08T07:00:00Z")
	phoned := phoneCustomer(t, client, vendor, "Eleni Phoned", nil)
	bookedForPhoneCustomer(t, client, vendor, phoned, "2027-03-08T08:00:00Z")

	page := client.ActingAs(&owner).Get("/vendor/customers").AssertOK().AssertPropCount("customers.data", 2)

	for _, name := range []string{"Maria Mine", "Eleni Phoned"} {
		page.AssertSee(name)
	}
	page.AssertDontSee("Nikos Theirs")
}

func TestTheListCountsVisitsAndNoShows(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	regular := client.Create(factories.User)
	first := bookedFor(t, client, vendor, regular, "2027-02-01T07:00:00Z")
	closed(t, client, first, models.AppointmentCompleted)
	second := bookedFor(t, client, vendor, regular, "2027-02-08T07:00:00Z")
	closed(t, client, second, models.AppointmentCompleted)
	missed := bookedFor(t, client, vendor, regular, "2027-02-15T07:00:00Z")
	closed(t, client, missed, models.AppointmentNoShow)

	client.ActingAs(&owner).Get("/vendor/customers").AssertOK().
		AssertProp("customers.data.0.visits", 2).
		AssertProp("customers.data.0.no_shows", 1).
		AssertProp("customers.data.0.last_visit", "2027-02-08T07:00:00Z")
}

func TestHistoryIncludesLinkedAccountAppointments(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	account := client.Create(factories.User, func(u *models.User) { u.Name = "Sofia Linked" })
	online := bookedFor(t, client, vendor, account, "2027-02-01T07:00:00Z")
	closed(t, client, online, models.AppointmentCompleted)
	phoned := phoneCustomer(t, client, vendor, "Sofia on the phone", &account.ID)
	byPhone := bookedForPhoneCustomer(t, client, vendor, phoned, "2027-02-08T07:00:00Z")
	closed(t, client, byPhone, models.AppointmentCompleted)

	browser := client.ActingAs(&owner)
	browser.Get("/vendor/customers").AssertOK().
		AssertPropCount("customers.data", 1).
		AssertProp("customers.data.0.visits", 2)

	browser.Get(fmt.Sprintf("/vendor/customers/u%d", account.ID)).AssertOK().
		AssertProp("customer.visits", 2).
		AssertPropCount("appointments", 2)
	browser.Get(fmt.Sprintf("/vendor/customers/c%d", phoned.ID)).AssertNotFound() // it is the account's now
}

func TestAPhoneCustomerWithoutAnAccountHasAHistory(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	phoned := phoneCustomer(t, client, vendor, "Eleni Phoned", nil)
	bookedForPhoneCustomer(t, client, vendor, phoned, "2027-03-08T07:00:00Z")

	client.ActingAs(&owner).Get(fmt.Sprintf("/vendor/customers/c%d", phoned.ID)).AssertOK().
		AssertProp("customer.name", "Eleni Phoned").
		AssertPropCount("appointments", 1)
}

func TestACustomerOfAnotherVendorIsNotFound(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	other := vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusActive)
	stranger := client.Create(factories.User)
	bookedFor(t, client, other, stranger, "2027-03-08T07:00:00Z")
	foreign := phoneCustomer(t, client, other, "Not mine", nil)

	browser := client.ActingAs(&owner)
	browser.Get(fmt.Sprintf("/vendor/customers/u%d", stranger.ID)).AssertNotFound()
	browser.Get(fmt.Sprintf("/vendor/customers/c%d", foreign.ID)).AssertNotFound()
	browser.Get("/vendor/customers/x1").AssertNotFound()
	browser.Get("/vendor/customers/u").AssertNotFound()
	browser.Put(fmt.Sprintf("/vendor/customers/u%d/note", stranger.ID), url.Values{"body": {"x"}}).AssertNotFound()
}

func TestSearchEscapesWildcards(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	for i, name := range []string{"Maria Papadaki", "100% Real", "Under_score"} {
		bookedFor(t, client, vendor, client.Create(factories.User, func(u *models.User) { u.Name = name }),
			fmt.Sprintf("2027-03-0%dT07:00:00Z", i+2))
	}
	browser := client.ActingAs(&owner)

	browser.Get("/vendor/customers?search=papa").AssertOK().AssertPropCount("customers.data", 1)
	browser.Get("/vendor/customers?search=%25").AssertOK().AssertPropCount("customers.data", 1).AssertSee("100% Real")
	browser.Get("/vendor/customers?search=_").AssertOK().AssertPropCount("customers.data", 1).AssertSee("Under_score")
	browser.Get("/vendor/customers?search=nobody").AssertOK().AssertPropCount("customers.data", 0)
}

func TestTheListIsPaginated(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	for i := range 27 {
		bookedFor(t, client, vendor, client.Create(factories.User), fmt.Sprintf("2027-03-%02dT07:00:00Z", 2+i))
	}

	browser := client.ActingAs(&owner)
	browser.Get("/vendor/customers").AssertOK().AssertPropCount("customers.data", 25).AssertProp("customers.total", 27)
	browser.Get("/vendor/customers?page=2").AssertOK().AssertPropCount("customers.data", 2)
}

func TestNotesAreSavedPerVendorAndNeverShownToTheCustomer(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	other := vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusActive)
	otherOwner := vendorOwner(t, client, other)
	customer := client.Create(factories.User)
	bookedFor(t, client, vendor, customer, "2027-03-08T07:00:00Z")
	bookedFor(t, client, other, customer, "2027-03-09T07:00:00Z")
	path := fmt.Sprintf("/vendor/customers/u%d", customer.ID)

	client.ActingAs(&owner).Put(path+"/note", url.Values{"body": {"Allergic to latex"}}).AssertRedirect(path)

	client.ActingAs(&owner).Get(path).AssertProp("note", "Allergic to latex")
	client.ActingAs(&otherOwner).Get(path).AssertProp("note", "")

	for _, page := range []string{"/appointments", "/appointments?tab=by-me", fmt.Sprintf("/vendors/%d", vendor.ID), "/profile", "/notifications"} {
		if body := client.ActingAs(&customer).Get(page).Body; strings.Contains(body, "Allergic") {
			t.Errorf("%s shows the vendor's private note", page)
		}
	}

	client.ActingAs(&owner).Put(path+"/note", url.Values{"body": {""}}).AssertRedirect(path)
	client.ActingAs(&owner).Get(path).AssertProp("note", "")
	client.AssertDatabaseCount("vendor_customer_notes", 0)
}

func TestANoteHasALimit(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer := client.Create(factories.User)
	bookedFor(t, client, vendor, customer, "2027-03-08T07:00:00Z")

	client.ActingAs(&owner).Put(fmt.Sprintf("/vendor/customers/u%d/note", customer.ID), url.Values{"body": {strings.Repeat("a", 2001)}}).AssertInvalid("body")
}

func TestOnlyVendorsOpenTheCustomerList(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/vendor/customers").AssertRedirect("/vendor")
	client.Get("/vendor/customers").AssertRedirect("/login")
}

func TestClearingTheNoteOfALinkedCustomerAlsoClearsTheOldPhoneNote(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	user := client.Create(factories.User)
	phoned := phoneCustomer(t, client, vendor, "Eleni Phoned", &user.ID)
	bookedForPhoneCustomer(t, client, vendor, phoned, "2027-03-08T07:00:00Z")
	if err := models.SaveCustomerNote(client.Context(), vendor.ID, models.CustomerRef(nil, &phoned.ID), "Written before she registered"); err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/vendor/customers/u%d", user.ID)

	client.ActingAs(&owner).Get(path).AssertProp("note", "Written before she registered")
	client.ActingAs(&owner).Put(path+"/note", url.Values{"body": {""}}).AssertRedirect(path)

	client.ActingAs(&owner).Get(path).AssertProp("note", "")
	client.AssertDatabaseCount("vendor_customer_notes", 0)
}

func TestEditingTheNoteOfALinkedCustomerReplacesTheOldPhoneNote(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	user := client.Create(factories.User)
	phoned := phoneCustomer(t, client, vendor, "Eleni Phoned", &user.ID)
	bookedForPhoneCustomer(t, client, vendor, phoned, "2027-03-08T07:00:00Z")
	if err := models.SaveCustomerNote(client.Context(), vendor.ID, models.CustomerRef(nil, &phoned.ID), "Old words"); err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/vendor/customers/u%d", user.ID)

	client.ActingAs(&owner).Put(path+"/note", url.Values{"body": {"New words"}}).AssertRedirect(path)
	client.ActingAs(&owner).Put(path+"/note", url.Values{"body": {""}}).AssertRedirect(path)

	client.ActingAs(&owner).Get(path).AssertProp("note", "")
}

func TestTheDetailTotalsCountEveryAppointmentNotJustTheListedOnes(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	regular := client.Create(factories.User)
	first := time.Date(2025, 1, 1, 7, 0, 0, 0, time.UTC)
	for i := range 230 {
		start := first.Add(time.Duration(i) * 24 * time.Hour)
		status := models.AppointmentCompleted
		if i%10 == 0 {
			status = models.AppointmentNoShow
		}
		appointment := models.Appointment{
			VendorID: vendor.ID, UserID: &regular.ID, BookedBy: models.BookedByUser, ConfirmedAt: &start,
			StartsAt: start, EndsAt: start.Add(30 * time.Minute), Status: status,
		}
		if err := model.Create(client.Context(), &appointment); err != nil {
			t.Fatal(err)
		}
	}
	browser := client.ActingAs(&owner)

	browser.Get("/vendor/customers").AssertOK().
		AssertProp("customers.data.0.appointments", 230).
		AssertProp("customers.data.0.visits", 207).
		AssertProp("customers.data.0.no_shows", 23)
	browser.Get(fmt.Sprintf("/vendor/customers/u%d", regular.ID)).AssertOK().
		AssertPropCount("appointments", 200).
		AssertProp("customer.appointments", 230).
		AssertProp("customer.visits", 207).
		AssertProp("customer.no_shows", 23)
}
