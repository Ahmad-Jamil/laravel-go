package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// availableVendor is an active vendor in Athens who works Mondays 09:00–11:00
// in 30-minute slots. The clock is set to Monday 2027-03-01 08:00 UTC.
var mondayMorning = time.Date(2027, 3, 1, 8, 0, 0, 0, time.UTC)

func availableVendor(t *testing.T, client *laraveltest.Client) models.Vendor {
	t.Helper()

	client.TravelTo(mondayMorning)

	user := client.Create(factories.User)
	vendor := vendorWithStatus(t, client, user, models.VendorStatusActive)

	err := model.Update(client.Context(), &vendor, db.Values{
		"timezone":        "Europe/Athens",
		"slot_minutes":    30,
		"booking_enabled": true,
	})
	if err != nil {
		t.Fatalf("updating the vendor: %v", err)
	}

	workOn(t, client, vendor, 1, "09:00", "11:00")

	return vendor
}

func workOn(t *testing.T, client *laraveltest.Client, vendor models.Vendor, weekday int, opens, closes string) {
	t.Helper()

	hours := models.VendorWorkingHours{VendorID: vendor.ID, Weekday: weekday, OpensAt: opens, ClosesAt: closes}
	if err := model.Create(client.Context(), &hours); err != nil {
		t.Fatalf("creating working hours: %v", err)
	}
}

func freeSlots(t *testing.T, client *laraveltest.Client, vendor models.Vendor, day string) []string {
	t.Helper()

	slots, err := models.FreeSlots(client.Context(), vendor, day, vendor.SlotLength(), models.ByUser)
	if err != nil {
		t.Fatalf("free slots: %v", err)
	}

	times := make([]string, len(slots))
	for i, slot := range slots {
		times[i] = slot.UTC().Format("2006-01-02 15:04")
	}

	return times
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}

	return true
}

func TestFreeSlotsFollowWorkingHours(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)

	// 09:00 in Athens is 07:00 UTC in winter.
	want := []string{"2027-03-08 07:00", "2027-03-08 07:30", "2027-03-08 08:00", "2027-03-08 08:30"}
	if got := freeSlots(t, client, vendor, "2027-03-08"); !equalStrings(got, want) {
		t.Fatalf("slots = %v, want %v", got, want)
	}

	if got := freeSlots(t, client, vendor, "2027-03-09"); len(got) != 0 {
		t.Fatalf("a weekday without hours has slots: %v", got)
	}
}

func TestASplitShiftHasNoSlotsInTheGap(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client) // Mondays 09:00 to 11:00
	if _, err := db.Table("vendor_working_hours").WhereEq("vendor_id", vendor.ID).Delete(client.Context()); err != nil {
		t.Fatal(err)
	}
	workOn(t, client, vendor, 1, "09:00", "10:00")
	workOn(t, client, vendor, 1, "10:30", "11:30")

	want := []string{"2027-03-08 07:00", "2027-03-08 07:30", "2027-03-08 08:30", "2027-03-08 09:00"}
	if got := freeSlots(t, client, vendor, "2027-03-08"); !equalStrings(got, want) {
		t.Fatalf("slots = %v, want %v", got, want)
	}

	customer := client.Create(factories.User)
	bookedFor(t, client, vendor, customer, "2027-03-08T08:30:00Z") // the first slot of the second interval

	want = []string{"2027-03-08 07:00", "2027-03-08 07:30", "2027-03-08 09:00"}
	if got := freeSlots(t, client, vendor, "2027-03-08"); !equalStrings(got, want) {
		t.Fatalf("slots after a booking in the second interval = %v, want %v", got, want)
	}
}

func TestAFinalSlotMustEndByClosingTime(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)

	err := model.Update(client.Context(), &vendor, db.Values{"slot_minutes": 45})
	if err != nil {
		t.Fatal(err)
	}

	want := []string{"2027-03-08 07:00", "2027-03-08 07:45"}
	if got := freeSlots(t, client, vendor, "2027-03-08"); !equalStrings(got, want) {
		t.Fatalf("slots = %v, want %v", got, want)
	}
}

func TestFreeSlotsSkipDaysOffAndBookedSlots(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)

	dayOff := models.VendorDayOff{VendorID: vendor.ID, Date: "2027-03-15"}
	if err := model.Create(client.Context(), &dayOff); err != nil {
		t.Fatal(err)
	}
	if got := freeSlots(t, client, vendor, "2027-03-15"); len(got) != 0 {
		t.Fatalf("a day off has slots: %v", got)
	}

	start := time.Date(2027, 3, 8, 7, 30, 0, 0, time.UTC)
	booked := models.Appointment{
		VendorID: vendor.ID, UserID: &customer.ID,
		StartsAt: start, EndsAt: start.Add(30 * time.Minute),
		Status: models.AppointmentBooked, BookedStartsAt: &start,
	}
	if err := model.Create(client.Context(), &booked); err != nil {
		t.Fatal(err)
	}

	want := []string{"2027-03-08 07:00", "2027-03-08 08:00", "2027-03-08 08:30"}
	if got := freeSlots(t, client, vendor, "2027-03-08"); !equalStrings(got, want) {
		t.Fatalf("slots = %v, want %v", got, want)
	}

	if err := model.Update(client.Context(), &booked, db.Values{"status": models.AppointmentCancelled, "booked_starts_at": nil}); err != nil {
		t.Fatal(err)
	}
	if got := freeSlots(t, client, vendor, "2027-03-08"); len(got) != 4 {
		t.Fatalf("a cancelled slot stays blocked: %v", got)
	}
}

