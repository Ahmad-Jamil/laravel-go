package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

const callerPhone = "6912345678"

// callerWithPhone is a user whose profile has the phone, in the vendor's country.
func callerWithPhone(t *testing.T, client *laraveltest.Client, vendor models.Vendor, phone string, customize ...func(*models.User)) models.User {
	t.Helper()

	user := client.Create(factories.User, customize...)
	if err := model.Update(client.Context(), &user, db.Values{"country_id": vendor.CountryID}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.Profile{UserID: user.ID, Phone: &phone}); err != nil {
		t.Fatal(err)
	}

	return user
}

func lookupURL(vendor models.Vendor, query string) string {
	return fmt.Sprintf("/vendor/customers/lookup?country_id=%d&%s", vendor.CountryID, query)
}

func phoneBooking(vendor models.Vendor, fields url.Values) url.Values {
	form := url.Values{"starts_at": {slotA}, "country_id": {strconv.FormatInt(vendor.CountryID, 10)}, "phone": {callerPhone}}
	for key, values := range fields {
		form[key] = values
	}

	return form
}

type candidates struct {
	Candidates []struct {
		Kind             string `json:"kind"`
		UserID           *int64 `json:"user_id"`
		VendorCustomerID *int64 `json:"vendor_customer_id"`
		Name             string `json:"name"`
		Phone            string `json:"phone"`
		VendorName       string `json:"vendor_name"`
		Mine             bool   `json:"mine"`
	} `json:"candidates"`
}

func TestThePhoneFindsTheUserWhoseProfileHasIt(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	maria := callerWithPhone(t, client, vendor, callerPhone, func(u *models.User) { u.Name = "Maria Kostopoulou" })

	found := client.ActingAs(&owner).Get(lookupURL(vendor, "phone="+callerPhone)).AssertOK().JSON[candidates]()

	if len(found.Candidates) != 1 {
		t.Fatalf("candidates = %+v, want Maria", found.Candidates)
	}
	got := found.Candidates[0]
	if got.Kind != "user" || got.UserID == nil || *got.UserID != maria.ID || got.Name != "" || got.Phone != "•••••••678" {
		t.Errorf("candidate = %+v, want Maria found without her name, as she has never booked here", got)
	}
}

func TestTheLookupNamesOnlyUsersTheVendorHasMet(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	maria := callerWithPhone(t, client, vendor, callerPhone, func(u *models.User) { u.Name = "Maria Kostopoulou" })
	bookedFor(t, client, vendor, maria, slotA)

	found := client.ActingAs(&owner).Get(lookupURL(vendor, "phone="+callerPhone)).AssertOK().JSON[candidates]()

	if len(found.Candidates) != 1 || found.Candidates[0].Name != "Maria K." {
		t.Fatalf("candidates = %+v, want Maria masked", found.Candidates)
	}
}

func TestTheLookupHasADailyLimit(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	browser := client.ActingAs(&owner)
	path := lookupURL(vendor, "phone="+callerPhone)

	for i := range 100 {
		if i%20 == 0 {
			client.TravelTo(mondayMorning.Add(time.Duration(i) * time.Minute))
		}
		browser.Get(path).AssertOK()
	}

	browser.Get(path).AssertStatus(http.StatusTooManyRequests)
}

func TestTheLookupNeverShowsMoreThanItShould(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	callerWithPhone(t, client, vendor, callerPhone, func(u *models.User) { u.Name = "Maria Kostopoulou"; u.Email = "maria-secret@example.test" })

	body := client.ActingAs(&owner).Get(lookupURL(vendor, "phone="+callerPhone)).AssertOK().Body

	for _, leak := range []string{"maria-secret", "Kostopoulou", callerPhone} {
		if strings.Contains(body, leak) {
			t.Errorf("the lookup leaks %q: %s", leak, body)
		}
	}
}

func TestThePhoneNeedsTheSameCountryAndAnExactMatch(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	other := callerWithPhone(t, client, vendor, callerPhone)

	// Same digits, another country: not the same number.
	foreign := client.Create(factories.Country)
	if err := model.Update(client.Context(), &other, db.Values{"country_id": foreign.ID}); err != nil {
		t.Fatal(err)
	}

	for _, query := range []string{"phone=" + callerPhone, "phone=6912345", "name=Maria"} {
		found := client.ActingAs(&owner).Get(lookupURL(vendor, query)).AssertOK().JSON[candidates]()
		if len(found.Candidates) != 0 {
			t.Errorf("%s found %+v, want nobody", query, found.Candidates)
		}
	}
}

