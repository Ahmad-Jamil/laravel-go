package feature_test

import (
	"fmt"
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

func outcomeURL(appointment models.Appointment) string {
	return appointmentURL(appointment) + "/outcome"
}

// startedAppointment is a booked appointment of customer with the vendor, whose time has come.
func startedAppointment(t *testing.T, client *laraveltest.Client, vendor models.Vendor, customer models.User, startsAt string) models.Appointment {
	t.Helper()

	appointment := bookedFor(t, client, vendor, customer, startsAt)
	client.TravelTo(slotAStart.Add(3 * time.Hour))

	return appointment
}

func TestVendorsCloseAStartedAppointmentAsDone(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer := client.Create(factories.User)
	appointment := startedAppointment(t, client, vendor, customer, slotA)
	emails := mailtest.New(client)

	client.ActingAs(&owner).Put(outcomeURL(appointment), url.Values{"outcome": {"completed"}}).
		AssertRedirect("/appointments?tab=with-me")

	closed := reload(t, client, appointment)
	if closed.Status != models.AppointmentCompleted || closed.ClosedAt == nil {
		t.Errorf("appointment = %+v, want completed and closed", closed)
	}

	found := notificationsOf(t, client, customer)
	if len(found) != 1 || found[0].Type != models.NotificationCompleted || found[0].Audience != models.AudienceCustomer {
		t.Fatalf("notifications = %+v, want one completed for the customer", found)
	}

	emails.AssertQueuedTimes[mails.AppointmentNotice](1)
	emails.AssertQueued(func(m mails.AppointmentNotice, email mail.QueuedEmail) bool {
		return email.HasTo(customer.Email) && m.ReviewAppointmentID == appointment.ID &&
			m.Subject == "How was your appointment with "+vendor.Name+"?"
	})

	// Opening the notification leads to the review form of that appointment.
	client.ActingAs(&customer).Put(fmt.Sprintf("/notifications/%d/read", found[0].ID), nil).
		AssertRedirect(fmt.Sprintf("/appointments/%d/review", appointment.ID))
	client.AssertDatabaseHas("users", db.Values{"id": customer.ID, "blocked_at": nil})
}

func TestVendorsCloseAnAppointmentAsNotShownUp(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer := client.Create(factories.User)
	appointment := startedAppointment(t, client, vendor, customer, slotA)
	emails := mailtest.New(client)

	client.ActingAs(&owner).Put(outcomeURL(appointment), url.Values{"outcome": {"no_show"}}).
		AssertRedirect("/appointments?tab=with-me")

	client.AssertDatabaseHas("appointments", db.Values{"id": appointment.ID, "status": "no_show"})

	found := notificationsOf(t, client, customer)
	if len(found) != 1 || found[0].Type != models.NotificationNoShow || found[0].Data.V.NoShows != 1 || found[0].Data.V.Blocked {
		t.Fatalf("notifications = %+v, want one no-show, not blocked, counting 1", found)
	}
	emails.AssertQueued(func(m mails.AppointmentNotice, email mail.QueuedEmail) bool {
		return email.HasTo(customer.Email) && m.Subject == "Your appointment with "+vendor.Name+" was closed: not shown up"
	})
	client.AssertDatabaseHas("users", db.Values{"id": customer.ID, "blocked_at": nil})
}

func TestOnlyTheVendorMayCloseAnAppointmentAndOnlyOnce(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer := client.Create(factories.User)
	stranger := client.Create(factories.User)
	rival := vendorOwner(t, client, availableVendor(t, client))
	appointment := startedAppointment(t, client, vendor, customer, slotA)
	done := url.Values{"outcome": {"completed"}}

	client.ActingAs(&customer).Put(outcomeURL(appointment), done).AssertRedirect("/vendor")
	client.ActingAs(&stranger).Put(outcomeURL(appointment), done).AssertRedirect("/vendor")
	client.ActingAs(&rival).Put(outcomeURL(appointment), done).AssertNotFound()
	client.ActingAs(&owner).Put(outcomeURL(appointment), url.Values{"outcome": {"cancelled"}}).AssertInvalid("outcome")
	client.AssertDatabaseHas("appointments", db.Values{"id": appointment.ID, "status": "booked"})

	client.ActingAs(&owner).Put(outcomeURL(appointment), done).AssertRedirect("/appointments?tab=with-me")
	client.ActingAs(&owner).Put(outcomeURL(appointment), url.Values{"outcome": {"no_show"}}).AssertInvalid("outcome")
	client.AssertDatabaseHas("appointments", db.Values{"id": appointment.ID, "status": "completed"})
}

func TestAnAppointmentCannotBeClosedBeforeItStartsOrOnceCancelled(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer := client.Create(factories.User)
	future := bookedFor(t, client, vendor, customer, slotA) // now is the Monday a week before
	cancelled := bookedFor(t, client, vendor, customer, slotB)
	err := model.Update(client.Context(), &cancelled, db.Values{"status": models.AppointmentCancelled, "booked_starts_at": nil})
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&owner).Put(outcomeURL(future), url.Values{"outcome": {"no_show"}}).AssertInvalid("outcome")

	client.TravelTo(slotAStart.Add(3 * time.Hour))
	client.ActingAs(&owner).Put(outcomeURL(cancelled), url.Values{"outcome": {"completed"}}).AssertInvalid("outcome")
	client.AssertDatabaseHas("appointments", db.Values{"id": future.ID, "status": "booked"})
	client.AssertDatabaseHas("appointments", db.Values{"id": cancelled.ID, "status": "cancelled"})
}

