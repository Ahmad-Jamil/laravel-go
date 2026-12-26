package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/eventtest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/events"
	"app/models"
	"app/tests"
)

func TestNotificationsStoreFactsAndCountUnread(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	owner := client.Create(factories.User)
	other := client.Create(factories.User)

	older := client.Create(factories.Notification, func(n *models.Notification) {
		n.UserID = owner.ID
		n.CreatedAt = time.Now().Add(-time.Hour)
	})
	newer := client.Create(factories.Notification, func(n *models.Notification) {
		n.UserID = owner.ID
		n.Type = models.NotificationRescheduled
	})
	client.Create(factories.Notification.State(factories.Read), func(n *models.Notification) { n.UserID = owner.ID })
	client.Create(factories.Notification, func(n *models.Notification) { n.UserID = other.ID })

	unread, err := models.UnreadNotificationCount(ctx, owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	if unread != 2 {
		t.Errorf("unread = %d, want 2", unread)
	}

	latest, err := models.LatestNotifications(ctx, owner.ID, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(latest) != 2 || latest[0].ID == older.ID {
		t.Fatalf("latest = %+v, want 2 newest first without the oldest %d", latest, older.ID)
	}

	stored, err := model.Find[models.Notification](ctx, newer.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.CreatedAt.IsZero() || stored.UpdatedAt.IsZero() {
		t.Error("created_at and updated_at were not filled in")
	}
	if got := stored.Data.V.Timezone; got != "Europe/Athens" {
		t.Errorf("data timezone = %q, want Europe/Athens", got)
	}
}

func vendorOwner(t *testing.T, client *laraveltest.Client, vendor models.Vendor) models.User {
	t.Helper()

	owner, err := model.Find[models.User](client.Context(), vendor.UserID)
	if err != nil {
		t.Fatal(err)
	}

	return owner
}

func TestBookingRaisesAnEvent(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	dispatched := eventtest.New(client)

	client.ActingAs(&customer).Post(bookURL(vendor), url.Values{"starts_at": {slotA}}).AssertRedirect("/appointments?tab=by-me")

	booked, err := model.Query[models.Appointment]().WhereEq("vendor_id", vendor.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	dispatched.AssertDispatchedTimes[events.AppointmentBooked](1)
	dispatched.AssertDispatched(func(e events.AppointmentBooked) bool { return e.AppointmentID == booked.ID })
}

func TestReschedulingRaisesAnEventNamingWhoMovedIt(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	owner := vendorOwner(t, client, vendor)
	appointment := bookedFor(t, client, vendor, customer, slotA)
	dispatched := eventtest.New(client)

	client.ActingAs(&customer).Put(appointmentURL(appointment), url.Values{"starts_at": {slotB}}).AssertRedirect("/appointments?tab=by-me")
	client.ActingAs(&owner).Put(appointmentURL(appointment), url.Values{"starts_at": {slotA}}).AssertRedirect("/appointments?tab=with-me")

	dispatched.AssertDispatchedTimes[events.AppointmentRescheduled](2)
	dispatched.AssertDispatched(func(e events.AppointmentRescheduled) bool {
		return e.AppointmentID == appointment.ID && e.By == models.ByUser && e.OldStartsAt.Format(time.RFC3339) == slotA
	})
	dispatched.AssertDispatched(func(e events.AppointmentRescheduled) bool {
		return e.AppointmentID == appointment.ID && e.By == models.ByVendor && e.OldStartsAt.Format(time.RFC3339) == slotB
	})
}

func TestCancellingRaisesAnEventNamingWhoCancelled(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	owner := vendorOwner(t, client, vendor)
	byUser := bookedFor(t, client, vendor, customer, slotA)
	byVendor := bookedFor(t, client, vendor, customer, slotB)
	dispatched := eventtest.New(client)

	client.ActingAs(&customer).Delete(appointmentURL(byUser)).AssertRedirect("/appointments?tab=by-me")
	client.ActingAs(&owner).Delete(appointmentURL(byVendor)).AssertRedirect("/appointments?tab=with-me")

	dispatched.AssertDispatchedTimes[events.AppointmentCancelled](2)
	dispatched.AssertDispatched(func(e events.AppointmentCancelled) bool {
		return e.AppointmentID == byUser.ID && e.By == models.ByUser
	})
	dispatched.AssertDispatched(func(e events.AppointmentCancelled) bool {
		return e.AppointmentID == byVendor.ID && e.By == models.ByVendor
	})
}

func TestRefusedChangesRaiseNoEvent(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	stranger := client.Create(factories.User)
	appointment := bookedFor(t, client, vendor, customer, slotA)
	bookedFor(t, client, vendor, client.Create(factories.User), slotB)
	dispatched := eventtest.New(client)

	browser := client.ActingAs(&customer)
	browser.Post(bookURL(vendor), url.Values{"starts_at": {slotB}}).AssertInvalid("starts_at")
	browser.Put(appointmentURL(appointment), url.Values{"starts_at": {slotB}}).AssertInvalid("starts_at")
	client.ActingAs(&stranger).Put(appointmentURL(appointment), url.Values{"starts_at": {slotA}}).AssertNotFound()
	client.ActingAs(&stranger).Delete(appointmentURL(appointment)).AssertNotFound()

	dispatched.AssertNotDispatched[events.AppointmentBooked]()
	dispatched.AssertNotDispatched[events.AppointmentRescheduled]()
	dispatched.AssertNotDispatched[events.AppointmentCancelled]()
}
