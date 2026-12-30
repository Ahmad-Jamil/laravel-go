package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestANewVendorIsListedAndNotPaused(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)

	got := reloadVendor(t, client, vendor)
	if !got.Listed || got.PausedAt != nil {
		t.Fatalf("vendor = %+v, want listed and not paused", got)
	}
}

func hideVendor(t *testing.T, client *laraveltest.Client, vendor models.Vendor) {
	t.Helper()

	if err := model.Update(client.Context(), &vendor, db.Values{"listed": false}); err != nil {
		t.Fatal(err)
	}
}

func TestAHiddenVendorIsNotInTheSearch(t *testing.T) {
	client := tests.New(t)
	fx := newVendorFixtures(client)
	hidden := listed(t, client, fx, models.VendorStatusActive, func(v *models.Vendor) { v.Name = "Hidden Co" })
	listed(t, client, fx, models.VendorStatusActive, func(v *models.Vendor) { v.Name = "Visible Co" })
	hideVendor(t, client, hidden)

	search(client, url.Values{}).AssertOK().
		AssertPropCount("vendors.data", 1).
		AssertProp("vendors.data.0.name", "Visible Co")
}

func TestAHiddenVendorStaysReachableByItsLink(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	hideVendor(t, client, vendor)
	customer := client.Create(factories.User)

	client.ActingAs(&customer).Get(fmt.Sprintf("/vendors/%d", vendor.ID)).AssertOK()
	client.GetJSON(fmt.Sprintf("/vendors/%d/slots?date=2027-03-08", vendor.ID)).AssertOK()
	bookOnline(t, client, vendor, customer)
}

func TestAHiddenVendorIsNotCountedOnTheHomePage(t *testing.T) {
	client := tests.New(t)
	fx := newVendorFixtures(client)
	hidden := listed(t, client, fx, models.VendorStatusActive, nil)
	listed(t, client, fx, models.VendorStatusActive, nil)
	hideVendor(t, client, hidden)

	client.Get("/").AssertOK().
		AssertProp("overview.vendors", 1).
		AssertProp("overview.categories.0.vendors", 1).
		AssertPropCount("categories.0.vendors", 1)
}

func TestAVendorHidesItselfFromTheSearchInTheSettings(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)

	client.ActingAs(&owner).Put("/vendor/settings", url.Values{"booking_enabled": {"1"}}).AssertRedirect("/vendor/settings")
	if reloadVendor(t, client, vendor).Listed {
		t.Fatal("vendor is still listed after saving without the box")
	}

	client.ActingAs(&owner).Put("/vendor/settings", url.Values{"booking_enabled": {"1"}, "listed": {"1"}}).AssertRedirect("/vendor/settings")
	if !reloadVendor(t, client, vendor).Listed {
		t.Fatal("vendor is not listed after ticking the box")
	}

	client.ActingAs(&owner).Get("/vendor/settings").AssertProp("settings.listed", true)
}

func TestSettingsCannotTurnBookingOrListingBackOnWhilePaused(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	paused := time.Now()
	err := model.Update(client.Context(), &vendor, db.Values{"paused_at": paused, "listed": false, "booking_enabled": false})
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&owner).Put("/vendor/settings", url.Values{"booking_enabled": {"1"}, "listed": {"1"}}).AssertRedirect("/vendor/settings")

	got := reloadVendor(t, client, vendor)
	if got.Listed || got.BookingEnabled || !got.Paused() {
		t.Fatalf("vendor = listed %v, booking %v, paused %v; want a paused vendor left off", got.Listed, got.BookingEnabled, got.Paused())
	}
}