func TestAVendorCallingFromTheBusinessPhoneIsFoundAsItsOwner(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	callerOwner := client.Create(factories.User)
	callerVendor := vendorWithStatus(t, client, callerOwner, models.VendorStatusActive)
	if err := model.Update(client.Context(), &callerVendor, db.Values{"phone": callerPhone, "country_id": vendor.CountryID}); err != nil {
		t.Fatal(err)
	}

	found := client.ActingAs(&owner).Get(lookupURL(vendor, "phone="+callerPhone)).AssertOK().JSON[candidates]()

	if len(found.Candidates) != 1 || found.Candidates[0].Kind != "vendor" || *found.Candidates[0].UserID != callerOwner.ID || found.Candidates[0].VendorName != callerVendor.Name {
		t.Errorf("candidates = %+v, want the vendor's owner", found.Candidates)
	}
}

func TestTwoAccountsWithOnePhoneAreBothOffered(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	callerWithPhone(t, client, vendor, callerPhone)
	callerWithPhone(t, client, vendor, callerPhone)

	found := client.ActingAs(&owner).Get(lookupURL(vendor, "phone="+callerPhone)).AssertOK().JSON[candidates]()

	if len(found.Candidates) != 2 {
		t.Errorf("candidates = %+v, want both accounts", found.Candidates)
	}
}

func TestTheLookupSkipsTheVendorsOwnerAndBlockedUsers(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	phone := callerPhone
	if err := model.Create(client.Context(), &models.Profile{UserID: owner.ID, Phone: &phone}); err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &owner, db.Values{"country_id": vendor.CountryID}); err != nil {
		t.Fatal(err)
	}
	callerWithPhone(t, client, vendor, callerPhone, func(u *models.User) { blocked := time.Now(); u.BlockedAt = &blocked })

	found := client.ActingAs(&owner).Get(lookupURL(vendor, "phone="+callerPhone)).AssertOK().JSON[candidates]()

	if len(found.Candidates) != 0 {
		t.Errorf("candidates = %+v, want nobody", found.Candidates)
	}
}

func TestOnlyAnActiveVendorCanLookCustomersUp(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	someone := client.Create(factories.User)

	client.ActingAs(&someone).Get(lookupURL(vendor, "phone="+callerPhone)).AssertRedirect("/vendor")
}

