package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/listeners"
	"app/mails"
	"app/models"
	"app/tests"
)

// fullDay books all four slots of Monday 2027-03-08, each for a new customer, and returns the appointments.
func fullDay(t *testing.T, client *laraveltest.Client, vendor models.Vendor) []models.Appointment {
	t.Helper()

	var booked []models.Appointment
	for _, start := range []string{"2027-03-08T07:00:00Z", "2027-03-08T07:30:00Z", "2027-03-08T08:00:00Z", "2027-03-08T08:30:00Z"} {
		booked = append(booked, bookedFor(t, client, vendor, client.Create(factories.User), start))
	}

	return booked
}

func waitlistURL(vendor models.Vendor) string {
	return fmt.Sprintf("/vendors/%d/waitlist", vendor.ID)
}

func waiting(t *testing.T, client *laraveltest.Client, vendor models.Vendor, user models.User, day string) {
	t.Helper()

	entry := models.WaitlistEntry{VendorID: vendor.ID, UserID: user.ID, Date: day}
	if err := model.Create(client.Context(), &entry); err != nil {
		t.Fatal(err)
	}
}

func TestCustomersJoinTheWaitlistOfAFullDay(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	fullDay(t, client, vendor)
	waiter := client.Create(factories.User)

	client.ActingAs(&waiter).Post(waitlistURL(vendor), url.Values{"date": {"2027-03-08"}}).AssertRedirect(fmt.Sprintf("/vendors/%d", vendor.ID))

	client.AssertDatabaseHas("waitlist_entries", db.Values{"vendor_id": vendor.ID, "user_id": waiter.ID, "date": "2027-03-08", "notified_at": nil})
}

func TestTheWaitlistIsOnlyForDaysWithoutFreeTimes(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	waiter := client.Create(factories.User)

	client.ActingAs(&waiter).Post(waitlistURL(vendor), url.Values{"date": {"2027-03-08"}}).AssertInvalid("date")
	client.AssertDatabaseCount("waitlist_entries", 0)
}

func TestTheWaitlistRejectsPastDatesDuplicatesAndYourOwnVendor(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	fullDay(t, client, vendor)
	waiter := client.Create(factories.User)
	browser := client.ActingAs(&waiter)

	browser.Post(waitlistURL(vendor), url.Values{"date": {"2027-02-22"}}).AssertInvalid("date")
	browser.Post(waitlistURL(vendor), url.Values{"date": {"soon"}}).AssertInvalid("date")
	browser.Post(waitlistURL(vendor), url.Values{"date": {"2027-03-08"}}).AssertRedirect(fmt.Sprintf("/vendors/%d", vendor.ID))
	browser.Post(waitlistURL(vendor), url.Values{"date": {"2027-03-08"}}).AssertInvalid("date")
	client.ActingAs(&owner).Post(waitlistURL(vendor), url.Values{"date": {"2027-03-08"}}).AssertForbidden()

	client.AssertDatabaseCount("waitlist_entries", 1)
}

func TestACancellationTellsTheWaitingCustomers(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	booked := fullDay(t, client, vendor)
	first, second := client.Create(factories.User), client.Create(factories.User)
	waiting(t, client, vendor, first, "2027-03-08")
	waiting(t, client, vendor, second, "2027-03-08")
	elsewhere := client.Create(factories.User)
	waiting(t, client, vendor, elsewhere, "2027-03-15")
	emails := mailtest.New(client)

	client.ActingAs(&owner).Delete(appointmentURL(booked[0])).AssertRedirect("/appointments?tab=with-me")

	for _, waiter := range []models.User{first, second} {
		found := notificationsOf(t, client, waiter)
		if len(found) != 1 || found[0].Type != models.NotificationSlotFree || found[0].Audience != models.AudienceCustomer {
			t.Fatalf("notifications = %+v, want one free-time notice", found)
		}
		if found[0].Data.V.VendorID != vendor.ID || found[0].Data.V.StartsAt.Format("2006-01-02") != "2027-03-08" {
			t.Errorf("data = %+v", found[0].Data.V)
		}
		emails.AssertQueued(func(m mails.AppointmentNotice, email mail.QueuedEmail) bool {
			return email.HasTo(waiter.Email) && m.VendorID == vendor.ID
		})
	}
	if got := notificationsOf(t, client, elsewhere); len(got) != 0 {
		t.Errorf("a waiter for another day was told: %+v", got)
	}
}

