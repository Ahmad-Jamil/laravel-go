package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func availabilityForm(timezone, slot string, hours ...[3]string) url.Values {
	form := url.Values{"timezone": {timezone}, "slot_minutes": {slot}}
	for i, h := range hours {
		form.Set(fmt.Sprintf("hours[%d][weekday]", i), h[0])
		form.Set(fmt.Sprintf("hours[%d][enabled]", i), "1")
		form.Set(fmt.Sprintf("hours[%d][opens_at]", i), h[1])
		form.Set(fmt.Sprintf("hours[%d][closes_at]", i), h[2])
	}

	return form
}

func TestGuestsAndInactiveVendorsCannotOpenAvailability(t *testing.T) {
	client := tests.New(t)

	client.Get("/vendor/availability").AssertRedirect("/login")

	user := client.Create(factories.User)
	vendorWithStatus(t, client, user, models.VendorStatusPending)
	client.ActingAs(&user).Get("/vendor/availability").AssertRedirect("/vendor")
}

func TestActiveVendorsSeeTheirAvailability(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	vendorWithStatus(t, client, user, models.VendorStatusActive)

	client.ActingAs(&user).Get("/vendor/availability").
		AssertOK().
		AssertProp("availability.slot_minutes", float64(30))
}

func TestSavingAvailabilityReplacesTheWorkingHours(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	vendor := vendorWithStatus(t, client, user, models.VendorStatusActive)
	browser := client.ActingAs(&user)

	browser.Put("/vendor/availability", availabilityForm("Europe/Athens", "45",
		[3]string{"1", "09:00", "17:00"}, [3]string{"2", "10:00", "14:00"})).
		AssertRedirect("/vendor/availability")

	client.AssertDatabaseHas("vendors", db.Values{"id": vendor.ID, "timezone": "Europe/Athens", "slot_minutes": 45})
	client.AssertDatabaseHas("vendor_working_hours", db.Values{"vendor_id": vendor.ID, "weekday": 1, "opens_at": "09:00", "closes_at": "17:00"})
	client.AssertDatabaseHas("vendor_working_hours", db.Values{"vendor_id": vendor.ID, "weekday": 2})

	browser.Put("/vendor/availability", availabilityForm("Europe/Athens", "45", [3]string{"2", "10:00", "14:00"}))

	client.AssertDatabaseMissing("vendor_working_hours", db.Values{"vendor_id": vendor.ID, "weekday": 1})
	client.AssertDatabaseHas("vendor_working_hours", db.Values{"vendor_id": vendor.ID, "weekday": 2})
}

func TestInvalidAvailabilityIsRejected(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	vendorWithStatus(t, client, user, models.VendorStatusActive)
	browser := client.ActingAs(&user)

	browser.Put("/vendor/availability", availabilityForm("Mars/Olympus", "30")).AssertInvalid("timezone")
	browser.Put("/vendor/availability", availabilityForm("Europe/Athens", "7")).AssertInvalid("slot_minutes")
	browser.Put("/vendor/availability", availabilityForm("Europe/Athens", "10")).AssertInvalid("slot_minutes")
	browser.Put("/vendor/availability", availabilityForm("Europe/Athens", "150")).AssertInvalid("slot_minutes")
	browser.Put("/vendor/availability", availabilityForm("Europe/Athens", "30", [3]string{"1", "17:00", "09:00"})).
		AssertInvalid("hours.0.closes_at")
	browser.Put("/vendor/availability", availabilityForm("Europe/Athens", "30", [3]string{"9", "09:00", "17:00"})).
		AssertInvalid("hours.0.weekday")
	browser.Put("/vendor/availability", availabilityForm("Europe/Athens", "30",
		[3]string{"1", "09:00", "17:00"}, [3]string{"1", "10:00", "12:00"})).
		AssertInvalid("hours")
	browser.Put("/vendor/availability", availabilityForm("Europe/Athens", "30", [3]string{"1", "9am", "5pm"})).
		AssertInvalid("hours.0.opens_at")

	client.AssertDatabaseCount("vendor_working_hours", 0)
}

func TestVendorsManageDaysOff(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(mondayMorning)
	user := client.Create(factories.User)
	vendor := vendorWithStatus(t, client, user, models.VendorStatusActive)
	browser := client.ActingAs(&user)

	browser.Post("/vendor/days-off", url.Values{"date": {"2027-03-15"}, "reason": {"Holiday"}}).
		AssertRedirect("/vendor/availability")
	client.AssertDatabaseHas("vendor_days_off", db.Values{"vendor_id": vendor.ID, "date": "2027-03-15", "reason": "Holiday"})

	browser.Post("/vendor/days-off", url.Values{"date": {"2027-03-15"}}).AssertInvalid("date")
	browser.Post("/vendor/days-off", url.Values{"date": {"2027-02-01"}}).AssertInvalid("date")
	browser.Post("/vendor/days-off", url.Values{"date": {"next friday"}}).AssertInvalid("date")

	var dayOff models.VendorDayOff
	dayOff, err := model.Query[models.VendorDayOff]().WhereEq("vendor_id", vendor.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	browser.Delete(fmt.Sprintf("/vendor/days-off/%d", dayOff.ID)).AssertRedirect("/vendor/availability")
	client.AssertDatabaseMissing("vendor_days_off", db.Values{"id": dayOff.ID})
}

func TestVendorsCannotRemoveAnotherVendorsDayOff(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	vendor := vendorWithStatus(t, client, owner, models.VendorStatusActive)
	dayOff := models.VendorDayOff{VendorID: vendor.ID, Date: "2027-03-15"}
	if err := model.Create(client.Context(), &dayOff); err != nil {
		t.Fatal(err)
	}

	other := client.Create(factories.User)
	vendorWithStatus(t, client, other, models.VendorStatusActive)

	client.ActingAs(&other).Delete(fmt.Sprintf("/vendor/days-off/%d", dayOff.ID)).AssertNotFound()
	client.AssertDatabaseHas("vendor_days_off", db.Values{"id": dayOff.ID})
}
