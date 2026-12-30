package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

const (
	slotA = "2027-03-08T07:00:00Z" // 09:00 in Athens
	slotB = "2027-03-08T07:30:00Z"
)

func bookURL(vendor models.Vendor) string {
	return fmt.Sprintf("/vendors/%d/appointments", vendor.ID)
}

func appointmentURL(appointment models.Appointment) string {
	return fmt.Sprintf("/appointments/%d", appointment.ID)
}

func bookedFor(t *testing.T, client *laraveltest.Client, vendor models.Vendor, user models.User, startsAt string) models.Appointment {
	t.Helper()

	start, err := time.Parse(time.RFC3339, startsAt)
	if err != nil {
		t.Fatal(err)
	}

	appointment := models.Appointment{
		VendorID: vendor.ID, UserID: &user.ID, BookedBy: models.BookedByUser, ConfirmedAt: &start,
		StartsAt: start, EndsAt: start.Add(30 * time.Minute),
		Status: models.AppointmentBooked, BookedStartsAt: &start,
	}
	if err := model.Create(client.Context(), &appointment); err != nil {
		t.Fatalf("creating an appointment: %v", err)
	}

	return appointment
}

func reload(t *testing.T, client *laraveltest.Client, appointment models.Appointment) models.Appointment {
	t.Helper()

	fresh, err := model.Query[models.Appointment]().WhereEq("id", appointment.ID).First(client.Context())
	if err != nil {
		t.Fatalf("reloading the appointment: %v", err)
	}

	return fresh
}

func TestGuestsCannotBook(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)

	client.Post(bookURL(vendor), url.Values{"starts_at": {slotA}}).AssertRedirect("/login")
	client.Get("/appointments").AssertRedirect("/login")
}

func TestUsersBookAFreeSlot(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)

	client.ActingAs(&customer).
		Post(bookURL(vendor), url.Values{"starts_at": {slotA}, "note": {"Leaking tap"}}).
		AssertRedirect("/appointments?tab=by-me")

	appointment, err := model.Query[models.Appointment]().WhereEq("vendor_id", vendor.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if appointment.UserID == nil || *appointment.UserID != customer.ID || appointment.Status != models.AppointmentBooked {
		t.Fatalf("appointment = %+v", appointment)
	}
	if got := appointment.StartsAt.UTC().Format(time.RFC3339); got != slotA {
		t.Fatalf("starts_at = %s", got)
	}
	if got := appointment.EndsAt.Sub(appointment.StartsAt); got != 30*time.Minute {
		t.Fatalf("length = %s", got)
	}
	if appointment.Note == nil || *appointment.Note != "Leaking tap" {
		t.Fatalf("note = %v", appointment.Note)
	}
}

func TestASlotCannotBeBookedTwice(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	first := client.Create(factories.User)
	second := client.Create(factories.User)

	client.ActingAs(&first).Post(bookURL(vendor), url.Values{"starts_at": {slotA}}).AssertRedirect("/appointments?tab=by-me")
	client.ActingAs(&second).Post(bookURL(vendor), url.Values{"starts_at": {slotA}}).AssertInvalid("starts_at")

	client.AssertDatabaseCount("appointments", 1)
}

func TestACancelledSlotCanBeBookedAgain(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	first := client.Create(factories.User)
	second := client.Create(factories.User)

	client.ActingAs(&first).Post(bookURL(vendor), url.Values{"starts_at": {slotA}})
	booked, err := model.Query[models.Appointment]().WhereEq("vendor_id", vendor.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&first).Delete(appointmentURL(booked)).AssertRedirect("/appointments?tab=by-me")

	client.ActingAs(&second).Post(bookURL(vendor), url.Values{"starts_at": {slotA}}).AssertRedirect("/appointments?tab=by-me")

	client.AssertDatabaseCount("appointments", 2)
	client.AssertDatabaseHas("appointments", db.Values{"user_id": second.ID, "status": "booked"})
	client.AssertDatabaseHas("appointments", db.Values{"user_id": first.ID, "status": "cancelled", "cancelled_by": "user"})
}

