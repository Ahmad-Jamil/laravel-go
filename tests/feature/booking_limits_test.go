package feature_test

import (
	"net/url"
	"sync"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

const (
	dayFullMessage   = "This vendor takes no more bookings that day."
	tooManyMessage   = "You already hold the most bookings this vendor allows."
	slotC            = "2027-03-08T08:00:00Z" // 10:00 in Athens
	nextMondaySlot   = "2027-03-15T07:00:00Z"
	limitsDay        = "2027-03-08"
	limitsVendorPage = "/vendor/settings"
)

func withLimits(t *testing.T, client *laraveltest.Client, vendor *models.Vendor, values db.Values) {
	t.Helper()

	if err := model.Update(client.Context(), vendor, values); err != nil {
		t.Fatal(err)
	}
}

func limitSlots(t *testing.T, client *laraveltest.Client, vendor models.Vendor, by string) []time.Time {
	t.Helper()

	slots, err := models.FreeSlots(client.Context(), vendor, limitsDay, 30*time.Minute, by)
	if err != nil {
		t.Fatal(err)
	}

	return slots
}

func TestTheDailyLimitHidesTheDayOnceFull(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	withLimits(t, client, &vendor, db.Values{"max_per_day": 2})

	mustBook(t, client, vendor, slotA)
	if len(limitSlots(t, client, vendor, models.ByUser)) == 0 {
		t.Fatal("the day is hidden after one booking of two")
	}
	mustBook(t, client, vendor, slotB)

	if got := limitSlots(t, client, vendor, models.ByUser); len(got) != 0 {
		t.Errorf("free slots on a full day = %v, want none", got)
	}
	if len(limitSlots(t, client, vendor, models.ByVendor)) == 0 {
		t.Error("the vendor sees no free slots, but is not held to the limit")
	}

	third := client.Create(factories.User)
	client.ActingAs(&third).Post(bookURL(vendor), url.Values{"starts_at": {slotC}}).
		AssertInvalidMessage("starts_at", dayFullMessage)

	// Another day is not affected.
	mustBook(t, client, vendor, nextMondaySlot)
}

func TestTheDailyLimitCountsPendingRequests(t *testing.T) {
	client := tests.New(t)
	vendor := approvingVendor(t, client)
	withLimits(t, client, &vendor, db.Values{"max_per_day": 1})

	requested(t, client, vendor, slotA)

	if got := limitSlots(t, client, vendor, models.ByUser); len(got) != 0 {
		t.Errorf("free slots = %v, want none with the only place requested", got)
	}
}

func TestConcurrentBookingsForTheLastPlaceLetOneThrough(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	withLimits(t, client, &vendor, db.Values{"max_per_day": 1})

	// As in TestConcurrentOverlappingBookingsLetOnlyOneThrough, the test database takes the bookings in turns.
	for week := range 6 {
		monday := slotAStart.AddDate(0, 0, 7*week)
		starts := []time.Time{monday, monday.Add(30 * time.Minute)}
		errs := make([]error, 2)
		var wg sync.WaitGroup
		for i, start := range starts {
			customer := client.Create(factories.User)
			wg.Go(func() {
				errs[i] = actions.BookAppointment(db.Concurrent(client.Context()), vendor, customer.ID, nil, start, nil, nil)
			})
		}
		wg.Wait()

		won := 0
		for _, err := range errs {
			if err == nil {
				won++
			} else if err != actions.ErrDayFull {
				t.Fatalf("week %d: unexpected error %v", week, err)
			}
		}
		if won != 1 {
			t.Fatalf("week %d: %d bookings took the last place (%v), want one", week, won, errs)
		}
	}

	client.AssertDatabaseCount("appointments", 6)
}

func TestTheCustomerLimitCountsOnlyUpcoming(t *testing.T) {
	client := tests.New(t)
	vendor := approvingVendor(t, client)
	withLimits(t, client, &vendor, db.Values{"max_active_per_customer": 1})
	customer := client.Create(factories.User)
	completedAppointment(t, client, vendor, customer, "2027-02-22T07:00:00Z")
	browser := client.ActingAs(&customer)

	browser.Post(bookURL(vendor), url.Values{"starts_at": {slotA}}).AssertRedirect("/appointments?tab=by-me")
	// The first is only a request, and it still counts.
	browser.Post(bookURL(vendor), url.Values{"starts_at": {nextMondaySlot}}).
		AssertInvalidMessage("starts_at", tooManyMessage)

	// Someone else is not held to this customer's count.
	mustBook(t, client, vendor, slotC)
}

func TestTheVendorIsNotHeldToTheLimits(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	withLimits(t, client, &vendor, db.Values{"max_per_day": 1, "max_active_per_customer": 1})
	mustBook(t, client, vendor, slotB)
	owner := vendorOwner(t, client, vendor)

	client.ActingAs(&owner).Post("/vendor/appointments", phoneBooking(vendor, url.Values{"name": {"Maria"}})).
		AssertRedirect("/appointments?tab=with-me")
	client.AssertDatabaseCount("appointments", 2)
}

func TestTheLimitsAreSetInTheSettings(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	browser := client.ActingAs(&owner)

	browser.Put(limitsVendorPage, url.Values{"booking_enabled": {"1"}, "max_per_day": {"101"}}).AssertInvalid("max_per_day")
	browser.Put(limitsVendorPage, url.Values{"booking_enabled": {"1"}, "max_active_per_customer": {"21"}}).AssertInvalid("max_active_per_customer")

	browser.Put(limitsVendorPage, url.Values{
		"booking_enabled": {"1"}, "requires_approval": {"1"}, "max_per_day": {"8"}, "max_active_per_customer": {"2"},
	}).AssertRedirect(limitsVendorPage)
	saved := reloadVendor(t, client, vendor)
	if !saved.RequiresApproval || saved.MaxPerDay == nil || *saved.MaxPerDay != 8 || saved.MaxActivePerCustomer == nil || *saved.MaxActivePerCustomer != 2 {
		t.Errorf("settings = approval %v, per day %v, per customer %v", saved.RequiresApproval, saved.MaxPerDay, saved.MaxActivePerCustomer)
	}

	// 0 is no limit, and an unchecked box turns approval off.
	browser.Put(limitsVendorPage, url.Values{"booking_enabled": {"1"}, "max_per_day": {"0"}, "max_active_per_customer": {"0"}}).
		AssertRedirect(limitsVendorPage)
	saved = reloadVendor(t, client, vendor)
	if saved.RequiresApproval || saved.MaxPerDay != nil || saved.MaxActivePerCustomer != nil {
		t.Errorf("settings = approval %v, per day %v, per customer %v, want all off", saved.RequiresApproval, saved.MaxPerDay, saved.MaxActivePerCustomer)
	}
	browser.Get(limitsVendorPage).AssertProp("settings.max_per_day", float64(0))
}

func TestLimitErrorsAreTranslated(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	withLimits(t, client, &vendor, db.Values{"max_per_day": 1, "max_active_per_customer": 1})
	customer := userSpeaking(t, client, "ar")
	browser := client.ActingAs(&customer)

	browser.Post(bookURL(vendor), url.Values{"starts_at": {slotA}}).AssertRedirect("/appointments?tab=by-me")
	browser.Post(bookURL(vendor), url.Values{"starts_at": {nextMondaySlot}}).
		AssertInvalidMessage("starts_at", "لديك بالفعل أكبر عدد من الحجوزات يسمح به مقدّم الخدمة.")

	arabic, err := model.Query[models.Profile]().WhereEq("user_id", customer.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	other := client.Create(factories.User)
	if err := model.Create(client.Context(), &models.Profile{UserID: other.ID, LanguageID: arabic.LanguageID}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&other).Post(bookURL(vendor), url.Values{"starts_at": {slotC}}).
		AssertInvalidMessage("starts_at", "لا يقبل مقدّم الخدمة حجوزات أخرى في ذلك اليوم.")
}
