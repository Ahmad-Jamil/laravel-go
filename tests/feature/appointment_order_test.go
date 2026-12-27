package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAppointmentListsAreOrderedByDateAndTime(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)

	// Created out of order on purpose, so row order and id order differ from time order.
	late := bookedFor(t, client, vendor, customer, "2027-04-01T09:00:00Z")
	early := bookedFor(t, client, vendor, customer, "2027-03-01T15:00:00Z")
	sameDayLater := bookedFor(t, client, vendor, customer, "2027-03-01T16:00:00Z")
	middle := bookedFor(t, client, vendor, customer, "2027-03-15T08:00:00Z")

	cancelledSoon := bookedFor(t, client, vendor, customer, "2027-03-02T10:00:00Z")
	cancelledLate := bookedFor(t, client, vendor, customer, "2027-05-01T10:00:00Z")
	for _, a := range []*models.Appointment{&cancelledSoon, &cancelledLate} {
		if err := model.Update(client.Context(), a, db.Values{"status": "cancelled", "booked_starts_at": nil}); err != nil {
			t.Fatal(err)
		}
	}

	client.ActingAs(&customer).Get("/appointments").
		AssertProp("booked_by_me.upcoming.0.id", early.ID).
		AssertProp("booked_by_me.upcoming.1.id", sameDayLater.ID).
		AssertProp("booked_by_me.upcoming.2.id", middle.ID).
		AssertProp("booked_by_me.upcoming.3.id", late.ID).
		AssertPropCount("booked_by_me.upcoming", 4).
		AssertProp("booked_by_me.past.0.id", cancelledSoon.ID).
		AssertProp("booked_by_me.past.1.id", cancelledLate.ID).
		AssertPropCount("booked_by_me.past", 2)
}

func TestThePastListKeepsTheLatestAppointmentsInOrder(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)

	// 52 cancelled appointments, one a day: only the latest 50 are listed, earliest first.
	var days []models.Appointment
	for day := 1; day <= 52; day++ {
		start := time.Date(2027, 1, 1, 9, 0, 0, 0, time.UTC).AddDate(0, 0, day)
		a := bookedFor(t, client, vendor, customer, start.Format(time.RFC3339))
		if err := model.Update(client.Context(), &a, db.Values{"status": "cancelled", "booked_starts_at": nil}); err != nil {
			t.Fatal(err)
		}
		days = append(days, a)
	}

	client.ActingAs(&customer).Get("/appointments").
		AssertPropCount("booked_by_me.past", 50).
		AssertProp("booked_by_me.past.0.id", days[2].ID).
		AssertProp("booked_by_me.past.49.id", days[51].ID)
}

func TestVendorsStartOnTheirCustomersTab(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)

	browser := client.ActingAs(&owner)
	browser.Get("/appointments").AssertProp("tab", "with-me")
	browser.Get("/appointments?tab=with-me").AssertProp("tab", "with-me")
	browser.Get("/appointments?tab=by-me").AssertProp("tab", "by-me")
	browser.Get("/appointments?tab=nonsense").AssertProp("tab", "with-me")
}

func TestUsersWithoutAnActiveVendorHaveNoCustomerTab(t *testing.T) {
	client := tests.New(t)
	customer := client.Create(factories.User)
	pending := client.Create(factories.User)
	vendorWithStatus(t, client, pending, models.VendorStatusPending)

	for _, user := range []models.User{customer, pending} {
		client.ActingAs(&user).Get("/appointments?tab=with-me").
			AssertProp("tab", "by-me").
			AssertProp("booked_with_me", nil)
	}
}

func TestNotificationsOpenTheTabTheyAreAbout(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	asVendor := notificationFor(client, user)
	asCustomer := notificationFor(client, user, func(n *models.Notification) { n.Audience = models.AudienceCustomer })

	browser := client.ActingAs(&user)
	browser.Put(readURL(asVendor), nil).AssertRedirect("/appointments?tab=with-me")
	browser.Put(readURL(asCustomer), nil).AssertRedirect("/appointments?tab=by-me")
}

func TestVendorsChooseTheListOrTheCalendar(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer := client.Create(factories.User)

	browser := client.ActingAs(&owner)
	browser.Get("/appointments").AssertProp("view", "calendar")
	browser.Get("/appointments?view=list").AssertProp("view", "list")
	browser.Get("/appointments?view=calendar").AssertProp("view", "calendar")
	browser.Get("/appointments?view=nonsense").AssertProp("view", "calendar")

	// Users without an active vendor only ever have the list.
	client.ActingAs(&customer).Get("/appointments").AssertProp("view", "list")
	client.ActingAs(&customer).Get("/appointments?view=calendar").AssertProp("view", "list")
}

func TestVendorsStayOnTheirViewAfterMovingOrCancelling(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer := client.Create(factories.User)
	moved := bookedFor(t, client, vendor, customer, slotA)
	cancelled := bookedFor(t, client, vendor, customer, "2027-03-08T08:00:00Z")

	browser := client.ActingAs(&owner)
	browser.Put(appointmentURL(moved)+"?view=list", url.Values{"starts_at": {slotB}}).
		AssertRedirect("/appointments?tab=with-me&view=list")
	browser.Delete(appointmentURL(cancelled) + "?view=list").
		AssertRedirect("/appointments?tab=with-me&view=list")

	// The calendar is the default, so it needs no mark in the address.
	calendar := bookedFor(t, client, vendor, customer, "2027-03-08T08:30:00Z")
	browser.Delete(appointmentURL(calendar) + "?view=calendar").
		AssertRedirect("/appointments?tab=with-me")

	// Customers have no calendar, so the view is ignored for them.
	again := bookedFor(t, client, vendor, customer, "2027-03-08T09:00:00Z")
	client.ActingAs(&customer).Delete(appointmentURL(again) + "?view=list").
		AssertRedirect("/appointments?tab=by-me")
}
