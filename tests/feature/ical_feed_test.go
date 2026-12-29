package feature_test

import (
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func itoa(id int64) string { return strconv.FormatInt(id, 10) }

// feedOf turns the vendor's feed on and returns the path of its public address.
func feedOf(t *testing.T, client *laraveltest.Client, owner models.User) string {
	t.Helper()

	client.ActingAs(&owner).Post("/vendor/ical", nil).AssertRedirect("/vendor/settings")

	vendor, err := models.VendorFor(client.Context(), owner.ID)
	if err != nil || vendor.IcalToken == nil {
		t.Fatalf("vendor = %+v, err = %v, want a token", vendor, err)
	}

	return "/ical/" + *vendor.IcalToken + ".ics"
}

func TestTheFeedTokenIsLongAndRandom(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)

	first := feedOf(t, client, owner)
	if len(first) != len("/ical/.ics")+40 {
		t.Fatalf("path = %q, want a 40 character token", first)
	}

	second := feedOf(t, client, owner)
	if first == second {
		t.Fatal("turning the feed on again must give a new token")
	}
}

func TestFeedNeedsValidToken(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	feedOf(t, client, vendorOwner(t, client, vendor))

	for _, path := range []string{
		"/ical/" + strings.Repeat("a", 40) + ".ics",
		"/ical/short.ics",
		"/ical/.ics",
		"/ical/" + strings.Repeat("a", 40), // no .ics
	} {
		client.Get(path).AssertNotFound()
	}
}

func TestTheFeedIsPublicAndNeedsNoLogin(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	path := feedOf(t, client, vendorOwner(t, client, vendor))

	client.Get(path).
		AssertOK().
		AssertHeaderContains("Content-Type", "text/calendar").
		AssertSee("BEGIN:VCALENDAR").
		AssertSee("X-WR-CALNAME:" + vendor.Name)
}

func TestRotatingTokenKillsOldURL(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	old := feedOf(t, client, owner)
	client.Get(old).AssertOK()

	current := feedOf(t, client, owner)

	client.Get(old).AssertNotFound()
	client.Get(current).AssertOK()
}

func TestDisablingTheFeedKillsItsURL(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	path := feedOf(t, client, owner)

	client.ActingAs(&owner).Delete("/vendor/ical").AssertRedirect("/vendor/settings")

	client.Get(path).AssertNotFound()
	client.AssertDatabaseHas("vendors", db.Values{"id": vendor.ID, "ical_token": nil})
}

func TestFeedExcludesCancelled(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	path := feedOf(t, client, owner)
	customer := client.Create(factories.User)
	kept := bookedFor(t, client, vendor, customer, "2027-03-08T07:00:00Z")
	dropped := bookedFor(t, client, vendor, customer, "2027-03-08T08:00:00Z")
	closed(t, client, dropped, models.AppointmentCancelled, models.CancelledByUser)

	feed := client.Get(path).AssertOK().Body

	if !strings.Contains(feed, "UID:appointment-"+itoa(kept.ID)+"@") {
		t.Errorf("the booked appointment is missing:\n%s", feed)
	}
	if strings.Contains(feed, "UID:appointment-"+itoa(dropped.ID)+"@") {
		t.Errorf("a cancelled appointment is in the feed:\n%s", feed)
	}
}

func TestFeedCoversThirtyDaysBackToTheHorizon(t *testing.T) {
	client := tests.New(t) // vendor's clock: 2027-03-01
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	path := feedOf(t, client, owner)
	customer := client.Create(factories.User)
	recent := bookedFor(t, client, vendor, customer, "2027-02-05T07:00:00Z") // 24 days back
	old := bookedFor(t, client, vendor, customer, "2027-01-20T07:00:00Z")    // 40 days back
	far := bookedFor(t, client, vendor, customer, "2027-08-01T07:00:00Z")    // past the 60 day horizon
	near := bookedFor(t, client, vendor, customer, "2027-04-20T07:00:00Z")

	feed := client.Get(path).AssertOK().Body

	for id, want := range map[int64]bool{recent.ID: true, near.ID: true, old.ID: false, far.ID: false} {
		if got := strings.Contains(feed, "UID:appointment-"+itoa(id)+"@"); got != want {
			t.Errorf("appointment %d in feed = %v, want %v", id, got, want)
		}
	}
}

func TestFeedHidesCustomerContactDetails(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	path := feedOf(t, client, owner)
	customer := client.Create(factories.User, func(u *models.User) { u.Name = "Maria Papadopoulou" })
	appointment := bookedFor(t, client, vendor, customer, "2027-03-08T07:00:00Z")
	if err := model.Update(client.Context(), &appointment, db.Values{"note": "Gate code 4711, call 6900000001"}); err != nil {
		t.Fatal(err)
	}

	feed := client.Get(path).AssertOK().Body

	if !strings.Contains(feed, "Maria") {
		t.Errorf("the customer's first name is missing:\n%s", feed)
	}
	for _, secret := range []string{"Papadopoulou", customer.Email, "4711", "6900000001"} {
		if strings.Contains(feed, secret) {
			t.Errorf("feed shows %q:\n%s", secret, feed)
		}
	}
}

func TestFeedIsRateLimited(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	path := feedOf(t, client, vendorOwner(t, client, vendor))

	for range 30 {
		client.Get(path)
	}

	client.Get(path).AssertStatus(429)
}

func TestOnlyAnActiveVendorOwnerManagesTheFeed(t *testing.T) {
	client := tests.New(t)
	customer := client.Create(factories.User)

	client.ActingAs(&customer).Post("/vendor/ical", nil).AssertRedirect("/vendor")
	client.Post("/vendor/ical", nil).AssertRedirect("/login")
}

func TestTheFeedOfAVendorWhoIsNotActiveIsNotFound(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	path := feedOf(t, client, owner)
	client.Get(path).AssertOK()

	for _, status := range []string{models.VendorStatusDisabled, models.VendorStatusPending} {
		if err := model.Update(client.Context(), &vendor, db.Values{"status": status}); err != nil {
			t.Fatal(err)
		}

		client.Get(path).AssertNotFound()
	}

	if err := model.Update(client.Context(), &vendor, db.Values{"status": models.VendorStatusActive}); err != nil {
		t.Fatal(err)
	}
	client.Get(path).AssertOK()
}

func TestTheFeedSequenceFollowsMovesAndTheStampIsTheTimeOfTheChange(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	path := feedOf(t, client, owner)
	appointment := bookedFor(t, client, vendor, client.Create(factories.User), slotA)

	client.TravelTo(time.Date(2027, 3, 2, 10, 15, 30, 0, time.UTC))
	client.ActingAs(&owner).Put(appointmentURL(appointment), url.Values{"starts_at": {slotB}}).AssertRedirect("/appointments?tab=with-me")
	feed := client.Get(path).AssertOK().Body

	for _, want := range []string{"SEQUENCE:1\r\n", "DTSTAMP:20270302T101530Z\r\n", "DTSTART:20270308T073000Z\r\n"} {
		if !strings.Contains(feed, want) {
			t.Errorf("the feed lacks %q:\n%s", want, feed)
		}
	}

	// A change that is not a move leaves the sequence alone.
	if err := model.Update(client.Context(), &appointment, db.Values{"reminded_at": time.Date(2027, 3, 7, 7, 0, 0, 0, time.UTC)}); err != nil {
		t.Fatal(err)
	}
	if feed := client.Get(path).AssertOK().Body; !strings.Contains(feed, "SEQUENCE:1\r\n") {
		t.Errorf("a reminder raised the sequence:\n%s", feed)
	}
}
