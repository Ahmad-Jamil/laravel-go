package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheCalendarNeedsAnActiveVendor(t *testing.T) {
	client := tests.New(t)
	plain := client.Create(factories.User)
	pending := client.Create(factories.User)
	vendorWithStatus(t, client, pending, models.VendorStatusPending)

	client.GetJSON("/vendor/calendar?from=2027-03-08&to=2027-03-08").AssertStatus(http.StatusUnauthorized)
	client.ActingAs(&plain).Get("/vendor/calendar?from=2027-03-08&to=2027-03-08").AssertRedirect("/vendor")
	client.ActingAs(&pending).Get("/vendor/calendar?from=2027-03-08&to=2027-03-08").AssertRedirect("/vendor")
}

func TestTheCalendarListsOnlyTheVendorsBookedAppointmentsInTheRange(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer := client.Create(factories.User)

	inside := bookedFor(t, client, vendor, customer, "2027-03-08T08:00:00Z")
	later := bookedFor(t, client, vendor, customer, "2027-03-09T08:00:00Z")
	cancelled := bookedFor(t, client, vendor, customer, "2027-03-08T09:00:00Z")
	if err := model.Update(client.Context(), &cancelled, db.Values{"status": "cancelled", "booked_starts_at": nil}); err != nil {
		t.Fatal(err)
	}

	rival := vendorWithStatus2(t, client, client.Create(factories.User))
	bookedFor(t, client, rival, customer, "2027-03-08T08:00:00Z")

	day := client.ActingAs(&owner).GetJSON("/vendor/calendar?from=2027-03-08&to=2027-03-08")
	day.AssertOK().
		AssertJSONCount("appointments", 1).
		AssertJSONPath("appointments.0.id", float64(inside.ID)).
		AssertJSONPath("appointments.0.name", customer.Name).
		AssertJSONPath("timezone", "Europe/Athens").
		AssertJSONPath("slot_minutes", float64(30))

	both := client.ActingAs(&owner).GetJSON("/vendor/calendar?from=2027-03-08&to=2027-03-09")
	both.AssertJSONCount("appointments", 2).
		AssertJSONPath("appointments.0.id", float64(inside.ID)).
		AssertJSONPath("appointments.1.id", float64(later.ID))
}

func TestTheCalendarDaysAreTheVendorsLocalDays(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client) // Europe/Athens, two hours ahead of UTC in winter
	owner := vendorOwner(t, client, vendor)

	// 22:30 UTC is 00:30 the next day in Athens.
	lateNight := bookedFor(t, client, vendor, client.Create(factories.User), "2027-03-08T22:30:00Z")

	browser := client.ActingAs(&owner)
	browser.GetJSON("/vendor/calendar?from=2027-03-08&to=2027-03-08").AssertJSONCount("appointments", 0)
	browser.GetJSON("/vendor/calendar?from=2027-03-09&to=2027-03-09").
		AssertJSONCount("appointments", 1).
		AssertJSONPath("appointments.0.id", float64(lateNight.ID))
}

func TestTheCalendarReturnsTheHoursAndDaysOff(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client) // works Mondays 09:00 to 11:00
	owner := vendorOwner(t, client, vendor)
	for _, date := range []string{"2027-03-10", "2027-04-20"} {
		if err := model.Create(client.Context(), &models.VendorDayOff{VendorID: vendor.ID, Date: date}); err != nil {
			t.Fatal(err)
		}
	}

	client.ActingAs(&owner).GetJSON("/vendor/calendar?from=2027-03-08&to=2027-03-14").
		AssertOK().
		AssertJSONPath("hours.1.opens_at", "09:00").
		AssertJSONPath("hours.1.closes_at", "11:00").
		AssertJSONCount("days_off", 1).
		AssertJSONPath("days_off.0", "2027-03-10")
}

func TestTheCalendarRefusesBadRanges(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	browser := client.ActingAs(&owner)

	for name, query := range map[string]string{
		"nothing":      "",
		"not a date":   "?from=soon&to=later",
		"reversed":     "?from=2027-03-09&to=2027-03-08",
		"too long":     "?from=2027-03-01&to=2027-05-01",
		"only a start": "?from=2027-03-01",
	} {
		t.Run(name, func(t *testing.T) {
			if status := browser.GetJSON("/vendor/calendar" + query).Status; status < 400 || status >= 500 {
				t.Fatalf("status = %d, want a client error", status)
			}
		})
	}

	browser.GetJSON("/vendor/calendar?from=2027-02-01&to=2027-03-14").AssertOK() // 42 days
}

func TestTheCalendarShowsASplitShiftAsOneSpan(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client) // Mondays 09:00 to 11:00
	owner := vendorOwner(t, client, vendor)
	workOn(t, client, vendor, 1, "16:00", "20:00")

	client.ActingAs(&owner).GetJSON("/vendor/calendar?from=2027-03-08&to=2027-03-08").
		AssertOK().
		AssertJSONPath("hours.1.opens_at", "09:00").
		AssertJSONPath("hours.1.closes_at", "20:00")
}