func TestFreeSlotsAreEmptyInThePastAndBeyondSixtyDays(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)

	// The clock reads 08:00 UTC, which is 10:00 in Athens: only the 10:30 slot is left today.
	if got := freeSlots(t, client, vendor, "2027-03-01"); !equalStrings(got, []string{"2027-03-01 08:30"}) {
		t.Fatalf("slots already over are offered: %v", got)
	}
	if got := freeSlots(t, client, vendor, "2027-02-22"); len(got) != 0 {
		t.Fatalf("a past day is offered: %v", got)
	}
	if got := freeSlots(t, client, vendor, "2027-05-03"); len(got) != 0 {
		t.Fatalf("a day beyond sixty days is offered: %v", got)
	}
	if got := freeSlots(t, client, vendor, "2027-04-26"); len(got) == 0 {
		t.Fatal("a day inside sixty days is not offered")
	}
}

func TestFreeSlotsRespectTimezoneAcrossDaylightSaving(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)

	// Athens moves to summer time on 2027-03-28, so 09:00 local becomes 06:00 UTC.
	if got := freeSlots(t, client, vendor, "2027-03-22"); got[0] != "2027-03-22 07:00" {
		t.Fatalf("before the change: %v", got)
	}
	if got := freeSlots(t, client, vendor, "2027-03-29"); got[0] != "2027-03-29 06:00" {
		t.Fatalf("after the change: %v", got)
	}
}

func TestAVendorWithoutATimezoneHasNoSlots(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)

	if err := model.Update(client.Context(), &vendor, db.Values{"timezone": nil}); err != nil {
		t.Fatal(err)
	}
	if got := freeSlots(t, client, vendor, "2027-03-08"); len(got) != 0 {
		t.Fatalf("slots without a timezone: %v", got)
	}
}

// vendorWithStatus2 gives the user a second, unrelated active vendor.
func vendorWithStatus2(t *testing.T, client *laraveltest.Client, user models.User) models.Vendor {
	t.Helper()

	fx := newVendorFixtures(client)
	vendor := models.Vendor{
		UserID: user.ID, CategoryID: fx.category.ID, CountryID: fx.country.ID,
		Name: "Rival Plumbing", Type: models.VendorTypeCompany,
		Email: "rival-" + user.Email, Phone: "5557654321", Status: models.VendorStatusActive,
	}
	verifiedAt := user.CreatedAt
	vendor.EmailVerifiedAt = &verifiedAt
	if err := model.Create(client.Context(), &vendor); err != nil {
		t.Fatalf("creating a vendor: %v", err)
	}

	return vendor
}

func timeOff(t *testing.T, client *laraveltest.Client, vendor models.Vendor, day, from, until string) {
	t.Helper()

	block := models.VendorTimeOff{VendorID: vendor.ID, Date: day, FromTime: from, UntilTime: until}
	if err := model.Create(client.Context(), &block); err != nil {
		t.Fatalf("creating time off: %v", err)
	}
}

func TestPartialTimeOffRemovesEverySlotItOverlaps(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client) // Mondays 09:00 to 11:00 in Athens, 30-minute slots
	timeOff(t, client, vendor, "2027-03-08", "09:45", "10:15")

	// 09:30 and 10:00 each overlap the block by 15 minutes; 09:00 and 10:30 do not.
	want := []string{"2027-03-08 07:00", "2027-03-08 08:30"}
	if got := freeSlots(t, client, vendor, "2027-03-08"); !equalStrings(got, want) {
		t.Fatalf("slots = %v, want %v", got, want)
	}

	// Other days are untouched.
	if got := freeSlots(t, client, vendor, "2027-03-15"); len(got) != 4 {
		t.Fatalf("the next Monday has %v", got)
	}
}

func TestATimeOffBlockTouchingASlotOnlyAtItsEdgeKeepsIt(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	timeOff(t, client, vendor, "2027-03-08", "09:30", "10:00")

	want := []string{"2027-03-08 07:00", "2027-03-08 08:00", "2027-03-08 08:30"}
	if got := freeSlots(t, client, vendor, "2027-03-08"); !equalStrings(got, want) {
		t.Fatalf("slots = %v, want %v", got, want)
	}
}

func TestSeveralTimeOffBlocksOnOneDayAllApply(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	timeOff(t, client, vendor, "2027-03-08", "09:00", "09:30")
	timeOff(t, client, vendor, "2027-03-08", "10:30", "11:00")

	want := []string{"2027-03-08 07:30", "2027-03-08 08:00"}
	if got := freeSlots(t, client, vendor, "2027-03-08"); !equalStrings(got, want) {
		t.Fatalf("slots = %v, want %v", got, want)
	}
}

func TestSlotIsFreeReportsABadTimezone(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	if err := model.Update(client.Context(), &vendor, db.Values{"timezone": "Not/AZone"}); err != nil {
		t.Fatal(err)
	}

	free, err := models.SlotIsFree(client.Context(), vendor, slotAStart, 30*time.Minute, models.ByUser)
	if err == nil {
		t.Fatalf("free = %v with no error, want the timezone error", free)
	}
}
