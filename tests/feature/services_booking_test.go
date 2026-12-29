package feature_test

import (
	"fmt"
	"net/url"
	"strconv"
	"sync"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

// addService gives the vendor a service of that many minutes and price in cents.
func addService(t *testing.T, client *laraveltest.Client, vendor models.Vendor, name string, minutes, cents int) models.VendorService {
	t.Helper()

	service := models.VendorService{VendorID: vendor.ID, Name: name, DurationMinutes: minutes, PriceCents: &cents, Active: true}
	if err := model.Create(client.Context(), &service); err != nil {
		t.Fatalf("creating a service: %v", err)
	}

	return service
}

func withService(service models.VendorService, fields url.Values) url.Values {
	fields.Set("service_id", strconv.FormatInt(service.ID, 10))

	return fields
}

func slotsFor(t *testing.T, client *laraveltest.Client, vendor models.Vendor, service models.VendorService, day string) []string {
	t.Helper()

	var body struct {
		Slots []string `json:"slots"`
	}
	path := fmt.Sprintf("/vendors/%d/slots?date=%s&service_id=%d", vendor.ID, day, service.ID)
	body = client.GetJSON(path).AssertOK().JSON[struct {
		Slots []string `json:"slots"`
	}]()

	return body.Slots
}

func TestSlotLengthFollowsTheService(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client) // Mondays 09:00 to 11:00, a slot every 30 minutes
	hour := addService(t, client, vendor, "Colour", 60, 5000)

	// A 60-minute appointment cannot start at 10:30, because it would end after closing.
	want := []string{"2027-03-08T07:00:00Z", "2027-03-08T07:30:00Z", "2027-03-08T08:00:00Z"}
	if got := slotsFor(t, client, vendor, hour, "2027-03-08"); !equalStrings(got, want) {
		t.Fatalf("slots = %v, want %v", got, want)
	}
}

func TestAServiceIsRequiredWhenTheVendorHasServices(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	addService(t, client, vendor, "Cut", 30, 2000)
	customer := client.Create(factories.User)

	client.ActingAs(&customer).Post(bookURL(vendor), url.Values{"starts_at": {slotA}}).AssertInvalid("service_id")
	client.AssertDatabaseCount("appointments", 0)
	client.GetJSON(fmt.Sprintf("/vendors/%d/slots?date=2027-03-08", vendor.ID)).AssertStatus(422)
}

func TestAServiceOfAnotherVendorOrAnInactiveOneIsRejected(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	addService(t, client, vendor, "Cut", 30, 2000)
	retired := addService(t, client, vendor, "Old cut", 30, 1000)
	if err := model.Update(client.Context(), &retired, db.Values{"active": false}); err != nil {
		t.Fatal(err)
	}
	rival := vendorWithStatus2(t, client, client.Create(factories.User))
	theirs := addService(t, client, rival, "Rival cut", 30, 1000)
	customer := client.Create(factories.User)
	browser := client.ActingAs(&customer)

	browser.Post(bookURL(vendor), withService(theirs, url.Values{"starts_at": {slotA}})).AssertInvalid("service_id")
	browser.Post(bookURL(vendor), withService(retired, url.Values{"starts_at": {slotA}})).AssertInvalid("service_id")
	client.AssertDatabaseCount("appointments", 0)
}

func TestAServiceIsRejectedForAVendorWithoutServices(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	rival := vendorWithStatus2(t, client, client.Create(factories.User))
	theirs := addService(t, client, rival, "Rival cut", 30, 1000)
	customer := client.Create(factories.User)

	client.ActingAs(&customer).Post(bookURL(vendor), withService(theirs, url.Values{"starts_at": {slotA}})).AssertInvalid("service_id")
}

func TestBookingAServiceStoresItsLengthPriceAndName(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	hour := addService(t, client, vendor, "Colour", 60, 5000)
	customer := client.Create(factories.User)

	client.ActingAs(&customer).Post(bookURL(vendor), withService(hour, url.Values{"starts_at": {slotA}})).
		AssertRedirect("/appointments?tab=by-me")

	client.AssertDatabaseHas("appointments", db.Values{
		"vendor_id": vendor.ID, "service_id": hour.ID, "service_name": "Colour", "price_cents": 5000,
		"starts_at": slotAStart, "ends_at": slotAStart.Add(time.Hour),
	})

	// Changing the service later does not change what was booked.
	if err := model.Update(client.Context(), &hour, db.Values{"price_cents": 9000, "name": "Colour and cut"}); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("appointments", db.Values{"vendor_id": vendor.ID, "service_name": "Colour", "price_cents": 5000})
}

