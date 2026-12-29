package feature_test

import (
	"fmt"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// serviceRow is the form fields of one service at position i.
func serviceRow(i int, id *int64, name, minutes, cents string, active bool) url.Values {
	form := url.Values{}
	key := func(field string) string { return fmt.Sprintf("services[%d][%s]", i, field) }
	if id != nil {
		form.Set(key("id"), strconv.FormatInt(*id, 10))
	}
	form.Set(key("name"), name)
	form.Set(key("duration_minutes"), minutes)
	if cents != "" {
		form.Set(key("price_cents"), cents)
	}
	if active {
		form.Set(key("active"), "1")
	}

	return form
}

func merge(forms ...url.Values) url.Values {
	merged := url.Values{}
	for _, form := range forms {
		for key, values := range form {
			merged[key] = values
		}
	}

	return merged
}

func TestVendorsSaveTheDetailsOfTheirServices(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	existing := addService(t, client, vendor, "Cut", 30, 2000)
	browser := client.ActingAs(&owner)

	browser.Put("/vendor/services", merge(
		serviceRow(0, &existing.ID, "Cut and style", "45", "2500", true),
		serviceRow(1, nil, "Colour", "90", "", true),
	)).AssertRedirect("/vendor/services")

	client.AssertDatabaseCount("vendor_services", 2)
	client.AssertDatabaseHas("vendor_services", db.Values{"id": existing.ID, "name": "Cut and style", "duration_minutes": 45, "price_cents": 2500, "active": true})
	client.AssertDatabaseHas("vendor_services", db.Values{"vendor_id": vendor.ID, "name": "Colour", "duration_minutes": 90, "price_cents": nil})

	browser.Get("/vendor/services").AssertPropCount("services", 2).AssertProp("services.0.name", "Cut and style")
}

func TestRemovingAServiceWithAppointmentsDeactivatesIt(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	used := addService(t, client, vendor, "Cut", 30, 2000)
	unused := addService(t, client, vendor, "Beard", 15, 1000)
	customer := client.Create(factories.User)
	bookedService(t, client, vendor, customer, used, slotA)

	// The form lists only a new service: both existing ones are removed from it.
	client.ActingAs(&owner).Put("/vendor/services", serviceRow(0, nil, "Colour", "60", "5000", true)).AssertRedirect("/vendor/services")

	client.AssertDatabaseHas("vendor_services", db.Values{"id": used.ID, "active": false})
	client.AssertDatabaseMissing("vendor_services", db.Values{"id": unused.ID})
	client.AssertDatabaseHas("appointments", db.Values{"service_id": used.ID, "service_name": "Cut"})
}

func TestServiceDetailsAreValidated(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	rival := vendorWithStatus2(t, client, client.Create(factories.User))
	theirs := addService(t, client, rival, "Rival cut", 30, 1000)
	browser := client.ActingAs(&owner)

	browser.Put("/vendor/services", serviceRow(0, nil, "", "30", "", true)).AssertInvalid("services.0.name")
	browser.Put("/vendor/services", serviceRow(0, nil, "Cut", "7", "", true)).AssertInvalid("services.0.duration_minutes")
	browser.Put("/vendor/services", serviceRow(0, nil, "Cut", "0", "", true)).AssertInvalid("services.0.duration_minutes")
	browser.Put("/vendor/services", serviceRow(0, nil, "Cut", "485", "", true)).AssertInvalid("services.0.duration_minutes")
	browser.Put("/vendor/services", serviceRow(0, nil, "Cut", "30", "-1", true)).AssertInvalid("services.0.price_cents")
	browser.Put("/vendor/services", serviceRow(0, &theirs.ID, "Cut", "30", "", true)).AssertInvalid("services.0.id")

	var many []url.Values
	for i := range 21 {
		many = append(many, serviceRow(i, nil, "Service "+strconv.Itoa(i), "30", "", true))
	}
	browser.Put("/vendor/services", merge(many...)).AssertInvalid("services")

	client.AssertDatabaseCount("vendor_services", 1) // only the rival's
	client.AssertDatabaseHas("vendor_services", db.Values{"id": theirs.ID, "name": "Rival cut"})
}

func TestOnlyActiveVendorsManageServices(t *testing.T) {
	client := tests.New(t)
	plain := client.Create(factories.User)
	pending := client.Create(factories.User)
	vendorWithStatus(t, client, pending, models.VendorStatusPending)

	client.Get("/vendor/services").AssertRedirect("/login")
	client.ActingAs(&plain).Get("/vendor/services").AssertRedirect("/vendor")
	client.ActingAs(&pending).Get("/vendor/services").AssertRedirect("/vendor")
}

func TestEditingTheServiceNamesInTheProfileKeepsTheirDetails(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	kept := addService(t, client, vendor, "Cut", 45, 2500)
	addService(t, client, vendor, "Beard", 15, 1000)

	if err := vendor.SetServices(client.Context(), []string{"Cut", "Colour"}); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("vendor_services", db.Values{"id": kept.ID, "name": "Cut", "duration_minutes": 45, "price_cents": 2500})
	client.AssertDatabaseMissing("vendor_services", db.Values{"vendor_id": vendor.ID, "name": "Beard"})
	// A service added by name takes the vendor's own slot length until its details are set.
	client.AssertDatabaseHas("vendor_services", db.Values{"vendor_id": vendor.ID, "name": "Colour", "duration_minutes": 30, "active": true})
	client.AssertDatabaseCount("vendor_services", 2)
}

func TestThePublicPageOffersOnlyActiveServicesToBook(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	addService(t, client, vendor, "Cut", 30, 2000)
	retired := addService(t, client, vendor, "Old", 30, 1000)
	if err := model.Update(client.Context(), &retired, db.Values{"active": false}); err != nil {
		t.Fatal(err)
	}

	page := client.Get(fmt.Sprintf("/vendors/%d", vendor.ID))
	page.AssertPropCount("vendor.bookable_services", 1).
		AssertProp("vendor.bookable_services.0.name", "Cut").
		AssertProp("vendor.bookable_services.0.duration_minutes", float64(30)).
		AssertProp("vendor.bookable_services.0.price_cents", float64(2000))
}
