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
		form.Set(fmt.Sprintf("hours[%d][intervals][0][opens_at]", i), h[1])
		form.Set(fmt.Sprintf("hours[%d][intervals][0][closes_at]", i), h[2])
	}

	return form
}

// splitShiftForm is one enabled weekday with several [opens, closes] intervals.
func splitShiftForm(weekday string, intervals ...[2]string) url.Values {
	form := url.Values{"timezone": {"Europe/Athens"}, "slot_minutes": {"30"}}
	form.Set("hours[0][weekday]", weekday)
	form.Set("hours[0][enabled]", "1")
	for i, interval := range intervals {
		form.Set(fmt.Sprintf("hours[0][intervals][%d][opens_at]", i), interval[0])
		form.Set(fmt.Sprintf("hours[0][intervals][%d][closes_at]", i), interval[1])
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
		AssertInvalid("hours.0.intervals.0.closes_at")
	browser.Put("/vendor/availability", availabilityForm("Europe/Athens", "30", [3]string{"9", "09:00", "17:00"})).
		AssertInvalid("hours.0.weekday")
	browser.Put("/vendor/availability", availabilityForm("Europe/Athens", "30",
		[3]string{"1", "09:00", "17:00"}, [3]string{"1", "10:00", "12:00"})).
		AssertInvalid("hours")
	browser.Put("/vendor/availability", availabilityForm("Europe/Athens", "30", [3]string{"1", "9am", "5pm"})).
		AssertInvalid("hours.0.intervals.0.opens_at")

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

func TestSavingASplitShiftStoresEveryIntervalInOrder(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	vendor := vendorWithStatus(t, client, user, models.VendorStatusActive)
	browser := client.ActingAs(&user)

	// Sent out of order: the vendor lists the afternoon first.
	browser.Put("/vendor/availability", splitShiftForm("1", [2]string{"16:00", "20:00"}, [2]string{"09:00", "13:00"})).
		AssertRedirect("/vendor/availability")

	client.AssertDatabaseCount("vendor_working_hours", 2)
	client.AssertDatabaseHas("vendor_working_hours", db.Values{"vendor_id": vendor.ID, "weekday": 1, "opens_at": "09:00", "closes_at": "13:00"})
	client.AssertDatabaseHas("vendor_working_hours", db.Values{"vendor_id": vendor.ID, "weekday": 1, "opens_at": "16:00", "closes_at": "20:00"})

	browser.Get("/vendor/availability").
		AssertProp("availability.hours.1.intervals.0.opens_at", "09:00").
		AssertProp("availability.hours.1.intervals.1.opens_at", "16:00").
		AssertProp("availability.hours.2.enabled", false)
}

func TestOverlappingOrTooManyIntervalsAreRejected(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	vendorWithStatus(t, client, user, models.VendorStatusActive)
	browser := client.ActingAs(&user)

	browser.Put("/vendor/availability", splitShiftForm("1", [2]string{"09:00", "13:00"}, [2]string{"12:00", "16:00"})).
		AssertInvalid("hours.0.intervals")
	browser.Put("/vendor/availability", splitShiftForm("1",
		[2]string{"08:00", "09:00"}, [2]string{"10:00", "11:00"}, [2]string{"12:00", "13:00"},
		[2]string{"14:00", "15:00"}, [2]string{"16:00", "17:00"})).
		AssertInvalid("hours.0.intervals")
	browser.Put("/vendor/availability", splitShiftForm("1")).AssertInvalid("hours.0.intervals")

	client.AssertDatabaseCount("vendor_working_hours", 0)
}

func TestVendorsManageTimeOff(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(mondayMorning)
	user := client.Create(factories.User)
	vendor := vendorWithStatus(t, client, user, models.VendorStatusActive)
	browser := client.ActingAs(&user)

	browser.Post("/vendor/time-off", url.Values{"date": {"2027-03-15"}, "from_time": {"10:00"}, "until_time": {"12:30"}, "reason": {"Bank"}}).
		AssertRedirect("/vendor/availability")
	browser.Post("/vendor/time-off", url.Values{"date": {"2027-03-15"}, "from_time": {"15:00"}, "until_time": {"16:00"}}).
		AssertRedirect("/vendor/availability")

	client.AssertDatabaseCount("vendor_time_off", 2)
	client.AssertDatabaseHas("vendor_time_off", db.Values{"vendor_id": vendor.ID, "date": "2027-03-15", "from_time": "10:00", "until_time": "12:30", "reason": "Bank"})
	browser.Get("/vendor/availability").AssertPropCount("time_off", 2).AssertProp("time_off.0.from_time", "10:00")

	var block models.VendorTimeOff
	block, err := model.Query[models.VendorTimeOff]().WhereEq("vendor_id", vendor.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	browser.Delete(fmt.Sprintf("/vendor/time-off/%d", block.ID)).AssertRedirect("/vendor/availability")
	client.AssertDatabaseCount("vendor_time_off", 1)
}

func TestTimeOffNeedsBothTimesInOrderOnAFutureDate(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(mondayMorning)
	user := client.Create(factories.User)
	vendorWithStatus(t, client, user, models.VendorStatusActive)
	browser := client.ActingAs(&user)

	browser.Post("/vendor/time-off", url.Values{"date": {"2027-03-15"}, "until_time": {"12:00"}}).AssertInvalid("from_time")
	browser.Post("/vendor/time-off", url.Values{"date": {"2027-03-15"}, "from_time": {"12:00"}}).AssertInvalid("until_time")
	browser.Post("/vendor/time-off", url.Values{"date": {"2027-03-15"}, "from_time": {"12:00"}, "until_time": {"12:00"}}).AssertInvalid("until_time")
	browser.Post("/vendor/time-off", url.Values{"date": {"2027-03-15"}, "from_time": {"noon"}, "until_time": {"13:00"}}).AssertInvalid("from_time")
	browser.Post("/vendor/time-off", url.Values{"date": {"2027-02-01"}, "from_time": {"10:00"}, "until_time": {"11:00"}}).AssertInvalid("date")

	client.AssertDatabaseCount("vendor_time_off", 0)
}

func TestVendorsCannotRemoveAnotherVendorsTimeOff(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	vendor := vendorWithStatus(t, client, owner, models.VendorStatusActive)
	block := models.VendorTimeOff{VendorID: vendor.ID, Date: "2027-03-15", FromTime: "10:00", UntilTime: "11:00"}
	if err := model.Create(client.Context(), &block); err != nil {
		t.Fatal(err)
	}

	other := client.Create(factories.User)
	vendorWithStatus(t, client, other, models.VendorStatusActive)

	client.ActingAs(&other).Delete(fmt.Sprintf("/vendor/time-off/%d", block.ID)).AssertNotFound()
	client.AssertDatabaseCount("vendor_time_off", 1)
}

func TestADayOffOverBookingsIsRefused(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	bookedFor(t, client, vendor, client.Create(factories.User), slotA)

	client.ActingAs(&owner).Post("/vendor/days-off", url.Values{"date": {"2027-03-08"}}).AssertInvalid("date")

	client.AssertDatabaseCount("vendor_days_off", 0)
	client.ActingAs(&owner).Post("/vendor/days-off", url.Values{"date": {"2027-03-15"}}).AssertRedirect("/vendor/availability")
}

func TestADayOffSaysHowManyAppointmentsStandInTheWay(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	bookedFor(t, client, vendor, client.Create(factories.User), slotA)
	bookedFor(t, client, vendor, client.Create(factories.User), slotB)

	client.ActingAs(&owner).Post("/vendor/days-off", url.Values{"date": {"2027-03-08"}}).
		AssertInvalidMessage("date", "You have 2 appointments in that time: cancel or move them first.")
}

func TestADayOffOverCancelledAppointmentsIsAccepted(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	appointment := bookedFor(t, client, vendor, client.Create(factories.User), slotA)
	if err := model.Update(client.Context(), &appointment, db.Values{"status": models.AppointmentCancelled, "booked_starts_at": nil}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&owner).Post("/vendor/days-off", url.Values{"date": {"2027-03-08"}}).AssertRedirect("/vendor/availability")
	client.AssertDatabaseCount("vendor_days_off", 1)
}

func TestTimeOffOverABookingIsRefused(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	appointment := bookedFor(t, client, vendor, client.Create(factories.User), slotA)

	client.ActingAs(&owner).
		Post("/vendor/time-off", url.Values{"date": {"2027-03-08"}, "from_time": {"09:00"}, "until_time": {"10:00"}}).
		AssertInvalid("date")

	client.AssertDatabaseCount("vendor_time_off", 0)
	if got := reload(t, client, appointment); got.Status != models.AppointmentBooked {
		t.Fatalf("status = %s, want booked", got.Status)
	}

	// An hour with nothing booked in it is fine.
	client.ActingAs(&owner).
		Post("/vendor/time-off", url.Values{"date": {"2027-03-08"}, "from_time": {"10:00"}, "until_time": {"11:00"}}).
		AssertRedirect("/vendor/availability")
}

func TestRemovingHoursThatHoldABookingIsRefused(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	bookedFor(t, client, vendor, client.Create(factories.User), slotA) // Monday 09:00 in Athens

	// Tuesdays only: the Monday booking would have no hours to stand in.
	client.ActingAs(&owner).Put("/vendor/availability", availabilityForm("Europe/Athens", "30", [3]string{"2", "09:00", "11:00"})).
		AssertInvalid("hours")
	// Mondays from 10:00: the booking starts before opening.
	client.ActingAs(&owner).Put("/vendor/availability", availabilityForm("Europe/Athens", "30", [3]string{"1", "10:00", "11:00"})).
		AssertInvalid("hours")
	client.AssertDatabaseHas("vendor_working_hours", db.Values{"vendor_id": vendor.ID, "weekday": 1, "opens_at": "09:00"})

	// Hours that still cover it are saved.
	client.ActingAs(&owner).Put("/vendor/availability", availabilityForm("Europe/Athens", "30", [3]string{"1", "08:00", "12:00"}, [3]string{"2", "09:00", "11:00"})).
		AssertRedirect("/vendor/availability")
}