func TestUnavailableSlotsAreRejected(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	browser := client.ActingAs(&customer)

	dayOff := models.VendorDayOff{VendorID: vendor.ID, Date: "2027-03-15"}
	if err := model.Create(client.Context(), &dayOff); err != nil {
		t.Fatal(err)
	}

	for name, startsAt := range map[string]string{
		"outside the hours":    "2027-03-08T10:00:00Z",
		"between slots":        "2027-03-08T07:15:00Z",
		"on a weekday off":     "2027-03-09T07:00:00Z",
		"on a day off":         "2027-03-15T07:00:00Z",
		"in the past":          "2027-02-22T07:00:00Z",
		"beyond sixty days":    "2027-05-03T06:00:00Z",
		"not a time":           "tomorrow",
		"without a zone":       "2027-03-08T07:00:00",
		"an empty time":        "",
		"after the final slot": "2027-03-08T08:30:01Z",
	} {
		t.Run(name, func(t *testing.T) {
			browser.Post(bookURL(vendor), url.Values{"starts_at": {startsAt}}).AssertInvalid("starts_at")
		})
	}

	client.AssertDatabaseCount("appointments", 0)
}

func TestOnlyBookableVendorsAcceptBookings(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	browser := client.ActingAs(&customer)
	form := url.Values{"starts_at": {slotA}}

	for name, change := range map[string]db.Values{
		"booking disabled": {"booking_enabled": false},
		"pending":          {"status": models.VendorStatusPending},
		"disabled":         {"status": models.VendorStatusDisabled},
	} {
		t.Run(name, func(t *testing.T) {
			v := vendor
			if err := model.Update(client.Context(), &v, change); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				_ = model.Update(client.Context(), &v, db.Values{"booking_enabled": true, "status": models.VendorStatusActive})
			})

			browser.Post(bookURL(vendor), form).AssertNotFound()
			browser.Get(fmt.Sprintf("/vendors/%d/slots?date=2027-03-08", vendor.ID)).AssertNotFound()
		})
	}

	client.AssertDatabaseCount("appointments", 0)
}

func TestUsersCannotBookTheirOwnVendor(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)

	owner, err := model.Query[models.User]().WhereEq("id", vendor.UserID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&owner).Post(bookURL(vendor), url.Values{"starts_at": {slotA}}).AssertForbidden()
	client.AssertDatabaseCount("appointments", 0)
}

func TestSlotsForADayAreListed(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	bookedFor(t, client, vendor, client.Create(factories.User), slotB)

	response := client.GetJSON(fmt.Sprintf("/vendors/%d/slots?date=2027-03-08", vendor.ID))
	response.AssertOK().AssertJSONCount("slots", 3)
	response.AssertJSONPath("slots.0", slotA)

	client.GetJSON(fmt.Sprintf("/vendors/%d/slots?date=nonsense", vendor.ID)).AssertStatus(http.StatusBadRequest)
	client.GetJSON(fmt.Sprintf("/vendors/%d/slots", vendor.ID)).AssertStatus(http.StatusBadRequest)
}

func TestPublicSlotsAreThrottled(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	path := fmt.Sprintf("/vendors/%d/slots?date=2027-03-08", vendor.ID)

	for range 60 {
		client.GetJSON(path).AssertOK()
	}

	client.GetJSON(path).AssertStatus(http.StatusTooManyRequests)
}

func TestPublicSlotsBeyondTheHorizonAreEmptyWithoutLookingAtServices(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	if err := model.Update(client.Context(), &vendor, db.Values{"booking_horizon_days": 7}); err != nil {
		t.Fatal(err)
	}
	addService(t, client, vendor, "Cut", 30, 2000)

	// Inside the horizon a vendor with services needs one chosen, so the question is not answerable.
	client.GetJSON(fmt.Sprintf("/vendors/%d/slots?date=2027-03-08", vendor.ID)).AssertStatus(422)

	client.GetJSON(fmt.Sprintf("/vendors/%d/slots?date=2027-03-15", vendor.ID)).
		AssertOK().
		AssertJSONCount("slots", 0)
}

