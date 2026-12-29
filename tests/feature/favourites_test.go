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

func favouriteURL(vendor models.Vendor) string {
	return fmt.Sprintf("/vendors/%d/favourite", vendor.ID)
}

// bookAgain is the "Book again" address of the customer's past appointment, or "" when it has none.
func bookAgain(t *testing.T, client *laraveltest.Client, customer models.User, appointment models.Appointment) string {
	t.Helper()

	past := client.ActingAs(&customer).Get("/appointments").AssertOK().Prop[[]any]("booked_by_me.past")
	for _, raw := range past {
		item := raw.(map[string]any)
		if int64(item["id"].(float64)) != appointment.ID {
			continue
		}
		link, _ := item["book_again_url"].(string)

		return link
	}

	t.Fatalf("appointment %d is not in the past list", appointment.ID)

	return ""
}

func TestGuestsCannotFavourite(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)

	client.Post(favouriteURL(vendor), nil).AssertRedirect("/login")
	client.Get("/favourites").AssertRedirect("/login")
}

func TestUsersFavouriteAndUnfavouriteAVendor(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get(vendorPage(vendor)).AssertProp("vendor.is_favourite", false)

	client.ActingAs(&user).Post(favouriteURL(vendor), nil).AssertRedirect(vendorPage(vendor))
	client.AssertDatabaseHas("favourite_vendors", db.Values{"user_id": user.ID, "vendor_id": vendor.ID})
	client.ActingAs(&user).Get(vendorPage(vendor)).AssertProp("vendor.is_favourite", true)
	client.ActingAs(&user).Get("/favourites").
		AssertInertia("favourites/Index").
		AssertPropCount("vendors", 1).
		AssertProp("vendors.0.name", vendor.Name)

	client.ActingAs(&user).Delete(favouriteURL(vendor)).AssertRedirect(vendorPage(vendor))
	client.AssertDatabaseMissing("favourite_vendors", db.Values{"user_id": user.ID, "vendor_id": vendor.ID})
	client.ActingAs(&user).Get("/favourites").AssertPropCount("vendors", 0)
}

func TestFavouritingTwiceKeepsOneRow(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	user := client.Create(factories.User)

	client.ActingAs(&user).Post(favouriteURL(vendor), nil).AssertRedirect(vendorPage(vendor))
	client.ActingAs(&user).Post(favouriteURL(vendor), nil).AssertRedirect(vendorPage(vendor))

	count, err := db.Table("favourite_vendors").WhereEq("user_id", user.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Errorf("rows = %d, want 1", count)
	}
}

func TestTheFavouritesPageHidesVendorsThatAreNotActive(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	user := client.Create(factories.User)
	client.ActingAs(&user).Post(favouriteURL(vendor), nil).AssertRedirect(vendorPage(vendor))

	if err := model.Update(client.Context(), &vendor, db.Values{"status": models.VendorStatusDisabled}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Get("/favourites").AssertPropCount("vendors", 0)
	client.AssertDatabaseHas("favourite_vendors", db.Values{"user_id": user.ID, "vendor_id": vendor.ID})
	client.ActingAs(&user).Post(favouriteURL(vendor), nil).AssertNotFound()
}

func TestBookAgainAppearsOnlyOnCompletedAppointmentsOfBookableVendors(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	done := completedAppointment(t, client, vendor, customer, slotA)
	cancelled := bookedFor(t, client, vendor, customer, slotB)
	closed(t, client, cancelled, models.AppointmentCancelled, models.CancelledByUser)

	if got := bookAgain(t, client, customer, done); got != vendorPage(vendor) {
		t.Errorf("book again = %q, want %q", got, vendorPage(vendor))
	}
	if got := bookAgain(t, client, customer, cancelled); got != "" {
		t.Errorf("a cancelled appointment offers book again: %q", got)
	}

	if err := model.Update(client.Context(), &vendor, db.Values{"booking_enabled": false}); err != nil {
		t.Fatal(err)
	}
	if got := bookAgain(t, client, customer, done); got != "" {
		t.Errorf("a vendor with booking off offers book again: %q", got)
	}
}

func TestBookAgainCarriesTheServiceWhenItIsStillOffered(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	service := addService(t, client, vendor, "Tap repair", 30, 2500)
	appointment := completedAppointment(t, client, vendor, customer, slotA)
	if err := model.Update(client.Context(), &appointment, db.Values{"service_id": service.ID, "service_name": service.Name}); err != nil {
		t.Fatal(err)
	}

	want := fmt.Sprintf("%s?service_id=%d", vendorPage(vendor), service.ID)
	if got := bookAgain(t, client, customer, appointment); got != want {
		t.Errorf("book again = %q, want %q", got, want)
	}

	if err := model.Update(client.Context(), &service, db.Values{"active": false}); err != nil {
		t.Fatal(err)
	}
	if got := bookAgain(t, client, customer, appointment); got != vendorPage(vendor) {
		t.Errorf("book again = %q, want the page without a withdrawn service", got)
	}
}