// noShowsAtTwoVendors books three appointments for the customer, the first two at vendor a and the third at
// vendor b, and moves the clock past all of them.
func noShowsAtTwoVendors(t *testing.T, client *laraveltest.Client, customer models.User) (a, b models.Vendor, closed []models.Appointment) {
	t.Helper()

	a = availableVendor(t, client)
	b = availableVendor(t, client)
	closed = []models.Appointment{
		bookedFor(t, client, a, customer, slotA),
		bookedFor(t, client, a, customer, slotB),
		bookedFor(t, client, b, customer, "2027-03-08T08:00:00Z"),
	}
	client.TravelTo(slotAStart.Add(4 * time.Hour))

	return a, b, closed
}

func noShow(t *testing.T, client *laraveltest.Client, vendor models.Vendor, appointment models.Appointment) {
	t.Helper()

	owner := vendorOwner(t, client, vendor)
	client.ActingAs(&owner).Put(outcomeURL(appointment), url.Values{"outcome": {"no_show"}}).
		AssertRedirect("/appointments?tab=with-me")
}

func TestThirdNoShowAtASecondVendorBlocksTheCustomerWhoCanNoLongerLogIn(t *testing.T) {
	client := tests.New(t)
	customer := client.Create(factories.User)
	a, b, closed := noShowsAtTwoVendors(t, client, customer)
	emails := mailtest.New(client)

	noShow(t, client, a, closed[0])
	noShow(t, client, a, closed[1])
	client.AssertDatabaseHas("users", db.Values{"id": customer.ID, "blocked_at": nil})

	noShow(t, client, b, closed[2])

	blocked, err := model.Find[models.User](client.Context(), customer.ID)
	if err != nil {
		t.Fatal(err)
	}
	if blocked.BlockedAt == nil {
		t.Fatal("the customer was not blocked after the third no-show")
	}
	emails.AssertQueued(func(m mails.AppointmentNotice, email mail.QueuedEmail) bool {
		return email.HasTo(customer.Email) && m.Heading == "Appointment closed" &&
			m.Line == "Your appointment with "+b.Name+" on 2027-03-08 10:00 (Europe/Athens) was closed because you did not show up. You have not shown up to 3 appointments, so your account has been blocked."
	})

	// A blocked user cannot log in, and one with a session is logged out.
	client.NewBrowser().Post("/login", url.Values{"email": {customer.Email}, "password": {"password"}}).
		AssertInvalid("email").
		AssertGuest()
	client.WithoutRedirects().ActingAs(&blocked).Get("/appointments").AssertRedirect("/login")
}

func TestOneVendorAloneCannotBlockACustomer(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	slots := []string{slotA, slotB, "2027-03-08T08:00:00Z"}
	var appointments []models.Appointment
	for _, slot := range slots {
		appointments = append(appointments, bookedFor(t, client, vendor, customer, slot))
	}
	client.TravelTo(slotAStart.Add(4 * time.Hour))

	for _, appointment := range appointments {
		noShow(t, client, vendor, appointment)
	}

	client.AssertDatabaseHas("users", db.Values{"id": customer.ID, "blocked_at": nil})
	client.NewBrowser().Post("/login", url.Values{"email": {customer.Email}, "password": {"password"}}).AssertAuthenticatedAs(&customer)
}

func TestNoShowsAtADisabledVendorStillCount(t *testing.T) {
	client := tests.New(t)
	customer := client.Create(factories.User)
	a, b, closed := noShowsAtTwoVendors(t, client, customer)

	noShow(t, client, a, closed[0])
	noShow(t, client, a, closed[1])
	if err := model.Update(client.Context(), &a, db.Values{"status": models.VendorStatusDisabled}); err != nil {
		t.Fatal(err)
	}

	noShow(t, client, b, closed[2])

	blocked, err := model.Find[models.User](client.Context(), customer.ID)
	if err != nil {
		t.Fatal(err)
	}
	if blocked.BlockedAt == nil {
		t.Fatal("no-shows at a disabled vendor were not counted")
	}
}

func TestAnAppointmentCannotBeClosedAfterTheWindow(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer := client.Create(factories.User)
	late := bookedFor(t, client, vendor, customer, slotA)
	inTime := bookedFor(t, client, vendor, customer, slotB)
	noShowForm := url.Values{"outcome": {"no_show"}}

	client.TravelTo(slotAStart.Add(models.CloseWindow + time.Minute))
	client.ActingAs(&owner).Put(outcomeURL(late), noShowForm).AssertInvalid("outcome")
	client.AssertDatabaseHas("appointments", db.Values{"id": late.ID, "status": "booked"})

	client.TravelTo(inTime.StartsAt.Add(models.CloseWindow - time.Minute))
	client.ActingAs(&owner).Put(outcomeURL(inTime), noShowForm).AssertRedirect("/appointments?tab=with-me")
	client.AssertDatabaseHas("appointments", db.Values{"id": inTime.ID, "status": "no_show"})
}

func TestAdminsUnblockUsersWhoCanThenLogInAgain(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	other := client.Create(factories.User)
	user := client.Create(factories.User, func(u *models.User) {
		blocked := time.Now()
		u.BlockedAt = &blocked
	})

	client.ActingAs(&other).Get("/admin/blocked-users").AssertRedirect("/admin/login")
	actingAdmin(client, &boss).Get("/admin/blocked-users").AssertOK().AssertProp("users.0.email", user.Email)

	actingAdmin(client, &boss).Delete(fmt.Sprintf("/admin/blocked-users/%d", user.ID)).AssertRedirect("/admin/blocked-users")
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "blocked_at": nil})

	client.NewBrowser().Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticatedAs(&user)
}