func TestThePublicSlotsOfAVendorWithoutATimezoneAreEmpty(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	if err := model.Update(client.Context(), &vendor, db.Values{"timezone": nil}); err != nil {
		t.Fatal(err)
	}

	client.GetJSON(fmt.Sprintf("/vendors/%d/slots?date=2027-03-08", vendor.ID)).AssertOK().AssertJSONCount("slots", 0)
}

func TestReschedulingToTheSameTimeChangesNothing(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	appointment := bookedFor(t, client, vendor, customer, slotA)

	client.ActingAs(&customer).Put(appointmentURL(appointment), url.Values{"starts_at": {slotA}}).AssertRedirect("/appointments?tab=by-me")

	got := reload(t, client, appointment)
	if got.StartsAt.UTC().Format(time.RFC3339) != slotA || got.Revision != 0 || got.Status != models.AppointmentBooked {
		t.Errorf("appointment = %+v, want it unchanged", got)
	}
}

func TestUsersRescheduleTheirOwnAppointments(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	other := client.Create(factories.User)
	mine := bookedFor(t, client, vendor, customer, slotA)
	theirs := bookedFor(t, client, vendor, other, "2027-03-08T08:00:00Z")

	browser := client.ActingAs(&customer)

	browser.Put(appointmentURL(mine), url.Values{"starts_at": {slotB}}).AssertRedirect("/appointments?tab=by-me")

	moved := reload(t, client, mine)
	if got := moved.StartsAt.UTC().Format(time.RFC3339); got != slotB {
		t.Fatalf("starts_at = %s", got)
	}
	if got := moved.EndsAt.UTC().Format(time.RFC3339); got != "2027-03-08T08:00:00Z" {
		t.Fatalf("ends_at = %s", got)
	}

	browser.Put(appointmentURL(mine), url.Values{"starts_at": {"2027-03-08T08:00:00Z"}}).AssertInvalid("starts_at")
	browser.Put(appointmentURL(theirs), url.Values{"starts_at": {slotA}}).AssertNotFound()

	if got := reload(t, client, theirs).StartsAt.UTC().Format(time.RFC3339); got != "2027-03-08T08:00:00Z" {
		t.Fatalf("someone else's appointment moved to %s", got)
	}
}