func TestVendorsBookForAnExistingUserWhoIsToldAndMustConfirm(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	maria := callerWithPhone(t, client, vendor, callerPhone)
	emails := mailtest.New(client)

	client.ActingAs(&owner).
		Post("/vendor/appointments", phoneBooking(vendor, url.Values{"user_id": {strconv.FormatInt(maria.ID, 10)}, "note": {"Boiler"}})).
		AssertRedirect("/appointments?tab=with-me")

	var booked models.Appointment
	booked, err := model.Query[models.Appointment]().WhereEq("vendor_id", vendor.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if booked.UserID == nil || *booked.UserID != maria.ID || booked.BookedBy != models.BookedByVendor || booked.ConfirmedAt != nil || booked.Status != models.AppointmentBooked {
		t.Fatalf("appointment = %+v, want booked by the vendor for Maria, unconfirmed", booked)
	}

	found := notificationsOf(t, client, maria)
	if len(found) != 1 || found[0].Type != models.NotificationBooked || !found[0].Data.V.ByVendor || found[0].Audience != models.AudienceCustomer {
		t.Fatalf("notifications = %+v, want one booked by the vendor for the customer", found)
	}
	if got := notificationsOf(t, client, owner); len(got) != 0 {
		t.Errorf("the vendor was told about their own booking: %+v", got)
	}
	emails.AssertQueuedTimes[mails.AppointmentNotice](1)
	emails.AssertQueued(func(m mails.AppointmentNotice, email mail.QueuedEmail) bool {
		return email.HasTo(maria.Email) && m.Subject == "Appointment booked for you: "+vendor.Name+", 2027-03-08 09:00 (Europe/Athens)" && m.Note == "Boiler"
	})

	// The slot is taken for everyone.
	other := client.Create(factories.User)
	client.ActingAs(&other).Post(bookURL(vendor), url.Values{"starts_at": {slotA}}).AssertInvalid("starts_at")

	// She confirms it, and it then counts.
	client.ActingAs(&maria).Put(appointmentURL(booked)+"/confirmation", nil).AssertRedirect("/appointments?tab=by-me")
	if reload(t, client, booked).ConfirmedAt == nil {
		t.Error("the appointment was not confirmed")
	}
}

func TestAnUnverifiedUserIsOnlyToldOnTheWebsite(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	maria := callerWithPhone(t, client, vendor, callerPhone, func(u *models.User) { u.EmailVerifiedAt = nil })
	emails := mailtest.New(client)

	client.ActingAs(&owner).
		Post("/vendor/appointments", phoneBooking(vendor, url.Values{"user_id": {strconv.FormatInt(maria.ID, 10)}})).
		AssertRedirect("/appointments?tab=with-me")

	if got := notificationsOf(t, client, maria); len(got) != 1 {
		t.Errorf("notifications = %+v, want one", got)
	}
	emails.AssertQueuedTimes[mails.AppointmentNotice](0)
}

func TestVendorsBookForSomeoneWithoutAnAccountAndRepeatCallersAreOneCustomer(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	emails := mailtest.New(client)
	browser := client.ActingAs(&owner)

	browser.Post("/vendor/appointments", phoneBooking(vendor, url.Values{"name": {"Nikos Walk-in"}})).
		AssertRedirect("/appointments?tab=with-me")
	browser.Post("/vendor/appointments", phoneBooking(vendor, url.Values{"name": {"Nikos again"}, "starts_at": {slotB}})).
		AssertRedirect("/appointments?tab=with-me")

	client.AssertDatabaseCount("vendor_customers", 1)
	client.AssertDatabaseHas("vendor_customers", db.Values{"name": "Nikos Walk-in", "phone": callerPhone, "user_id": nil})
	client.AssertDatabaseCount("appointments", 2)
	client.AssertDatabaseHas("appointments", db.Values{"user_id": nil, "booked_by": "vendor"})
	emails.AssertQueuedTimes[mails.AppointmentNotice](0)

	// They show in the vendor's list and calendar under the name given.
	browser.Get("/appointments").AssertProp("booked_with_me.upcoming.0.name", "Nikos Walk-in")

	// And are found again by name, only among this vendor's own customers.
	found := browser.Get(lookupURL(vendor, "name=nikos")).AssertOK().JSON[candidates]()
	if len(found.Candidates) != 1 || found.Candidates[0].Kind != "customer" || !found.Candidates[0].Mine || found.Candidates[0].Name != "Nikos Walk-in" {
		t.Errorf("candidates = %+v, want the vendor's own customer", found.Candidates)
	}
}

func TestPhoneBookingsFollowTheSameRulesAsOnlineOnes(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	maria := callerWithPhone(t, client, vendor, callerPhone)
	stranger := callerWithPhone(t, client, vendor, "6900000000")
	browser := client.ActingAs(&owner)

	// A time outside the hours, in the past, or already taken.
	browser.Post("/vendor/appointments", phoneBooking(vendor, url.Values{"name": {"A"}, "starts_at": {"2027-03-08T12:00:00Z"}})).AssertInvalid("starts_at")
	browser.Post("/vendor/appointments", phoneBooking(vendor, url.Values{"name": {"A"}, "starts_at": {"2027-02-01T07:00:00Z"}})).AssertInvalid("starts_at")
	bookedFor(t, client, vendor, maria, slotA)
	browser.Post("/vendor/appointments", phoneBooking(vendor, url.Values{"name": {"A"}})).AssertInvalid("starts_at")

	// A user who is not behind the phone, a missing name, and another vendor's customer.
	browser.Post("/vendor/appointments", phoneBooking(vendor, url.Values{"user_id": {strconv.FormatInt(stranger.ID, 10)}, "starts_at": {slotB}})).AssertInvalid("user_id")
	browser.Post("/vendor/appointments", phoneBooking(vendor, url.Values{"starts_at": {slotB}})).AssertInvalid("name")

	otherVendor := vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusActive)
	foreign := models.VendorCustomer{VendorID: otherVendor.ID, Name: "Theirs", CountryID: vendor.CountryID, Phone: callerPhone}
	if err := model.Create(client.Context(), &foreign); err != nil {
		t.Fatal(err)
	}
	browser.Post("/vendor/appointments", phoneBooking(vendor, url.Values{"vendor_customer_id": {strconv.FormatInt(foreign.ID, 10)}, "starts_at": {slotB}})).AssertNotFound()

	// Only a vendor can use it, and a vendor cannot book their own account.
	client.ActingAs(&maria).Post("/vendor/appointments", phoneBooking(vendor, url.Values{"name": {"A"}, "starts_at": {slotB}})).AssertRedirect("/vendor")
}

func TestPhoneBookingsWorkWhileOnlineBookingIsSwitchedOff(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	if err := model.Update(client.Context(), &vendor, db.Values{"booking_enabled": false}); err != nil {
		t.Fatal(err)
	}

	slots := client.ActingAs(&owner).Get("/vendor/slots?date=2027-03-08").AssertOK().JSON[struct {
		Slots []string `json:"slots"`
	}]()
	if len(slots.Slots) == 0 || slots.Slots[0] != slotA {
		t.Errorf("slots = %v, want the vendor's own free slots", slots.Slots)
	}
	client.ActingAs(&owner).Post("/vendor/appointments", phoneBooking(vendor, url.Values{"name": {"Nikos"}})).AssertRedirect("/appointments?tab=with-me")
}

