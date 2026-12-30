package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// The vendor pages ran 17 and 18 statements when each handler loaded the vendor, with its relationships,
// again after the middleware had. They now share the one the middleware loaded.
func TestVendorPagesLoadTheVendorOnce(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	browser := client.ActingAs(&owner)
	browser.Get("/vendor/settings").AssertOK() // warm up

	budgets := map[string]int{"/vendor/settings": 10, "/vendor/availability": 11}
	for path, budget := range budgets {
		before := questions(t, client)
		browser.Get(path).AssertOK()

		if ran := questions(t, client) - before; ran > budget {
			t.Errorf("%s ran %d statements, want at most %d", path, ran, budget)
		}
	}
}

// upcomingRows saves count booked appointments of the customer with the vendor, an hour apart, the first
// one after skip hours.
func upcomingRows(t *testing.T, client *laraveltest.Client, vendor models.Vendor, customer models.User, skip, count int) {
	t.Helper()

	start := mondayMorning.AddDate(0, 0, 7)
	rows := make([]models.Appointment, count)
	for i := range rows {
		startsAt := start.Add(time.Duration(skip+i) * time.Hour)
		seat := 1
		rows[i] = models.Appointment{
			VendorID: vendor.ID, UserID: &customer.ID, StartsAt: startsAt, EndsAt: startsAt.Add(30 * time.Minute),
			Status: models.AppointmentBooked, BookedStartsAt: &startsAt, Seat: &seat,
		}
	}
	if err := model.CreateMany(client.Context(), rows); err != nil {
		t.Fatal(err)
	}
}

func TestTheAppointmentsPageRunsTheSameStatementsWhateverTheNumberOfAppointments(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	browser := client.ActingAs(&customer)

	measure := func() int {
		before := questions(t, client)
		browser.Get("/appointments").AssertOK()

		return questions(t, client) - before
	}
	upcomingRows(t, client, vendor, customer, 0, 1)
	measure() // warm up
	few := measure()

	upcomingRows(t, client, vendor, customer, 1, 9)
	many := measure()

	if many > few {
		t.Fatalf("the page ran %d statements for 10 appointments and %d for 1: it grows with them", many, few)
	}
}

func TestAVendorsUpcomingListIsBounded(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer := client.Create(factories.User)
	upcomingRows(t, client, vendor, customer, 0, 202)

	client.ActingAs(&owner).Get("/appointments?tab=with-me&view=list").AssertOK().
		AssertPropCount("booked_with_me.upcoming", 200).
		AssertProp("booked_with_me.more_upcoming", true)
	client.ActingAs(&customer).Get("/appointments").AssertOK().AssertProp("booked_by_me.more_upcoming", true)
}

func TestBlockedUsersShowConfirmedNoShows(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	vendor := availableVendor(t, client)
	user := client.Create(factories.User, func(u *models.User) {
		blocked := time.Now()
		u.BlockedAt = &blocked
	})

	for i := range 4 {
		startsAt := mondayMorning.AddDate(0, 0, -30+i)
		confirmed := &startsAt
		if i == 0 {
			confirmed = nil // a no-show the customer never agreed to does not count
		}
		row := models.Appointment{
			VendorID: vendor.ID, UserID: &user.ID, StartsAt: startsAt, EndsAt: startsAt.Add(30 * time.Minute),
			Status: models.AppointmentNoShow, ConfirmedAt: confirmed,
		}
		if err := model.Create(client.Context(), &row); err != nil {
			t.Fatal(err)
		}
	}

	actingAdmin(client, &boss).Get("/admin/blocked-users").AssertOK().
		AssertProp("users.0.email", user.Email).
		AssertProp("users.0.no_shows", float64(3))
}
