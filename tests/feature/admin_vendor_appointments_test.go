package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func namedUser(client *laraveltest.Client, name string) models.User {
	return client.Create(factories.User, func(u *models.User) { u.Name = name })
}

func adminVendorHistory(vendorID int64) string {
	return fmt.Sprintf("/admin/vendors/%d/appointments", vendorID)
}

func TestVendorHistoryListsItsAppointments(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.VendorsView, models.AppointmentsView)
	vendor := availableVendor(t, client)
	other := vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusActive)
	maria := namedUser(client, "Maria Mine")
	first := bookedFor(t, client, vendor, maria, "2027-03-08T07:00:00Z")
	second := bookedFor(t, client, vendor, namedUser(client, "Nikos Theirs"), "2027-03-08T09:00:00Z")
	bookedFor(t, client, other, maria, "2027-03-08T08:00:00Z")
	phoned := phoneCustomer(t, client, vendor, "Eleni Phoned", nil)
	third := bookedForPhoneCustomer(t, client, vendor, phoned, "2027-03-08T10:00:00Z")

	page := actingAdmin(client, &staff).Get(adminVendorHistory(vendor.ID)).AssertOK().
		AssertInertia("admin/vendors/Show").
		AssertPropCount("history.data", 3).
		AssertProp("history.data.0.id", third.ID).
		AssertProp("history.data.0.customer_name", "Eleni P.").
		AssertProp("history.data.1.id", second.ID).
		AssertProp("history.data.1.customer_name", "Nikos T.").
		AssertProp("history.data.2.id", first.ID).
		AssertProp("history.data.2.customer_name", "Maria M.")
	if containsAny(page.Body, "Maria Mine", "Eleni Phoned") {
		t.Fatalf("the history shows full customer names: %s", page.Body)
	}

	actingAdmin(client, &staff).Get(adminVendorHistory(vendor.ID)+"?status=completed").AssertOK().AssertPropCount("history.data", 0)
}

func TestVendorAppointmentOfAnotherVendorIsNotFound(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.VendorsView, models.AppointmentsView)
	vendor := availableVendor(t, client)
	other := vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusActive)
	theirs := bookedFor(t, client, other, namedUser(client, "Maria Mine"), "2027-03-08T08:00:00Z")

	actingAdmin(client, &staff).Get(fmt.Sprintf("%s/%d", adminVendorHistory(vendor.ID), theirs.ID)).AssertNotFound()
}

func TestVendorAppointmentShowsTheTimeline(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.VendorsView, models.AppointmentsView)
	vendor := availableVendor(t, client)
	appointment := bookedFor(t, client, vendor, namedUser(client, "Maria Mine"), "2027-03-08T07:00:00Z")
	if err := models.RecordEvent(client.Context(), appointment.ID, models.ActorUser, models.EventBooked, nil, &appointment.StartsAt); err != nil {
		t.Fatal(err)
	}

	actingAdmin(client, &staff).Get(fmt.Sprintf("%s/%d", adminVendorHistory(vendor.ID), appointment.ID)).AssertOK().
		AssertInertia("admin/vendors/Show").
		AssertProp("appointment.id", appointment.ID).
		AssertProp("appointment.vendor_id", vendor.ID).
		AssertPropCount("appointment.timeline", 1).
		AssertProp("appointment.timeline.0.action", models.EventBooked)
}

func TestVendorHistoryNeedsAppointmentsView(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.VendorsView)
	vendor := availableVendor(t, client)
	appointment := bookedFor(t, client, vendor, namedUser(client, "Maria Mine"), "2027-03-08T07:00:00Z")

	browser := actingAdmin(client, &staff)
	browser.Get(adminVendorHistory(vendor.ID)).AssertForbidden()
	browser.Get(fmt.Sprintf("%s/%d", adminVendorHistory(vendor.ID), appointment.ID)).AssertForbidden()
	client.AssertDatabaseHas("appointments", db.Values{"id": appointment.ID})
}
