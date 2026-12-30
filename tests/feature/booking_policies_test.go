package feature_test

import (
	"context"
	"net/url"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// A Monday, 08:00 in Athens, an hour before the vendor opens.
var beforeOpening = time.Date(2027, 3, 8, 6, 0, 0, 0, time.UTC)

func TestMinimumNoticeHidesNearSlots(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	client.TravelTo(beforeOpening)

	if got := freeSlots(t, client, vendor, "2027-03-08"); len(got) != 4 {
		t.Fatalf("without a notice the day has %v", got)
	}

	if err := model.Update(client.Context(), &vendor, db.Values{"min_notice_minutes": 90}); err != nil {
		t.Fatal(err)
	}

	// 06:00 plus 90 minutes is 07:30: a slot that starts exactly then is still bookable.
	want := []string{"2027-03-08 07:30", "2027-03-08 08:00", "2027-03-08 08:30"}
	if got := freeSlots(t, client, vendor, "2027-03-08"); !equalStrings(got, want) {
		t.Fatalf("slots = %v, want %v", got, want)
	}
}

func TestHorizonIsPerVendor(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client) // the clock reads Monday 2027-03-01

	if got := freeSlots(t, client, vendor, "2027-03-15"); len(got) == 0 {
		t.Fatal("the default horizon of sixty days hides a day two weeks away")
	}

	if err := model.Update(client.Context(), &vendor, db.Values{"booking_horizon_days": 7}); err != nil {
		t.Fatal(err)
	}

	if got := freeSlots(t, client, vendor, "2027-03-15"); len(got) != 0 {
		t.Fatalf("a day beyond a seven day horizon is offered: %v", got)
	}
	if got := freeSlots(t, client, vendor, "2027-03-08"); len(got) == 0 {
		t.Fatal("a day inside a seven day horizon is not offered")
	}
}

func TestBufferSpacesSlots(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)

	if err := model.Update(client.Context(), &vendor, db.Values{"buffer_minutes": 15}); err != nil {
		t.Fatal(err)
	}

	// 30-minute appointments with 15 free minutes between them, and the last one still ends by 11:00.
	want := []string{"2027-03-08 07:00", "2027-03-08 07:45", "2027-03-08 08:30"}
	if got := freeSlots(t, client, vendor, "2027-03-08"); !equalStrings(got, want) {
		t.Fatalf("slots = %v, want %v", got, want)
	}
}

func TestChangingTheBufferNeverOffersASlotTooCloseToABooking(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	bookedFor(t, client, vendor, customer, "2027-03-08T07:30:00Z") // 09:30 to 10:00 in Athens

	if err := model.Update(client.Context(), &vendor, db.Values{"buffer_minutes": 15}); err != nil {
		t.Fatal(err)
	}

	// 07:00 would end when the booking starts, and 07:45 starts inside it: both are closer than 15 minutes.
	want := []string{"2027-03-08 08:30"}
	if got := freeSlots(t, client, vendor, "2027-03-08"); !equalStrings(got, want) {
		t.Fatalf("slots = %v, want %v", got, want)
	}
}

// dayBefore is 23 hours before slotA, which is 09:00 on the Monday in Athens.
var dayBefore = time.Date(2027, 3, 7, 8, 0, 0, 0, time.UTC)

func TestCustomersCannotCancelInsideTheCutoff(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	appointment := bookedFor(t, client, vendor, customer, slotA)
	if err := model.Update(client.Context(), &vendor, db.Values{"cancel_cutoff_minutes": 24 * 60}); err != nil {
		t.Fatal(err)
	}
	client.TravelTo(dayBefore)

	client.ActingAs(&customer).Delete(appointmentURL(appointment)).AssertInvalid("starts_at")

	if got := reload(t, client, appointment); got.Status != models.AppointmentBooked {
		t.Fatalf("status = %s, the cancellation went through", got.Status)
	}
}

func TestCustomersCannotRescheduleInsideTheCutoff(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	appointment := bookedFor(t, client, vendor, customer, slotA)
	if err := model.Update(client.Context(), &vendor, db.Values{"cancel_cutoff_minutes": 24 * 60}); err != nil {
		t.Fatal(err)
	}
	client.TravelTo(dayBefore)

	client.ActingAs(&customer).Put(appointmentURL(appointment), url.Values{"starts_at": {slotB}}).AssertInvalid("starts_at")

	if got := reload(t, client, appointment); !got.StartsAt.Equal(appointment.StartsAt) {
		t.Fatalf("starts_at = %v, the appointment moved", got.StartsAt)
	}
}

func TestCustomersChangeAppointmentsOutsideTheCutoff(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	appointment := bookedFor(t, client, vendor, customer, slotA)
	if err := model.Update(client.Context(), &vendor, db.Values{"cancel_cutoff_minutes": 12 * 60}); err != nil {
		t.Fatal(err)
	}
	client.TravelTo(dayBefore) // 23 hours before: the last 12 hours are closed, these are not

	client.ActingAs(&customer).Put(appointmentURL(appointment), url.Values{"starts_at": {slotB}}).AssertRedirect("/appointments?tab=by-me")
	client.ActingAs(&customer).Delete(appointmentURL(appointment)).AssertRedirect("/appointments?tab=by-me")
}

