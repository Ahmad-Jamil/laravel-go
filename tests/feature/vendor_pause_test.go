package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAVendorPausesWhenNobodyIsBooked(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)

	client.ActingAs(&owner).Post("/vendor/pause", nil).AssertRedirect("/vendor/settings")

	got := reloadVendor(t, client, vendor)
	if got.PausedAt == nil || got.Listed || got.BookingEnabled {
		t.Fatalf("vendor = %+v, want paused, hidden and closed to booking", got)
	}
	client.Get("/vendors").AssertPropCount("vendors.data", 0)
}

func TestAVendorCannotPauseWithUpcomingBookings(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	bookedFor(t, client, vendor, client.Create(factories.User), slotA)

	client.ActingAs(&owner).Post("/vendor/pause", nil).
		AssertInvalidMessage("pause", "You have 1 appointment in that time: cancel or move it first.")

	got := reloadVendor(t, client, vendor)
	if got.PausedAt != nil || !got.Listed || !got.BookingEnabled {
		t.Fatalf("vendor = %+v, want it unchanged", got)
	}
}

func TestAVendorCannotPauseWithAWaitingRequest(t *testing.T) {
	client := tests.New(t)
	vendor := approvingVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	requested(t, client, vendor, slotA)

	client.ActingAs(&owner).Post("/vendor/pause", nil).AssertInvalid("pause")

	if reloadVendor(t, client, vendor).PausedAt != nil {
		t.Fatal("the vendor paused with a request waiting")
	}
}

func TestPastAppointmentsDoNotBlockAPause(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	past := bookedFor(t, client, vendor, client.Create(factories.User), "2027-02-22T07:00:00Z")
	if err := model.Update(client.Context(), &past, db.Values{"status": models.AppointmentCompleted}); err != nil {
		t.Fatal(err)
	}
	bookedFor(t, client, vendor, client.Create(factories.User), "2027-02-23T07:00:00Z")

	client.ActingAs(&owner).Post("/vendor/pause", nil).AssertRedirect("/vendor/settings")

	if reloadVendor(t, client, vendor).PausedAt == nil {
		t.Fatal("past appointments blocked the pause")
	}
}

func TestAVendorResumesAndIsListedAndBookableAgain(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	client.ActingAs(&owner).Post("/vendor/pause", nil)

	client.ActingAs(&owner).Delete("/vendor/pause").AssertRedirect("/vendor/settings")

	got := reloadVendor(t, client, vendor)
	if got.PausedAt != nil || !got.Listed || !got.BookingEnabled {
		t.Fatalf("vendor = %+v, want open again", got)
	}
	client.Get("/vendors").AssertPropCount("vendors.data", 1)
}

func TestPausingTwiceChangesNothing(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	client.ActingAs(&owner).Post("/vendor/pause", nil)
	first := reloadVendor(t, client, vendor).PausedAt

	client.TravelTo(mondayMorning.Add(time.Hour))
	client.ActingAs(&owner).Post("/vendor/pause", nil).AssertRedirect("/vendor/settings")

	if got := reloadVendor(t, client, vendor).PausedAt; got == nil || !got.Equal(*first) {
		t.Fatalf("paused_at = %v, want %v", got, first)
	}
}

func TestOnlyAnActiveVendorCanPause(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	if err := model.Update(client.Context(), &vendor, db.Values{"status": models.VendorStatusDisabled}); err != nil {
		t.Fatal(err)
	}
	customer := client.Create(factories.User)

	client.ActingAs(&owner).Post("/vendor/pause", nil).AssertRedirect("/vendor")
	client.ActingAs(&customer).Post("/vendor/pause", nil).AssertRedirect("/vendor")

	if reloadVendor(t, client, vendor).PausedAt != nil {
		t.Fatal("a disabled vendor paused")
	}
}

func TestAPausedVendorCannotBookCustomersByPhone(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	browser := client.ActingAs(&owner)
	browser.Post("/vendor/pause", nil)

	browser.Post("/vendor/appointments", phoneBooking(vendor, url.Values{"name": {"Nikos"}})).
		AssertInvalidMessage("starts_at", "Your business is paused. Resume it to book customers.")
	client.AssertDatabaseCount("appointments", 0)

	browser.Delete("/vendor/pause")
	browser.Post("/vendor/appointments", phoneBooking(vendor, url.Values{"name": {"Nikos"}})).AssertRedirect("/appointments?tab=with-me")
}

func TestAPausedVendorsPageSaysItIsPaused(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer := client.Create(factories.User)
	client.ActingAs(&owner).Post("/vendor/pause", nil)

	client.ActingAs(&customer).Get(vendorPage(vendor)).AssertOK().
		AssertProp("vendor.paused", true).
		AssertProp("vendor.booking_enabled", false)
	client.ActingAs(&customer).Post(bookURL(vendor), url.Values{"starts_at": {slotA}}).AssertNotFound()
	client.AssertDatabaseCount("appointments", 0)
}

func TestTheFavouritesPageMarksAPausedVendor(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer := client.Create(factories.User)
	client.ActingAs(&customer).Post(favouriteURL(vendor), nil)
	client.ActingAs(&owner).Post("/vendor/pause", nil)

	client.ActingAs(&customer).Get("/favourites").AssertPropCount("vendors", 1).AssertProp("vendors.0.paused", true)
}

func TestAdminEnablingAVendorKeepsItPaused(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	client.ActingAs(&owner).Post("/vendor/pause", nil)

	actingAdmin(client, &boss).Post(fmt.Sprintf("/admin/vendors/%d/disabled", vendor.ID), confirmation(t, client, boss))
	actingAdmin(client, &boss).DeleteJSON(fmt.Sprintf("/admin/vendors/%d/disabled", vendor.ID))

	got := reloadVendor(t, client, vendor)
	if got.PausedAt == nil || got.Status != models.VendorStatusActive {
		t.Fatalf("vendor = %+v, want active and still paused", got)
	}
}
