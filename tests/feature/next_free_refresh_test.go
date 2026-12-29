package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/listeners"
	"app/models"
	"app/tests"
)

// nextFree is what the search reads for the vendor, without any refresh.
func nextFree(t *testing.T, client *laraveltest.Client, vendor models.Vendor) string {
	t.Helper()

	stored := client.Find[models.Vendor](vendor.ID)
	if stored.NextFreeAt == nil {
		return ""
	}

	return stored.NextFreeAt.UTC().Format(time.RFC3339)
}

// shopWithNextFree is open on Mondays, with its next free time stored: 08:30 UTC, the first time after now.
func shopWithNextFree(t *testing.T, client *laraveltest.Client) (models.Vendor, models.User) {
	t.Helper()

	vendor := shop(t, client, "Fresh", 1)
	refreshAvailability(t, client)
	if got := nextFree(t, client, vendor); got != "2027-03-01T08:30:00Z" {
		t.Fatalf("next free = %q before the change", got)
	}

	return vendor, vendorOwner(t, client, vendor)
}

func TestBookingMovesTheNextFreeTimeAtOnce(t *testing.T) {
	client := tests.New(t)
	vendor, owner := shopWithNextFree(t, client)

	customer := client.Create(factories.User)
	client.ActingAs(&customer).Post(bookURL(vendor), url.Values{"starts_at": {"2027-03-01T08:30:00Z"}}).AssertRedirect("/appointments?tab=by-me")
	if got := nextFree(t, client, vendor); got != "2027-03-01T09:00:00Z" {
		t.Errorf("next free after an online booking = %q", got)
	}

	client.ActingAs(&owner).Post("/vendor/appointments", phoneBooking(vendor, url.Values{"name": {"Walk-in"}, "starts_at": {"2027-03-01T09:00:00Z"}})).
		AssertRedirect("/appointments?tab=with-me")
	if got := nextFree(t, client, vendor); got != "2027-03-01T09:30:00Z" {
		t.Errorf("next free after a phone booking = %q", got)
	}
}

func TestCancellingAndMovingMoveTheNextFreeTimeAtOnce(t *testing.T) {
	client := tests.New(t)
	vendor, owner := shopWithNextFree(t, client)
	appointment := bookedFor(t, client, vendor, client.Create(factories.User), "2027-03-01T08:30:00Z")
	refreshAvailability(t, client)

	client.ActingAs(&owner).Put(appointmentURL(appointment), url.Values{"starts_at": {"2027-03-01T10:00:00Z"}}).AssertRedirect("/appointments?tab=with-me")
	if got := nextFree(t, client, vendor); got != "2027-03-01T08:30:00Z" {
		t.Errorf("next free after the appointment moved away = %q", got)
	}

	bookedFor(t, client, vendor, client.Create(factories.User), "2027-03-01T08:30:00Z")
	refreshAvailability(t, client)
	client.ActingAs(&owner).Delete(appointmentURL(appointment)).AssertRedirect("/appointments?tab=with-me")
	if got := nextFree(t, client, vendor); got != "2027-03-01T09:00:00Z" {
		t.Errorf("next free after a cancellation = %q", got)
	}
}

func TestScheduleChangesMoveTheNextFreeTimeAtOnce(t *testing.T) {
	client := tests.New(t)
	vendor, owner := shopWithNextFree(t, client)
	browser := client.ActingAs(&owner)

	browser.Post("/vendor/days-off", url.Values{"date": {"2027-03-01"}}).AssertRedirect("/vendor/availability")
	if got := nextFree(t, client, vendor); got != "2027-03-08T07:00:00Z" {
		t.Errorf("next free with today off = %q", got)
	}

	dayOff, err := model.Query[models.VendorDayOff]().WhereEq("vendor_id", vendor.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	browser.Delete(fmt.Sprintf("/vendor/days-off/%d", dayOff.ID)).AssertRedirect("/vendor/availability")
	if got := nextFree(t, client, vendor); got != "2027-03-01T08:30:00Z" {
		t.Errorf("next free with the day off removed = %q", got)
	}

	browser.Post("/vendor/time-off", url.Values{"date": {"2027-03-01"}, "from_time": {"00:00"}, "until_time": {"23:59"}}).AssertRedirect("/vendor/availability")
	if got := nextFree(t, client, vendor); got != "2027-03-08T07:00:00Z" {
		t.Errorf("next free with today blocked = %q", got)
	}
}

func TestSwitchingBookingOffClearsTheNextFreeTimeAtOnce(t *testing.T) {
	client := tests.New(t)
	vendor, owner := shopWithNextFree(t, client)

	client.ActingAs(&owner).Put("/vendor/settings", url.Values{"booking_enabled": {"0"}}).AssertRedirect("/vendor/settings")

	if got := nextFree(t, client, vendor); got != "" {
		t.Errorf("next free with booking switched off = %q", got)
	}
}

func TestBookingQueuesTheAvailabilityRefresh(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	before := reloadVendor(t, client, vendor).AvailabilityCheckedAt
	queued := queuetest.New(client)

	client.ActingAs(&customer).Post(bookURL(vendor), url.Values{"starts_at": {slotA}}).AssertRedirect("/appointments?tab=by-me")

	queued.AssertPushedTimes[listeners.RefreshVendorAvailability](1)
	queued.AssertPushed(func(job queuetest.Job[listeners.RefreshVendorAvailability]) bool {
		return job.Job.VendorID == vendor.ID
	})
	if after := reloadVendor(t, client, vendor).AvailabilityCheckedAt; fmt.Sprint(after) != fmt.Sprint(before) {
		t.Errorf("availability was refreshed in the request: %v, was %v", after, before)
	}
}