func TestEachWaiterIsToldOnce(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	booked := fullDay(t, client, vendor)
	waiter := client.Create(factories.User)
	waiting(t, client, vendor, waiter, "2027-03-08")

	client.ActingAs(&owner).Delete(appointmentURL(booked[0])).AssertRedirect("/appointments?tab=with-me")
	client.ActingAs(&owner).Delete(appointmentURL(booked[1])).AssertRedirect("/appointments?tab=with-me")

	if got := notificationsOf(t, client, waiter); len(got) != 1 {
		t.Fatalf("notifications = %d, want 1", len(got))
	}
}

func TestAWaiterWhoAlreadyHasAnAppointmentThatDayIsNotTold(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	booked := fullDay(t, client, vendor)
	user, err := model.Query[models.User]().WhereEq("id", *booked[1].UserID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	waiting(t, client, vendor, user, "2027-03-08")

	client.ActingAs(&owner).Delete(appointmentURL(booked[0])).AssertRedirect("/appointments?tab=with-me")

	if got := notificationsOf(t, client, user); len(got) != 0 {
		t.Fatalf("a customer who holds a time that day was told: %+v", got)
	}
}

func TestMovingAnAppointmentToAnotherDayTellsTheOldDaysWaiters(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	booked := fullDay(t, client, vendor)
	waiter := client.Create(factories.User)
	waiting(t, client, vendor, waiter, "2027-03-08")

	client.ActingAs(&owner).Put(appointmentURL(booked[0]), url.Values{"starts_at": {"2027-03-15T07:00:00Z"}}).AssertRedirect("/appointments?tab=with-me")

	if got := notificationsOf(t, client, waiter); len(got) != 1 {
		t.Fatalf("notifications = %d, want 1", len(got))
	}
}

func TestNoOneIsToldWhenTheFreedTimeCannotBeBooked(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	booked := fullDay(t, client, vendor)
	waiter := client.Create(factories.User)
	waiting(t, client, vendor, waiter, "2027-03-08")
	// Online booking opens only two days ahead, so the freed time is not offered.
	if err := model.Update(client.Context(), &vendor, db.Values{"booking_horizon_days": 1}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&owner).Delete(appointmentURL(booked[0])).AssertRedirect("/appointments?tab=with-me")

	if got := notificationsOf(t, client, waiter); len(got) != 0 {
		t.Fatalf("a waiter was told of a time that is not offered: %+v", got)
	}
}

func TestWaitersLeaveTheListAndNobodyElsesEntryChanges(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	waiter, other := client.Create(factories.User), client.Create(factories.User)
	waiting(t, client, vendor, waiter, "2027-03-08")
	waiting(t, client, vendor, other, "2027-03-08")
	entry, err := model.Query[models.WaitlistEntry]().WhereEq("user_id", waiter.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/waitlist/%d", entry.ID)

	client.ActingAs(&other).Delete(path).AssertNotFound()
	client.AssertDatabaseCount("waitlist_entries", 2)

	client.ActingAs(&waiter).Delete(path).AssertRedirect(fmt.Sprintf("/vendors/%d", vendor.ID))
	client.AssertDatabaseCount("waitlist_entries", 1)
}

func TestPastWaitlistEntriesArePruned(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client) // the clock reads 2027-03-01
	waiter := client.Create(factories.User)
	waiting(t, client, vendor, waiter, "2027-02-20")
	waiting(t, client, vendor, waiter, "2027-03-08")

	client.Command("waitlist:prune").AssertSuccessful()

	client.AssertDatabaseCount("waitlist_entries", 1)
	client.AssertDatabaseHas("waitlist_entries", db.Values{"date": "2027-03-08"})
}

func TestWaitersWhoCannotBeToldDoNotUseUpTheBatch(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	booked := fullDay(t, client, vendor)
	long := addService(t, client, vendor, "Long", 120, 5000)
	for range 21 {
		entry := models.WaitlistEntry{VendorID: vendor.ID, UserID: client.Create(factories.User).ID, ServiceID: &long.ID, Date: "2027-03-08"}
		if err := model.Create(client.Context(), &entry); err != nil {
			t.Fatal(err)
		}
	}
	short := client.Create(factories.User)
	waiting(t, client, vendor, short, "2027-03-08")

	// Only a 30-minute time frees up, which none of the long waiters can use.
	client.ActingAs(&owner).Delete(appointmentURL(booked[0])).AssertRedirect("/appointments?tab=with-me")

	if got := notificationsOf(t, client, short); len(got) != 1 {
		t.Fatalf("the waiter after the 21 who could not be told got %d notices, want 1", len(got))
	}
}

func TestOneFreedTimeTellsAtMostTwentyWaiters(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	booked := fullDay(t, client, vendor)
	for range 25 {
		waiting(t, client, vendor, client.Create(factories.User), "2027-03-08")
	}

	client.ActingAs(&owner).Delete(appointmentURL(booked[0])).AssertRedirect("/appointments?tab=with-me")

	told, err := model.Query[models.WaitlistEntry]().WhereEq("vendor_id", vendor.ID).WhereNotNull("notified_at").Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if told != 20 {
		t.Fatalf("told = %d, want 20", told)
	}
}

func TestCancellingQueuesTheWaitlist(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	appointment := bookedFor(t, client, vendor, client.Create(factories.User), slotA)
	queued := queuetest.New(client)

	client.ActingAs(&owner).Delete(appointmentURL(appointment)).AssertRedirect("/appointments?tab=with-me")

	queued.AssertPushedTimes[listeners.TellWaitlist](1)
	queued.AssertPushed(func(job queuetest.Job[listeners.TellWaitlist]) bool {
		return job.Job.VendorID == vendor.ID && job.Job.Freed.Equal(slotAStart)
	})
	queued.AssertPushedTimes[listeners.RefreshVendorAvailability](1)
}

func TestTheWaitlistJobForADeletedVendorEndsQuietly(t *testing.T) {
	client := tests.New(t)

	if err := (listeners.TellWaitlist{VendorID: 999999, Freed: slotAStart}).Handle(client.Context()); err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
}

func TestTheWaitlistScanStopsAtItsLimit(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	// No free time that day is long enough for a three-hour service, so these waiters are passed over.
	long := addService(t, client, vendor, "Long job", 180, 0)
	for range 201 {
		entry := models.WaitlistEntry{VendorID: vendor.ID, UserID: client.Create(factories.User).ID, ServiceID: &long.ID, Date: "2027-03-08"}
		if err := model.Create(client.Context(), &entry); err != nil {
			t.Fatal(err)
		}
	}
	last := client.Create(factories.User)
	waiting(t, client, vendor, last, "2027-03-08")

	if err := (listeners.TellWaitlist{VendorID: vendor.ID, Freed: slotAStart}).Handle(client.Context()); err != nil {
		t.Fatal(err)
	}

	if got := notificationsOf(t, client, last); len(got) != 0 {
		t.Errorf("the waiter past the limit was told: %+v", got)
	}
}

func TestAWaiterForAWithdrawnServiceIsNotTold(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	booked := fullDay(t, client, vendor)
	service := addService(t, client, vendor, "Gone", 30, 0)
	if err := model.Update(client.Context(), &service, db.Values{"active": false}); err != nil {
		t.Fatal(err)
	}
	waiter := client.Create(factories.User)
	entry := models.WaitlistEntry{VendorID: vendor.ID, UserID: waiter.ID, ServiceID: &service.ID, Date: "2027-03-08"}
	if err := model.Create(client.Context(), &entry); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&owner).Delete(appointmentURL(booked[0])).AssertRedirect("/appointments?tab=with-me")

	if got := notificationsOf(t, client, waiter); len(got) != 0 {
		t.Errorf("notifications = %+v, want none for a withdrawn service", got)
	}
}

func TestACustomerCannotWaitForMoreThanTwentyDays(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	fullDay(t, client, vendor)
	waiter := client.Create(factories.User)

	for i := range 20 {
		waiting(t, client, vendor, waiter, mondayMorning.AddDate(0, 0, 10+i).Format("2006-01-02"))
	}

	client.ActingAs(&waiter).Post(waitlistURL(vendor), url.Values{"date": {"2027-03-08"}}).AssertInvalid("date")
	client.AssertDatabaseCount("waitlist_entries", 20)

	// A day that was told about no longer counts.
	if _, err := model.Query[models.WaitlistEntry]().WhereEq("user_id", waiter.ID).WhereEq("date", "2027-03-11").
		Update(client.Context(), db.Values{"notified_at": mondayMorning}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&waiter).Post(waitlistURL(vendor), url.Values{"date": {"2027-03-08"}}).AssertRedirect(fmt.Sprintf("/vendors/%d", vendor.ID))
}