func TestAnOverlappingBookingOfAnotherLengthIsRejected(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	hour := addService(t, client, vendor, "Colour", 60, 5000)
	half := addService(t, client, vendor, "Cut", 30, 2000)
	first, second := client.Create(factories.User), client.Create(factories.User)

	client.ActingAs(&first).Post(bookURL(vendor), withService(hour, url.Values{"starts_at": {slotA}})).AssertRedirect("/appointments?tab=by-me")
	// 07:30 is not the start of the hour, but it is inside it.
	client.ActingAs(&second).Post(bookURL(vendor), withService(half, url.Values{"starts_at": {slotB}})).AssertInvalid("starts_at")

	client.AssertDatabaseCount("appointments", 1)
}

func TestBookingsThatOnlyTouchAreAllowed(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	hour := addService(t, client, vendor, "Colour", 60, 5000)
	half := addService(t, client, vendor, "Cut", 30, 2000)
	first, second := client.Create(factories.User), client.Create(factories.User)

	client.ActingAs(&first).Post(bookURL(vendor), withService(hour, url.Values{"starts_at": {slotA}})).AssertRedirect("/appointments?tab=by-me")
	client.ActingAs(&second).Post(bookURL(vendor), withService(half, url.Values{"starts_at": {"2027-03-08T08:00:00Z"}})).AssertRedirect("/appointments?tab=by-me")
}

func TestTheBufferCountsWhenServicesOverlap(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	hour := addService(t, client, vendor, "Colour", 60, 5000)
	half := addService(t, client, vendor, "Cut", 30, 2000)
	if err := model.Update(client.Context(), &vendor, db.Values{"buffer_minutes": 15}); err != nil {
		t.Fatal(err)
	}
	customer := client.Create(factories.User)
	bookedService(t, client, vendor, customer, hour, slotA) // 07:00 to 08:00, then 15 minutes free

	// Slots start every 45 minutes: 07:00 and 07:45 are too close, 08:30 is fine.
	if got := slotsFor(t, client, vendor, half, "2027-03-08"); !equalStrings(got, []string{"2027-03-08T08:30:00Z"}) {
		t.Fatalf("slots = %v", got)
	}
}

// bookedService creates a booked appointment of the service, as a customer would have made it.
func bookedService(t *testing.T, client *laraveltest.Client, vendor models.Vendor, user models.User, service models.VendorService, startsAt string) models.Appointment {
	t.Helper()

	start, err := time.Parse(time.RFC3339, startsAt)
	if err != nil {
		t.Fatal(err)
	}
	appointment := models.Appointment{
		VendorID: vendor.ID, UserID: &user.ID, BookedBy: models.BookedByUser, ConfirmedAt: &start,
		StartsAt: start, EndsAt: start.Add(time.Duration(service.DurationMinutes) * time.Minute),
		Status: models.AppointmentBooked, BookedStartsAt: &start,
		ServiceID: &service.ID, ServiceName: &service.Name, PriceCents: service.PriceCents,
	}
	if err := model.Create(client.Context(), &appointment); err != nil {
		t.Fatal(err)
	}

	return appointment
}

func TestMovingAnAppointmentKeepsItsLengthAndMayOverlapItsOldTime(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	hour := addService(t, client, vendor, "Colour", 60, 5000)
	customer := client.Create(factories.User)
	appointment := bookedService(t, client, vendor, customer, hour, slotA)

	// 07:30 to 08:30 overlaps the appointment's own 07:00 to 08:00.
	client.ActingAs(&customer).Put(appointmentURL(appointment), url.Values{"starts_at": {slotB}}).AssertRedirect("/appointments?tab=by-me")

	moved := reload(t, client, appointment)
	if got := moved.EndsAt.Sub(moved.StartsAt); got != time.Hour {
		t.Fatalf("length after the move = %v, want 1h", got)
	}
}

func TestMovingIntoAnotherAppointmentIsRejected(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	hour := addService(t, client, vendor, "Colour", 60, 5000)
	first, second := client.Create(factories.User), client.Create(factories.User)
	bookedService(t, client, vendor, first, hour, slotA)
	mine := bookedService(t, client, vendor, second, addService(t, client, vendor, "Cut", 30, 2000), "2027-03-08T08:30:00Z")

	// 08:00 to 08:30 is free, but a 30-minute move to 07:30 lands inside the first hour.
	client.ActingAs(&second).Put(appointmentURL(mine), url.Values{"starts_at": {slotB}}).AssertInvalid("starts_at")
}

