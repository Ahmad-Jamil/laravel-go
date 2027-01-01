package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func historyPage(userID int64) string { return fmt.Sprintf("/admin/users/%d/appointments", userID) }

func appointmentPage(userID, appointmentID int64) string {
	return fmt.Sprintf("/admin/users/%d/appointments/%d", userID, appointmentID)
}

func TestHistoryListsTheUsersAppointmentsNewestFirst(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.AppointmentsView)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	vendor := availableVendor(t, client)
	first := bookedFor(t, client, vendor, user, "2027-03-08T07:00:00Z")
	second := bookedFor(t, client, vendor, user, "2027-03-09T07:00:00Z")
	bookedFor(t, client, vendor, other, "2027-03-10T07:00:00Z")

	actingAdmin(client, &staff).Get(historyPage(user.ID)).AssertOK().
		AssertInertia("admin/users/Show").
		AssertPropCount("history.data", 2).
		AssertProp("history.data.0.id", second.ID).
		AssertProp("history.data.1.id", first.ID).
		AssertProp("history.data.0.vendor_name", vendor.Name).
		AssertProp("history.data.0.vendor_id", vendor.ID)
}

func TestHistoryFiltersByStatus(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.AppointmentsView)
	user := client.Create(factories.User)
	vendor := availableVendor(t, client)
	bookedFor(t, client, vendor, user, "2027-03-08T07:00:00Z")
	done := bookedFor(t, client, vendor, user, "2027-03-09T07:00:00Z")
	if err := model.Update(client.Context(), &done, db.Values{"status": models.AppointmentCompleted}); err != nil {
		t.Fatal(err)
	}

	browser := actingAdmin(client, &staff)
	browser.Get(historyPage(user.ID)+"?status=completed").AssertOK().
		AssertPropCount("history.data", 1).
		AssertProp("history.data.0.id", done.ID).
		AssertProp("filters.status", "completed")
	browser.Get(historyPage(user.ID)+"?status=bogus").AssertOK().AssertPropCount("history.data", 2)
}

func TestAppointmentShowsFullDetailsAndTimeline(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.AppointmentsView)
	user := client.Create(factories.User)
	vendor := availableVendor(t, client)
	appointment := bookedFor(t, client, vendor, user, "2027-03-08T07:00:00Z")
	moved := time.Date(2027, 3, 9, 7, 0, 0, 0, time.UTC)
	old := appointment.StartsAt
	if err := model.Update(client.Context(), &appointment, db.Values{"note": "Bring the key", "service_name": "Boiler", "price_cents": 4500}); err != nil {
		t.Fatal(err)
	}
	for _, event := range []struct {
		action   string
		from, to *time.Time
	}{{models.EventBooked, nil, &old}, {models.EventRescheduled, &old, &moved}} {
		if err := models.RecordEvent(client.Context(), appointment.ID, models.ActorUser, event.action, event.from, event.to); err != nil {
			t.Fatal(err)
		}
	}
	review := models.Review{VendorID: vendor.ID, UserID: &user.ID, AppointmentID: &appointment.ID, Rating: 4, Status: "published", Body: new("Good")}
	if err := model.Create(client.Context(), &review); err != nil {
		t.Fatal(err)
	}

	page := actingAdmin(client, &staff).Get(appointmentPage(user.ID, appointment.ID)).AssertOK().
		AssertInertia("admin/users/Show").
		AssertProp("appointment.id", appointment.ID).
		AssertProp("appointment.vendor_name", vendor.Name).
		AssertProp("appointment.service_name", "Boiler").
		AssertProp("appointment.price_cents", 4500).
		AssertProp("appointment.note", "Bring the key").
		AssertProp("appointment.booked_by", models.BookedByUser).
		AssertProp("appointment.review.rating", 4).
		AssertProp("appointment.review.body", "Good").
		AssertPropCount("appointment.timeline", 2).
		AssertProp("appointment.timeline.0.action", models.EventBooked).
		AssertProp("appointment.timeline.1.action", models.EventRescheduled)
	page.AssertPropCount("history.data", 1)
}

func TestAppointmentOpensWithAPartialReload(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.AppointmentsView)
	user := client.Create(factories.User)
	appointment := bookedFor(t, client, availableVendor(t, client), user, "2027-03-08T07:00:00Z")

	actingAdmin(client, &staff).Get(appointmentPage(user.ID, appointment.ID)).AssertOK().
		ReloadOnly("appointment").
		AssertProp("appointment.id", appointment.ID).
		AssertPropMissing("person")
}

func TestAnotherUsersAppointmentIsNotFound(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.AppointmentsView)
	user, other := client.Create(factories.User), client.Create(factories.User)
	theirs := bookedFor(t, client, availableVendor(t, client), other, "2027-03-08T07:00:00Z")

	browser := actingAdmin(client, &staff)
	browser.Get(appointmentPage(user.ID, theirs.ID)).AssertNotFound()
	browser.Get(appointmentPage(user.ID, 999999)).AssertNotFound()
	browser.Get(historyPage(999999)).AssertNotFound()
}

func TestAppointmentWithoutEventsOrReview(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.AppointmentsView)
	user := client.Create(factories.User)
	appointment := bookedFor(t, client, availableVendor(t, client), user, "2027-03-08T07:00:00Z")

	actingAdmin(client, &staff).Get(appointmentPage(user.ID, appointment.ID)).AssertOK().
		AssertPropCount("appointment.timeline", 0).
		AssertProp("appointment.review", nil)
}

func TestHistoryNeedsAppointmentsView(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.UsersView)
	user := client.Create(factories.User)
	appointment := bookedFor(t, client, availableVendor(t, client), user, "2027-03-08T07:00:00Z")

	browser := actingAdmin(client, &staff)
	browser.Get(historyPage(user.ID)).AssertForbidden()
	browser.Get(appointmentPage(user.ID, appointment.ID)).AssertForbidden()
}