func TestVendorsRescheduleAppointmentsBookedWithThem(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	stranger := client.Create(factories.User)
	owner, err := model.Query[models.User]().WhereEq("id", vendor.UserID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	appointment := bookedFor(t, client, vendor, customer, slotA)

	client.ActingAs(&stranger).Put(appointmentURL(appointment), url.Values{"starts_at": {slotB}}).AssertNotFound()
	client.ActingAs(&owner).Put(appointmentURL(appointment), url.Values{"starts_at": {slotB}}).AssertRedirect("/appointments?tab=with-me")

	moved := reload(t, client, appointment)
	if got := moved.StartsAt.UTC().Format(time.RFC3339); got != slotB || moved.UserID == nil || *moved.UserID != customer.ID {
		t.Fatalf("appointment = %+v", moved)
	}
}

func TestUsersAndVendorsCancelAppointments(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	stranger := client.Create(factories.User)
	owner, err := model.Query[models.User]().WhereEq("id", vendor.UserID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	byUser := bookedFor(t, client, vendor, customer, slotA)
	byVendor := bookedFor(t, client, vendor, customer, slotB)

	client.ActingAs(&stranger).Delete(appointmentURL(byUser)).AssertNotFound()
	client.ActingAs(&customer).Delete(appointmentURL(byUser)).AssertRedirect("/appointments?tab=by-me")
	client.ActingAs(&owner).Delete(appointmentURL(byVendor)).AssertRedirect("/appointments?tab=with-me")

	if got := reload(t, client, byUser); got.Status != models.AppointmentCancelled || got.CancelledBy == nil || *got.CancelledBy != "user" || got.BookedStartsAt != nil {
		t.Fatalf("cancelled by the user: %+v", got)
	}
	if got := reload(t, client, byVendor); got.Status != models.AppointmentCancelled || got.CancelledBy == nil || *got.CancelledBy != "vendor" {
		t.Fatalf("cancelled by the vendor: %+v", got)
	}

	client.ActingAs(&customer).Delete(appointmentURL(byUser)).AssertNotFound()
}

func TestAnotherVendorCannotCancelAnAppointment(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	appointment := bookedFor(t, client, vendor, client.Create(factories.User), slotA)

	rival := client.Create(factories.User)
	vendorWithStatus2(t, client, rival)

	client.ActingAs(&rival).Delete(appointmentURL(appointment)).AssertNotFound()
	if got := reload(t, client, appointment); got.Status != models.AppointmentBooked {
		t.Fatalf("status = %s", got.Status)
	}
}

func TestUsersSeeTheirAppointments(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	other := client.Create(factories.User)

	bookedFor(t, client, vendor, customer, slotA)
	bookedFor(t, client, vendor, other, slotB)
	bookedFor(t, client, vendor, customer, "2027-02-22T07:00:00Z")
	cancelled := bookedFor(t, client, vendor, customer, "2027-03-08T08:00:00Z")
	if err := model.Update(client.Context(), &cancelled, db.Values{"status": "cancelled", "booked_starts_at": nil}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&customer).Get("/appointments").
		AssertOK().
		AssertPropCount("booked_by_me.upcoming", 1).
		AssertPropCount("booked_by_me.past", 2).
		AssertProp("booked_with_me", nil)
}

func TestVendorsSeeBothTheirOwnBookingsAndTheOnesMadeWithThem(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner, err := model.Query[models.User]().WhereEq("id", vendor.UserID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	bookedFor(t, client, vendor, client.Create(factories.User), slotA)
	bookedFor(t, client, vendor, client.Create(factories.User), slotB)

	rival := client.Create(factories.User)
	rivalVendor := vendorWithStatus2(t, client, rival)
	bookedFor(t, client, rivalVendor, client.Create(factories.User), slotA)
	bookedFor(t, client, rivalVendor, owner, slotB)

	client.ActingAs(&owner).Get("/appointments").
		AssertOK().
		AssertPropCount("booked_with_me.upcoming", 2).
		AssertPropCount("booked_with_me.past", 0).
		AssertPropCount("booked_by_me.upcoming", 1)

	client.Get("/appointments").AssertRedirect("/login")
}

func TestOnlyActiveVendorsHaveAppointmentsBookedWithThem(t *testing.T) {
	client := tests.New(t)
	customer := client.Create(factories.User)
	pending := client.Create(factories.User)
	vendorWithStatus(t, client, pending, models.VendorStatusPending)

	client.ActingAs(&customer).Get("/appointments").AssertProp("booked_with_me", nil)
	client.ActingAs(&pending).Get("/appointments").AssertProp("booked_with_me", nil)
}

func TestAVendorWithBookingOffCanStillMoveAnAppointment(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	appointment := bookedFor(t, client, vendor, client.Create(factories.User), slotA)
	if err := model.Update(client.Context(), &vendor, db.Values{"booking_enabled": false}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&owner).Put(appointmentURL(appointment), url.Values{"starts_at": {slotB}}).
		AssertRedirect("/appointments?tab=with-me")

	if got := reload(t, client, appointment); got.StartsAt.Format(time.RFC3339) != slotB {
		t.Errorf("starts at %s, want %s", got.StartsAt.Format(time.RFC3339), slotB)
	}
}

func TestACustomerCannotMoveWhenBookingIsOff(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	appointment := bookedFor(t, client, vendor, customer, slotA)
	if err := model.Update(client.Context(), &vendor, db.Values{"booking_enabled": false}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&customer).Put(appointmentURL(appointment), url.Values{"starts_at": {slotB}}).AssertNotFound()
}