func TestConcurrentOverlappingBookingsLetOnlyOneThrough(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	hour := addService(t, client, vendor, "Colour", 60, 5000)
	half := addService(t, client, vendor, "Cut", 30, 2000)

	// The test database is one transaction on one connection, so the two bookings take turns and this proves
	// that overlapping bookings started together leave exactly one. It cannot show the row lock itself, which
	// matters between connections.
	for week := range 8 {
		monday := time.Date(2027, 3, 8, 7, 0, 0, 0, time.UTC).AddDate(0, 0, 7*week)
		first, second := client.Create(factories.User), client.Create(factories.User)

		var wg sync.WaitGroup
		errs := make([]error, 2)
		wg.Add(2)
		go func() {
			defer wg.Done()
			errs[0] = actions.BookAppointment(db.Concurrent(client.Context()), vendor, first.ID, &hour, monday, nil, nil)
		}()
		go func() {
			defer wg.Done()
			errs[1] = actions.BookAppointment(db.Concurrent(client.Context()), vendor, second.ID, &half, monday.Add(30*time.Minute), nil, nil)
		}()
		wg.Wait()

		won := 0
		for _, err := range errs {
			if err == nil {
				won++
			} else if err != actions.ErrSlotTaken {
				t.Fatalf("week %d: unexpected error %v", week, err)
			}
		}
		if won != 1 {
			t.Fatalf("week %d: %d bookings succeeded (%v), want exactly one", week, won, errs)
		}
	}

	client.AssertDatabaseCount("appointments", 8)
}

func TestVendorsBookAServiceForACustomerWhoPhoned(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	hour := addService(t, client, vendor, "Colour", 60, 5000)
	browser := client.ActingAs(&owner)

	browser.Post("/vendor/appointments", phoneBooking(vendor, url.Values{"name": {"Nikos Walk-in"}})).AssertInvalid("service_id")

	browser.Post("/vendor/appointments", phoneBooking(vendor, withService(hour, url.Values{"name": {"Nikos Walk-in"}}))).
		AssertRedirect("/appointments?tab=with-me")
	client.AssertDatabaseHas("appointments", db.Values{"service_id": hour.ID, "ends_at": slotAStart.Add(time.Hour), "price_cents": 5000})

	browser.GetJSON(fmt.Sprintf("/vendor/slots?date=2027-03-08&service_id=%d", hour.ID)).AssertOK().
		AssertJSONPath("slots.0", "2027-03-08T08:00:00Z")
}

func TestListsShowTheService(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	hour := addService(t, client, vendor, "Colour", 60, 5000)
	customer := client.Create(factories.User)
	bookedService(t, client, vendor, customer, hour, slotA)

	client.ActingAs(&customer).Get("/appointments").AssertProp("booked_by_me.upcoming.0.service", "Colour")
	client.ActingAs(&owner).Get("/appointments").AssertProp("booked_with_me.upcoming.0.service", "Colour")
}

func TestSlotsForAMoveUseTheAppointmentsLengthAndIgnoreItself(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	hour := addService(t, client, vendor, "Colour", 60, 5000)
	customer, stranger := client.Create(factories.User), client.Create(factories.User)
	appointment := bookedService(t, client, vendor, customer, hour, slotA) // 07:00 to 08:00

	path := fmt.Sprintf("/vendors/%d/slots?date=2027-03-08&appointment_id=%d", vendor.ID, appointment.ID)

	// Its own hour is free to move within, and no service is needed.
	want := []string{"2027-03-08T07:00:00Z", "2027-03-08T07:30:00Z", "2027-03-08T08:00:00Z"}
	for name, user := range map[string]models.User{"customer": customer, "vendor": owner} {
		got := client.ActingAs(&user).GetJSON(path).AssertOK().JSON[struct {
			Slots []string `json:"slots"`
		}]().Slots
		if !equalStrings(got, want) {
			t.Errorf("%s sees %v, want %v", name, got, want)
		}
	}

	// Someone else's appointment id does nothing, so without a service the vendor's services are asked for.
	client.ActingAs(&stranger).GetJSON(path).AssertStatus(422)
}