func TestVendorsChangeAppointmentsInsideTheirOwnCutoff(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer := client.Create(factories.User)
	moved := bookedFor(t, client, vendor, customer, slotA)
	cancelled := bookedFor(t, client, vendor, customer, "2027-03-08T08:00:00Z")
	if err := model.Update(client.Context(), &vendor, db.Values{"cancel_cutoff_minutes": 24 * 60}); err != nil {
		t.Fatal(err)
	}
	client.TravelTo(dayBefore)

	client.ActingAs(&owner).Put(appointmentURL(moved), url.Values{"starts_at": {slotB}}).AssertRedirect("/appointments?tab=with-me")
	client.ActingAs(&owner).Delete(appointmentURL(cancelled)).AssertRedirect("/appointments?tab=with-me")
}

func TestRaisingTheCutoffKeepsExistingAppointments(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	appointment := bookedFor(t, client, vendor, customer, slotA)
	client.TravelTo(dayBefore)

	if err := model.Update(client.Context(), &vendor, db.Values{"cancel_cutoff_minutes": 7 * 24 * 60, "min_notice_minutes": 7 * 24 * 60}); err != nil {
		t.Fatal(err)
	}

	if got := reload(t, client, appointment); got.Status != models.AppointmentBooked {
		t.Fatalf("status = %s, a policy change touched an existing appointment", got.Status)
	}
	client.ActingAs(&customer).Get("/appointments").
		AssertPropCount("booked_by_me.upcoming", 1).
		AssertProp("booked_by_me.upcoming.0.changes_closed", true)
}

func TestTheCustomersListSaysWhenChangesAreOpen(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	bookedFor(t, client, vendor, customer, slotA)
	client.TravelTo(dayBefore)

	client.ActingAs(&customer).Get("/appointments").AssertProp("booked_by_me.upcoming.0.changes_closed", false)
}

func TestVendorSettingsSaveThePolicies(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)

	client.ActingAs(&owner).Put("/vendor/settings", url.Values{
		"booking_enabled":       {"1"},
		"listed":                {"1"},
		"min_notice_minutes":    {"120"},
		"cancel_cutoff_minutes": {"1440"},
		"buffer_minutes":        {"15"},
		"booking_horizon_days":  {"30"},
	}).AssertRedirect("/vendor/settings")

	got := reloadVendor(t, client, vendor)
	if got.MinNoticeMinutes != 120 || got.CancelCutoffMinutes != 1440 || got.BufferMinutes != 15 || got.BookingHorizonDays != 30 {
		t.Fatalf("saved policies = %+v", got)
	}

	// A form that leaves the policies out keeps them.
	client.ActingAs(&owner).Put("/vendor/settings", url.Values{"booking_enabled": {"1"}, "listed": {"1"}}).AssertRedirect("/vendor/settings")
	if again := reloadVendor(t, client, vendor); again.BufferMinutes != 15 || again.BookingHorizonDays != 30 {
		t.Fatalf("policies after a form without them = %+v", again)
	}
}

func TestVendorSettingsRejectOutOfRangePolicies(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)

	for field, value := range map[string]int{
		"min_notice_minutes":    10081,
		"cancel_cutoff_minutes": -1,
		"buffer_minutes":        7,
		"booking_horizon_days":  0,
	} {
		client.ActingAs(&owner).Put("/vendor/settings", url.Values{field: {strconv.Itoa(value)}}).AssertInvalid(field)
	}
	client.ActingAs(&owner).Put("/vendor/settings", url.Values{"buffer_minutes": {"65"}}).AssertInvalid("buffer_minutes")
	client.ActingAs(&owner).Put("/vendor/settings", url.Values{"booking_horizon_days": {"366"}}).AssertInvalid("booking_horizon_days")
}

func reloadVendor(t *testing.T, client interface{ Context() context.Context }, vendor models.Vendor) models.Vendor {
	t.Helper()

	fresh, err := model.Query[models.Vendor]().WhereEq("id", vendor.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return fresh
}

func TestBufferStepsThroughTheDaylightSavingGap(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)

	// Athens skips 03:00 to 04:00 on Sunday 2027-03-28, so 01:00 to 05:00 holds only three real hours.
	workOn(t, client, vendor, 0, "01:00", "05:00")

	want := []string{
		"2027-03-27 23:00", "2027-03-27 23:30", "2027-03-28 00:00",
		"2027-03-28 00:30", "2027-03-28 01:00", "2027-03-28 01:30",
	}
	if got := freeSlots(t, client, vendor, "2027-03-28"); !equalStrings(got, want) {
		t.Fatalf("slots = %v, want %v", got, want)
	}

	if err := model.Update(client.Context(), &vendor, db.Values{"buffer_minutes": 15}); err != nil {
		t.Fatal(err)
	}

	want = []string{"2027-03-27 23:00", "2027-03-27 23:45", "2027-03-28 00:30", "2027-03-28 01:15"}
	if got := freeSlots(t, client, vendor, "2027-03-28"); !equalStrings(got, want) {
		t.Fatalf("slots with a buffer = %v, want %v", got, want)
	}
}
