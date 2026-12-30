package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func historyURL(appointment models.Appointment) string {
	return appointmentURL(appointment) + "/history"
}

// bookOnline books Monday 2027-03-08 09:30 Athens through the website and returns the appointment.
func bookOnline(t *testing.T, client *laraveltest.Client, vendor models.Vendor, customer models.User) models.Appointment {
	t.Helper()

	client.ActingAs(&customer).Post(fmt.Sprintf("/vendors/%d/appointments", vendor.ID), url.Values{"starts_at": {"2027-03-08T07:30:00Z"}}).
		AssertRedirect("/appointments?tab=by-me")

	appointment, err := model.Query[models.Appointment]().WhereEq("vendor_id", vendor.ID).OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return appointment
}

func TestHistoryRecordsBookRescheduleCancel(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer := client.Create(factories.User)
	appointment := bookOnline(t, client, vendor, customer)

	client.ActingAs(&customer).Put(appointmentURL(appointment), url.Values{"starts_at": {"2027-03-08T08:00:00Z"}}).AssertRedirect("/appointments?tab=by-me")
	client.ActingAs(&owner).Put(appointmentURL(appointment), url.Values{"starts_at": {"2027-03-08T08:30:00Z"}}).AssertRedirect("/appointments?tab=with-me")
	client.ActingAs(&customer).Delete(appointmentURL(appointment)).AssertRedirect("/appointments?tab=by-me")

	client.ActingAs(&owner).GetJSON(historyURL(appointment)).AssertOK().
		AssertJSONCount("events", 4).
		AssertJSONPath("events.0.action", "booked").
		AssertJSONPath("events.0.actor", "user").
		AssertJSONPath("events.0.new_starts_at", "2027-03-08T07:30:00Z").
		AssertJSONPath("events.1.action", "rescheduled").
		AssertJSONPath("events.1.actor", "user").
		AssertJSONPath("events.1.old_starts_at", "2027-03-08T07:30:00Z").
		AssertJSONPath("events.1.new_starts_at", "2027-03-08T08:00:00Z").
		AssertJSONPath("events.2.actor", "vendor").
		AssertJSONPath("events.2.new_starts_at", "2027-03-08T08:30:00Z").
		AssertJSONPath("events.3.action", "cancelled").
		AssertJSONPath("events.3.actor", "user")
}

func TestHistoryRecordsAVendorBookingAndTheOutcome(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	phoned := phoneCustomer(t, client, vendor, "Eleni Phoned", nil)
	appointment := bookedForPhoneCustomer(t, client, vendor, phoned, "2027-02-08T07:00:00Z")
	// An appointment made outside the website has no history until something happens to it.
	client.ActingAs(&owner).GetJSON(historyURL(appointment)).AssertOK().AssertJSONCount("events", 0)

	client.TravelTo(appointment.StartsAt.Add(time.Hour))
	client.ActingAs(&owner).Put(outcomeURL(appointment), url.Values{"outcome": {"no_show"}}).AssertRedirect("/appointments?tab=with-me")

	client.ActingAs(&owner).GetJSON(historyURL(appointment)).AssertOK().
		AssertJSONCount("events", 1).
		AssertJSONPath("events.0.action", "no_show").
		AssertJSONPath("events.0.actor", "vendor")
}

func TestHistorySurvivesCancellation(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer := client.Create(factories.User)
	appointment := bookOnline(t, client, vendor, customer)

	client.ActingAs(&owner).Delete(appointmentURL(appointment)).AssertRedirect("/appointments?tab=with-me")

	client.ActingAs(&customer).GetJSON(historyURL(appointment)).AssertOK().
		AssertJSONCount("events", 2).
		AssertJSONPath("events.1.action", "cancelled").
		AssertJSONPath("events.1.actor", "vendor")
	client.AssertDatabaseCount("appointment_events", 2)
}

func TestHistoryVisibleToBothPartiesOnly(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer := client.Create(factories.User)
	stranger := client.Create(factories.User)
	rival := vendorWithStatus2(t, client, client.Create(factories.User))
	rivalOwner := vendorOwner(t, client, rival)
	appointment := bookOnline(t, client, vendor, customer)

	client.ActingAs(&owner).GetJSON(historyURL(appointment)).AssertOK()
	client.ActingAs(&customer).GetJSON(historyURL(appointment)).AssertOK()
	client.ActingAs(&stranger).GetJSON(historyURL(appointment)).AssertNotFound()
	client.ActingAs(&rivalOwner).GetJSON(historyURL(appointment)).AssertNotFound()
	client.GetJSON(historyURL(appointment)).AssertUnauthorized()
}
