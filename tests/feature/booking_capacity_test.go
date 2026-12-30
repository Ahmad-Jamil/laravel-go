package feature_test

import (
	"net/url"
	"strconv"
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

const slotTakenMessage = "That time is no longer available."

// withSeats lets the vendor take that many appointments at the same time.
func withSeats(t *testing.T, client *laraveltest.Client, vendor *models.Vendor, seats int) {
	t.Helper()

	if err := model.Update(client.Context(), vendor, db.Values{"capacity": seats}); err != nil {
		t.Fatal(err)
	}
}

func at(t *testing.T, slot string) time.Time {
	t.Helper()

	moment, err := time.Parse(time.RFC3339, slot)
	if err != nil {
		t.Fatal(err)
	}

	return moment
}

// offered reports whether FreeSlots lists the slot for customers, for an appointment of that length.
func offered(t *testing.T, client *laraveltest.Client, vendor models.Vendor, slot string, length time.Duration) bool {
	t.Helper()

	free, err := models.SlotIsFree(client.Context(), vendor, at(t, slot), length, models.ByUser)
	if err != nil {
		t.Fatal(err)
	}

	return free
}

func bookAs(t *testing.T, client *laraveltest.Client, vendor models.Vendor, service *models.VendorService, slot string) error {
	t.Helper()

	_, err := booked(t, client, vendor, service, slot)

	return err
}

// booked books the slot for a new customer the way the booking form does, so the appointment takes a seat.
func booked(t *testing.T, client *laraveltest.Client, vendor models.Vendor, service *models.VendorService, slot string) (models.Appointment, error) {
	t.Helper()

	customer := client.Create(factories.User)
	if err := actions.BookAppointment(client.Context(), vendor, customer.ID, service, at(t, slot), nil, nil); err != nil {
		return models.Appointment{}, err
	}

	return model.Query[models.Appointment]().WhereEq("user_id", customer.ID).First(client.Context())
}

func mustBook(t *testing.T, client *laraveltest.Client, vendor models.Vendor, slot string) models.Appointment {
	t.Helper()

	appointment, err := booked(t, client, vendor, nil, slot)
	if err != nil {
		t.Fatal(err)
	}

	return appointment
}

func seatOf(t *testing.T, client *laraveltest.Client, appointment models.Appointment) int {
	t.Helper()

	got := reload(t, client, appointment)
	if got.Seat == nil {
		return 0
	}

	return *got.Seat
}

func TestAVendorWithThreeSeatsTakesThreeBookingsAtTheSameTime(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	withSeats(t, client, &vendor, 3)

	seats := map[int]bool{}
	for range 3 {
		customer := client.Create(factories.User)
		client.ActingAs(&customer).Post(bookURL(vendor), url.Values{"starts_at": {slotA}}).AssertRedirect("/appointments?tab=by-me")

		booked, err := model.Query[models.Appointment]().WhereEq("user_id", customer.ID).First(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		seats[seatOf(t, client, booked)] = true
	}
	if len(seats) != 3 || seats[0] {
		t.Errorf("seats = %v, want 1, 2 and 3", seats)
	}

	fourth := client.Create(factories.User)
	client.ActingAs(&fourth).Post(bookURL(vendor), url.Values{"starts_at": {slotA}}).
		AssertInvalidMessage("starts_at", slotTakenMessage)
}

func TestTheSlotStaysOfferedUntilEverySeatIsTaken(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	withSeats(t, client, &vendor, 3)

	for booked := range 3 {
		if !offered(t, client, vendor, slotA, 30*time.Minute) {
			t.Fatalf("slotA is not offered after %d bookings", booked)
		}
		if err := bookAs(t, client, vendor, nil, slotA); err != nil {
			t.Fatal(err)
		}
	}

	if offered(t, client, vendor, slotA, 30*time.Minute) {
		t.Error("slotA is still offered with every seat taken")
	}
}

func TestMixedLengthsUseASeatThatIsFreeForTheWholeSlot(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	withSeats(t, client, &vendor, 2)
	hour := addService(t, client, vendor, "Colour", 60, 5000)
	half := addService(t, client, vendor, "Cut", 30, 2000)

	if err := bookAs(t, client, vendor, &hour, slotA); err != nil {
		t.Fatal(err)
	}
	if err := bookAs(t, client, vendor, &half, slotB); err != nil {
		t.Fatal(err)
	}

	// Seat 1 is busy until 10:00 and seat 2 from 09:30 to 10:00, so neither is free from 09:30 to 10:30.
	if offered(t, client, vendor, slotB, time.Hour) {
		t.Error("an hour at 09:30 is offered, but no seat is free for all of it")
	}
	if !offered(t, client, vendor, "2027-03-08T08:00:00Z", time.Hour) {
		t.Error("an hour at 10:00 is not offered, but both seats are free")
	}
	if err := bookAs(t, client, vendor, &hour, slotB); err != actions.ErrSlotTaken {
		t.Errorf("booking an hour at 09:30 = %v, want ErrSlotTaken", err)
	}
}

func TestTheBufferAppliesPerSeat(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	withSeats(t, client, &vendor, 2)
	if err := model.Update(client.Context(), &vendor, db.Values{"buffer_minutes": 15}); err != nil {
		t.Fatal(err)
	}

	// With the buffer, slots start every 45 minutes: 09:00, 09:45 and 10:30.
	next := "2027-03-08T07:45:00Z"
	if err := bookAs(t, client, vendor, nil, slotA); err != nil {
		t.Fatal(err)
	}
	if err := bookAs(t, client, vendor, nil, next); err != nil {
		t.Fatal(err)
	}
	if !offered(t, client, vendor, slotA, 30*time.Minute) || !offered(t, client, vendor, next, 30*time.Minute) {
		t.Error("the second seat should still be free at 09:00 and 09:45")
	}

	if err := bookAs(t, client, vendor, nil, slotA); err != nil {
		t.Fatal(err)
	}
	// Both seats are busy at 09:00, and 09:45 is the end of one of them plus its buffer.
	if offered(t, client, vendor, slotA, 30*time.Minute) {
		t.Error("09:00 is offered with both seats taken")
	}
	if !offered(t, client, vendor, next, 30*time.Minute) {
		t.Error("09:45 should be free in the seat whose 09:00 appointment ends with its buffer at 09:45")
	}
}

func TestMovingKeepsOrChangesTheSeatWithoutBlockingItself(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	withSeats(t, client, &vendor, 2)
	hour := addService(t, client, vendor, "Colour", 60, 5000)

	first := mustBook(t, client, vendor, slotA)
	colour, err := booked(t, client, vendor, &hour, slotA)
	if err != nil {
		t.Fatal(err)
	}
	if seatOf(t, client, first) != 1 || seatOf(t, client, colour) != 2 {
		t.Fatalf("seats = %d and %d, want 1 and 2", seatOf(t, client, first), seatOf(t, client, colour))
	}

	// Seat 2 is busy until 10:00, and in seat 1 only the appointment itself overlaps 09:30.
	if err := actions.RescheduleAppointment(client.Context(), &first, vendor, at(t, slotB), models.ByVendor); err != nil {
		t.Fatalf("moving within its own seat: %v", err)
	}
	if got := seatOf(t, client, first); got != 1 {
		t.Errorf("seat after the move = %d, want 1", got)
	}

	// Someone takes seat 1 at 10:00, so moving there needs seat 2, free again once the colour ends.
	if third := mustBook(t, client, vendor, "2027-03-08T08:00:00Z"); seatOf(t, client, third) != 1 {
		t.Fatalf("third seat = %d, want 1", seatOf(t, client, third))
	}
	if err := actions.RescheduleAppointment(client.Context(), &first, vendor, at(t, "2027-03-08T08:00:00Z"), models.ByVendor); err != nil {
		t.Fatalf("moving to 10:00: %v", err)
	}
	if got := seatOf(t, client, first); got != 2 {
		t.Errorf("seat after moving to 10:00 = %d, want 2", got)
	}
}

func TestCancellingFreesTheSeat(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	withSeats(t, client, &vendor, 2)

	first := mustBook(t, client, vendor, slotA)
	if err := bookAs(t, client, vendor, nil, slotA); err != nil {
		t.Fatal(err)
	}
	if offered(t, client, vendor, slotA, 30*time.Minute) {
		t.Fatal("slotA is offered with both seats taken")
	}

	if err := actions.CancelAppointment(client.Context(), &first, models.CancelledByUser); err != nil {
		t.Fatal(err)
	}

	if got := reload(t, client, first); got.Seat != nil {
		t.Errorf("seat = %d, want none once cancelled", *got.Seat)
	}
	if err := bookAs(t, client, vendor, nil, slotA); err != nil {
		t.Errorf("booking the freed seat: %v", err)
	}
}

func TestACustomerCannotBookTwoSeatsAtOnce(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	withSeats(t, client, &vendor, 3)
	hour := addService(t, client, vendor, "Colour", 60, 5000)
	customer := client.Create(factories.User)
	browser := client.ActingAs(&customer)

	browser.Post(bookURL(vendor), url.Values{"starts_at": {slotA}, "service_id": {strconv.FormatInt(hour.ID, 10)}}).
		AssertRedirect("/appointments?tab=by-me")
	browser.Post(bookURL(vendor), url.Values{"starts_at": {slotB}, "service_id": {strconv.FormatInt(hour.ID, 10)}}).
		AssertInvalidMessage("starts_at", "You already have an appointment at that time.")

	// Right after it, with no overlap, is fine.
	browser.Post(bookURL(vendor), url.Values{"starts_at": {"2027-03-08T08:00:00Z"}, "service_id": {strconv.FormatInt(hour.ID, 10)}}).
		AssertRedirect("/appointments?tab=by-me")
	client.AssertDatabaseCount("appointments", 2)
}

func TestTheVendorCanBookTwoCustomersAtOnceByPhone(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	withSeats(t, client, &vendor, 2)
	owner := vendorOwner(t, client, vendor)
	browser := client.ActingAs(&owner)

	browser.Post("/vendor/appointments", phoneBooking(vendor, url.Values{"name": {"Maria"}})).
		AssertRedirect("/appointments?tab=with-me")
	browser.Post("/vendor/appointments", phoneBooking(vendor, url.Values{"name": {"Maria"}})).
		AssertRedirect("/appointments?tab=with-me")

	client.AssertDatabaseCount("appointments", 2)
}

func TestConcurrentBookingsForTheLastSeatLetOneThrough(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	withSeats(t, client, &vendor, 2)

	// As in TestConcurrentOverlappingBookingsLetOnlyOneThrough, the test database takes the bookings in turns.
	for week := range 6 {
		monday := slotAStart.AddDate(0, 0, 7*week)
		taken := client.Create(factories.User)
		if err := actions.BookAppointment(client.Context(), vendor, taken.ID, nil, monday, nil, nil); err != nil {
			t.Fatal(err)
		}

		first, second := client.Create(factories.User), client.Create(factories.User)
		errs := make([]error, 2)
		var wg sync.WaitGroup
		for i, customer := range []models.User{first, second} {
			wg.Go(func() {
				errs[i] = actions.BookAppointment(db.Concurrent(client.Context()), vendor, customer.ID, nil, monday, nil, nil)
			})
		}
		wg.Wait()

		won := 0
		for _, err := range errs {
			if err == nil {
				won++
			} else if err != actions.ErrSlotTaken {
				t.Fatalf("week %d: unexpected error %v", week, err)
			}
		}
		if won != 1 {
			t.Fatalf("week %d: %d bookings took the last seat (%v), want one", week, won, errs)
		}
	}

	client.AssertDatabaseCount("appointments", 12)
}

func TestOneSeatBehavesAsBefore(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	if vendor.Capacity != 1 {
		t.Fatalf("capacity = %d, want 1 by default", vendor.Capacity)
	}

	appointment := mustBook(t, client, vendor, slotA)
	if got := seatOf(t, client, appointment); got != 1 {
		t.Errorf("seat = %d, want 1", got)
	}
	if offered(t, client, vendor, slotA, 30*time.Minute) {
		t.Error("slotA is offered while booked")
	}

	someone := client.Create(factories.User)
	client.ActingAs(&someone).Post(bookURL(vendor), url.Values{"starts_at": {slotA}}).
		AssertInvalidMessage("starts_at", slotTakenMessage)
}

func TestLoweringCapacityKeepsExistingBookings(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	withSeats(t, client, &vendor, 2)
	owner := vendorOwner(t, client, vendor)
	first := mustBook(t, client, vendor, slotA)
	second := mustBook(t, client, vendor, slotA)

	client.ActingAs(&owner).Put("/vendor/settings", url.Values{"booking_enabled": {"1"}, "listed": {"1"}, "capacity": {"1"}}).
		AssertRedirect("/vendor/settings").
		AssertSessionHas("status", "Settings saved. Upcoming appointments already take 2 at the same time. They stay booked: only new bookings see the new number.")

	if reloadVendor(t, client, vendor).Capacity != 1 {
		t.Error("capacity was not saved")
	}
	for _, appointment := range []models.Appointment{first, second} {
		if got := reload(t, client, appointment); got.Status != models.AppointmentBooked {
			t.Errorf("appointment %d is %s, want still booked", got.ID, got.Status)
		}
	}
	// One chair now, and two people already sit at 09:00.
	if offered(t, client, vendor, slotA, 30*time.Minute) {
		t.Error("slotA is offered after lowering the capacity")
	}
	if !offered(t, client, vendor, slotB, 30*time.Minute) {
		t.Error("slotB should stay free")
	}
}

func TestCapacityIsValidated(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	browser := client.ActingAs(&owner)

	for _, value := range []string{"0", "21", "two"} {
		browser.Put("/vendor/settings", url.Values{"booking_enabled": {"1"}, "listed": {"1"}, "capacity": {value}}).AssertInvalid("capacity")
	}
	browser.Put("/vendor/settings", url.Values{"booking_enabled": {"1"}, "listed": {"1"}, "capacity": {"20"}}).AssertRedirect("/vendor/settings")
	browser.Get("/vendor/settings").AssertProp("settings.capacity", float64(20))
}

func TestTheCapacityErrorIsTranslated(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	withSeats(t, client, &vendor, 2)
	customer := client.Create(factories.User)
	speaks(t, client, customer, "ar")
	browser := client.ActingAs(&customer)

	browser.Post(bookURL(vendor), url.Values{"starts_at": {slotA}}).AssertRedirect("/appointments?tab=by-me")
	browser.Post(bookURL(vendor), url.Values{"starts_at": {slotA}}).
		AssertInvalidMessage("starts_at", "لديك موعد بالفعل في هذا الوقت.")
}
