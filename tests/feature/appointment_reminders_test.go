package feature_test

import (
	"net/url"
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

var slotAStart = time.Date(2027, 3, 8, 7, 0, 0, 0, time.UTC)

// remindedAppointment books slotA for customer, who asked for a reminder that many minutes before.
func remindedAppointment(t *testing.T, client *laraveltest.Client, vendor models.Vendor, customer models.User, minutes int) models.Appointment {
	t.Helper()

	appointment := bookedFor(t, client, vendor, customer, slotA)
	if err := model.Update(client.Context(), &appointment, db.Values{"reminder_minutes": minutes}); err != nil {
		t.Fatal(err)
	}

	return appointment
}

func remind(client *laraveltest.Client) {
	client.Command("appointments:remind").AssertSuccessful()
}

func TestUsersMayAskForAReminderWhenBooking(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	browser := client.ActingAs(&customer)

	browser.Post(bookURL(vendor), url.Values{"starts_at": {slotA}, "reminder_minutes": {"45"}}).
		AssertRedirect("/appointments?tab=by-me")
	browser.Post(bookURL(vendor), url.Values{"starts_at": {slotB}}).AssertRedirect("/appointments?tab=by-me")

	client.AssertDatabaseHas("appointments", db.Values{"starts_at": slotAStart, "reminder_minutes": 45})
	client.AssertDatabaseHas("appointments", db.Values{"starts_at": slotAStart.Add(30 * time.Minute), "reminder_minutes": nil})
}

func TestOnlyTheOfferedReminderTimesAreAccepted(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)

	client.ActingAs(&customer).
		Post(bookURL(vendor), url.Values{"starts_at": {slotA}, "reminder_minutes": {"20"}}).
		AssertInvalid("reminder_minutes")

	client.AssertDatabaseCount("appointments", 0)
}

func TestTheCustomerSeesOnlyTheirOwnReminder(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer := client.Create(factories.User)
	remindedAppointment(t, client, vendor, customer, 30)

	client.ActingAs(&customer).Get("/appointments").AssertProp("booked_by_me.upcoming.0.reminder_minutes", float64(30))
	client.ActingAs(&owner).Get("/appointments").AssertPropMissing("booked_with_me.upcoming.0.reminder_minutes")
}

func TestTheReminderIsSentOnceWhenItsTimeComes(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	appointment := remindedAppointment(t, client, vendor, customer, 30)
	emails := mailtest.New(client)

	client.TravelTo(slotAStart.Add(-31 * time.Minute))
	remind(client)
	emails.AssertQueuedTimes[mails.AppointmentNotice](0)

	client.TravelTo(slotAStart.Add(-30 * time.Minute))
	remind(client)
	remind(client)

	emails.AssertQueuedTimes[mails.AppointmentNotice](1)
	emails.AssertQueued(func(m mails.AppointmentNotice, email mail.QueuedEmail) bool {
		return email.HasTo(customer.Email) &&
			m.Subject == "Reminder: "+vendor.Name+", 2027-03-08 09:00 (Europe/Athens)"
	})
	if reloaded := reload(t, client, appointment); reloaded.RemindedAt == nil {
		t.Error("the reminder was not marked as sent")
	}
}

func TestNoReminderIsSentUnlessAskedForAndBooked(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	bookedFor(t, client, vendor, customer, slotA) // no reminder asked for
	cancelled := bookedFor(t, client, vendor, customer, slotB)
	err := model.Update(client.Context(), &cancelled, db.Values{
		"reminder_minutes": 60, "status": models.AppointmentCancelled, "booked_starts_at": nil,
	})
	if err != nil {
		t.Fatal(err)
	}
	emails := mailtest.New(client)

	// The first never asked for one, the second was cancelled.
	client.TravelTo(slotAStart.Add(-10 * time.Minute))
	remind(client)

	emails.AssertQueuedTimes[mails.AppointmentNotice](0)
}

func TestAReminderForAMovedAppointmentFollowsTheNewTime(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	appointment := remindedAppointment(t, client, vendor, customer, 30)
	emails := mailtest.New(client)

	client.TravelTo(slotAStart.Add(-20 * time.Minute))
	remind(client)
	emails.AssertQueuedTimes[mails.AppointmentNotice](1)

	// Moved to a later time, the reminder is owed again for it.
	later := slotB // half an hour later, so its reminder time is 07:00
	client.ActingAs(&customer).Put(appointmentURL(appointment), url.Values{"starts_at": {later}}).
		AssertRedirect("/appointments?tab=by-me")
	client.AssertDatabaseHas("appointments", db.Values{"id": appointment.ID, "reminded_at": nil})

	client.TravelTo(slotAStart)
	remind(client)
	emails.AssertQueuedTimes[mails.AppointmentNotice](3) // the move notice to the vendor, and the two reminders
}

func TestNoReminderIsSentForABookingMadeInsideItsWindow(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	client.TravelTo(slotAStart.Add(-20 * time.Minute))
	emails := mailtest.New(client)

	client.ActingAs(&customer).
		Post(bookURL(vendor), url.Values{"starts_at": {slotA}, "reminder_minutes": {"30"}}).
		AssertRedirect("/appointments?tab=by-me")
	emails.AssertQueuedTimes[mails.AppointmentNotice](1) // only the vendor's notice of the booking

	remind(client)

	emails.AssertQueuedTimes[mails.AppointmentNotice](1)
}