func TestAnAppointmentWithoutAnAccountWorksEverywhere(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	browser := client.ActingAs(&owner)
	browser.Post("/vendor/appointments", phoneBooking(vendor, url.Values{"name": {"Nikos"}})).AssertRedirect("/appointments?tab=with-me")
	appointment, err := model.Query[models.Appointment]().WhereEq("vendor_id", vendor.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	emails := mailtest.New(client)

	// The calendar, the home page, a reminder run, a move, and closing it as not shown up never fail or tell anyone.
	calendar := browser.Get("/vendor/calendar?from=2027-03-08&to=2027-03-08").AssertOK().
		JSON[struct {
		Appointments []struct {
			Name string `json:"name"`
		} `json:"appointments"`
	}]()
	if len(calendar.Appointments) != 1 || calendar.Appointments[0].Name != "Nikos" {
		t.Errorf("calendar = %+v, want Nikos", calendar.Appointments)
	}
	client.Command("appointments:remind").AssertSuccessful()
	browser.Put(appointmentURL(appointment), url.Values{"starts_at": {slotB}}).AssertRedirect("/appointments?tab=with-me")
	client.TravelTo(slotAStart.Add(4 * time.Hour))
	browser.Put(outcomeURL(appointment), url.Values{"outcome": {"no_show"}}).AssertRedirect("/appointments?tab=with-me")
	client.AssertDatabaseHas("appointments", db.Values{"id": appointment.ID, "status": "no_show"})
	emails.AssertQueuedTimes[mails.AppointmentNotice](0)
}

// Three no-shows block a customer only when the customer made or confirmed them (R1 in the findings).
func TestAVendorCannotBlockSomeoneWithAppointmentsTheyNeverConfirmed(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	maria := callerWithPhone(t, client, vendor, callerPhone)
	browser := client.ActingAs(&owner)

	for _, slot := range []string{slotA, slotB, "2027-03-08T08:00:00Z"} {
		browser.Post("/vendor/appointments", phoneBooking(vendor, url.Values{"user_id": {strconv.FormatInt(maria.ID, 10)}, "starts_at": {slot}})).
			AssertRedirect("/appointments?tab=with-me")
	}
	client.TravelTo(slotAStart.Add(4 * time.Hour))

	appointments, err := model.Query[models.Appointment]().WhereEq("vendor_id", vendor.ID).OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, appointment := range appointments {
		browser.Put(outcomeURL(appointment), url.Values{"outcome": {"no_show"}}).AssertRedirect("/appointments?tab=with-me")
	}

	client.AssertDatabaseHas("users", db.Values{"id": maria.ID, "blocked_at": nil})
	if got := notificationsOf(t, client, maria); len(got) != 6 {
		t.Errorf("notifications = %d, want 3 booked and 3 no-show", len(got))
	}
}

func TestNoShowsTheCustomerConfirmedDoCountTowardBlocking(t *testing.T) {
	client := tests.New(t)
	// Two vendors report the no-shows: one vendor alone cannot block anyone.
	vendor := availableVendor(t, client)
	other := availableVendor(t, client)
	if err := model.Update(client.Context(), &other, db.Values{"country_id": vendor.CountryID}); err != nil {
		t.Fatal(err)
	}
	maria := callerWithPhone(t, client, vendor, callerPhone)
	slots := []struct {
		vendor models.Vendor
		at     string
	}{{vendor, slotA}, {vendor, slotB}, {other, "2027-03-08T08:00:00Z"}}

	for _, slot := range slots {
		owner := vendorOwner(t, client, slot.vendor)
		client.ActingAs(&owner).Post("/vendor/appointments", phoneBooking(slot.vendor, url.Values{"user_id": {strconv.FormatInt(maria.ID, 10)}, "starts_at": {slot.at}})).
			AssertRedirect("/appointments?tab=with-me")
	}

	appointments, err := model.Query[models.Appointment]().WhereEq("user_id", maria.ID).OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, appointment := range appointments {
		client.ActingAs(&maria).Put(appointmentURL(appointment)+"/confirmation", nil).AssertRedirect("/appointments?tab=by-me")
	}

	client.TravelTo(slotAStart.Add(4 * time.Hour))
	for i, appointment := range appointments {
		owner := vendorOwner(t, client, slots[i].vendor)
		client.ActingAs(&owner).Put(outcomeURL(appointment), url.Values{"outcome": {"no_show"}}).AssertRedirect("/appointments?tab=with-me")
	}

	blocked, err := model.Find[models.User](client.Context(), maria.ID)
	if err != nil || blocked.BlockedAt == nil {
		t.Errorf("Maria confirmed three appointments and missed them, but blocked_at = %v (%v)", blocked.BlockedAt, err)
	}
}
