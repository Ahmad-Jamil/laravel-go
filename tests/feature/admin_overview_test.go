package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestOverviewRequiresAdmin(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.NewBrowser().Get("/admin/overview").AssertRedirect("/admin/login")
	client.NewBrowser().ActingAs(&user).Get("/admin/overview").AssertRedirect("/admin/login")

	boss := admin(client)
	actingAdmin(client, &boss).Get("/admin/overview").AssertOK()
}

func TestOverviewCounts(t *testing.T) {
	client := tests.New(t)
	one := availableVendor(t, client)
	two := vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusActive)
	disabled := vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusActive)
	if err := model.Update(client.Context(), &disabled, db.Values{"status": models.VendorStatusDisabled}); err != nil {
		t.Fatal(err)
	}

	customer := client.Create(factories.User)
	bookedFor(t, client, one, customer, "2027-03-08T07:00:00Z")
	done := bookedFor(t, client, two, customer, "2027-03-09T07:00:00Z")
	closed(t, client, done, models.AppointmentCompleted)
	missed := bookedFor(t, client, one, customer, "2027-03-10T07:00:00Z")
	closed(t, client, missed, models.AppointmentNoShow)
	away := bookedFor(t, client, one, customer, "2027-03-11T07:00:00Z")
	closed(t, client, away, models.AppointmentCancelled, models.CancelledByVendor)
	bookedFor(t, client, one, customer, "2027-05-11T07:00:00Z") // outside the range

	boss := admin(client)
	actingAdmin(client, &boss).Get("/admin/overview?from=2027-03-01&to=2027-03-31").AssertOK().
		AssertProp("stats.booked", 1).
		AssertProp("stats.completed", 1).
		AssertProp("stats.no_show", 1).
		AssertProp("stats.cancelled", 1).
		AssertProp("stats.cancelled_by_vendor", 1).
		AssertProp("stats.no_show_rate", 0.5).
		AssertProp("totals.active_vendors", 2).
		AssertProp("totals.users", 4)
}

func TestTheOverviewUsesTheAdminsTimeZone(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	bookedFor(t, client, vendor, customer, "2027-03-10T22:30:00Z") // 11 March in Nicosia
	client.TravelTo(time.Date(2027, 3, 10, 23, 30, 0, 0, time.UTC))

	boss := admin(client)
	actingAdmin(client, &boss).Get("/admin/overview?from=2027-03-11&to=2027-03-11").AssertOK().
		AssertProp("stats.booked", 1).
		AssertProp("timezone", "Asia/Nicosia")
	actingAdmin(client, &boss).Get("/admin/overview?from=2027-03-10&to=2027-03-10").AssertOK().
		AssertProp("stats.booked", 0)
}
