package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// shop is an active vendor that opens on the given weekdays (0 is Sunday) from 09:00 to 17:00 in Athens.
// The clock reads Monday 2027-03-01 10:00 there.
func shop(t *testing.T, client *laraveltest.Client, name string, weekdays ...int) models.Vendor {
	t.Helper()

	client.TravelTo(mondayMorning)
	vendor := vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusActive)
	err := model.Update(client.Context(), &vendor, db.Values{
		"name": name, "timezone": "Europe/Athens", "slot_minutes": 30, "booking_enabled": true,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, weekday := range weekdays {
		workOn(t, client, vendor, weekday, "09:00", "17:00")
	}

	return vendor
}

func rate(t *testing.T, client *laraveltest.Client, vendor models.Vendor, count, sum int) {
	t.Helper()

	if err := model.Update(client.Context(), &vendor, db.Values{"review_count": count, "review_sum": sum}); err != nil {
		t.Fatal(err)
	}
}

func refreshAvailability(t *testing.T, client *laraveltest.Client) {
	t.Helper()

	client.Command("vendors:refresh-availability").AssertSuccessful()
}

func TestAvailableTodayExcludesFullAndDisabledVendors(t *testing.T) {
	client := tests.New(t)
	shop(t, client, "Opens today", 1)
	shop(t, client, "Opens Wednesday", 3)
	off := shop(t, client, "Booking is off", 1)
	if err := model.Update(client.Context(), &off, db.Values{"booking_enabled": false}); err != nil {
		t.Fatal(err)
	}
	full := shop(t, client, "Fully booked today", 1)
	for _, start := range []string{"2027-03-01T08:30:00Z", "2027-03-01T09:00:00Z", "2027-03-01T09:30:00Z", "2027-03-01T10:00:00Z", "2027-03-01T10:30:00Z", "2027-03-01T11:00:00Z", "2027-03-01T11:30:00Z", "2027-03-01T12:00:00Z", "2027-03-01T12:30:00Z", "2027-03-01T13:00:00Z", "2027-03-01T13:30:00Z", "2027-03-01T14:00:00Z", "2027-03-01T14:30:00Z"} {
		bookedFor(t, client, full, client.Create(factories.User), start)
	}
	refreshAvailability(t, client)

	page := client.Get("/vendors?available=today").AssertOK().AssertPropCount("vendors.data", 1)
	page.AssertSee("Opens today")
	page.AssertDontSee("Opens Wednesday").AssertDontSee("Booking is off").AssertDontSee("Fully booked today")

	week := client.Get("/vendors?available=week").AssertOK().AssertPropCount("vendors.data", 2)
	week.AssertSee("Opens Wednesday").AssertDontSee("Booking is off").AssertDontSee("Fully booked today")

	client.Get("/vendors").AssertOK().AssertPropCount("vendors.data", 4)
}

func TestAvailabilityIsJudgedInTheVendorsOwnTimezone(t *testing.T) {
	client := tests.New(t) // 08:00 UTC on Monday: already 17:00 in Tokyo, and 03:00 in New York
	tokyo := shop(t, client, "Tokyo", 1, 2)
	err := model.Update(client.Context(), &tokyo, db.Values{"timezone": "Asia/Tokyo"})
	if err != nil {
		t.Fatal(err)
	}
	refreshAvailability(t, client)

	// Tokyo closed at 17:00, so nothing is left today there, but it opens again tomorrow.
	client.Get("/vendors?available=today").AssertOK().AssertPropCount("vendors.data", 0)
	client.Get("/vendors?available=week").AssertOK().AssertPropCount("vendors.data", 1)
}

func TestMinRatingUsesPublishedReviewsOnly(t *testing.T) {
	client := tests.New(t)
	great := shop(t, client, "Great", 1)
	fine := shop(t, client, "Fine", 1)
	shop(t, client, "Unrated", 1)
	// review_count and review_sum only change when a review is published, so a review still waiting is never in them.
	rate(t, client, great, 10, 48)
	rate(t, client, fine, 10, 35)

	client.Get("/vendors?min_rating=4").AssertOK().AssertPropCount("vendors.data", 1).AssertSee("Great")
	client.Get("/vendors?min_rating=3").AssertOK().AssertPropCount("vendors.data", 2).AssertDontSee("Unrated")
	client.Get("/vendors?min_rating=1").AssertOK().AssertPropCount("vendors.data", 2)
	client.Get("/vendors?min_rating=5").AssertOK().AssertPropCount("vendors.data", 0)
}

func TestAnUnknownFilterValueIsLeftOut(t *testing.T) {
	client := tests.New(t)
	shop(t, client, "Opens Wednesday", 3)
	shop(t, client, "Unrated", 3)

	for _, query := range []string{"available=tomorrow", "min_rating=0", "min_rating=6", "min_rating=high"} {
		client.Get("/vendors?"+query).AssertOK().AssertPropCount("vendors.data", 2)
	}
}

func TestFiltersCombineWithSearchAndSort(t *testing.T) {
	client := tests.New(t)
	a := shop(t, client, "Plumber Alpha", 1)
	b := shop(t, client, "Plumber Beta", 1)
	shop(t, client, "Electrician", 1)
	c := shop(t, client, "Plumber Gamma", 3)
	rate(t, client, a, 10, 42)
	rate(t, client, b, 10, 49)
	rate(t, client, c, 10, 49)
	refreshAvailability(t, client)

	page := client.Get("/vendors?q=Plumber&available=today&min_rating=4&sort=rating").AssertOK().AssertPropCount("vendors.data", 2)
	page.AssertSeeInOrder("Plumber Beta", "Plumber Alpha")
	page.AssertDontSee("Plumber Gamma").AssertDontSee("Electrician")
}

// questions is how many statements the database has run on this connection so far.
func questions(t *testing.T, client *laraveltest.Client) int {
	t.Helper()

	count, err := db.SelectOne[int](client.Context(), "select cast(variable_value as signed) from performance_schema.session_status where variable_name = 'Questions'")
	if err != nil {
		t.Skipf("the database does not report its statement count: %v", err)
	}

	return count
}

func TestSearchPageStaysUnderQueryBudget(t *testing.T) {
	client := tests.New(t)
	shop(t, client, "Only", 1)
	refreshAvailability(t, client)

	measure := func() int {
		before := questions(t, client)
		client.Get("/vendors?available=week&min_rating=1&sort=rating").AssertOK()

		return questions(t, client) - before
	}
	few := measure()

	for i := range 11 {
		shop(t, client, fmt.Sprintf("Vendor %d", i), 1)
	}
	refreshAvailability(t, client)
	many := measure()

	if many > few {
		t.Fatalf("the search ran %d statements for 12 vendors and %d for 1: it grows with the vendors", many, few)
	}
}
