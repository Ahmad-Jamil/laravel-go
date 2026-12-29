package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/tests"
)

type slotList struct {
	Slots []string `json:"slots"`
}

func hasSlot(slots []string, want string) bool {
	for _, slot := range slots {
		if slot == want {
			return true
		}
	}

	return false
}

func TestAVendorBooksAWalkInInsideTheMinimumNotice(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	if err := model.Update(client.Context(), &vendor, db.Values{"min_notice_minutes": 120}); err != nil {
		t.Fatal(err)
	}
	client.TravelTo(time.Date(2027, 3, 8, 6, 0, 0, 0, time.UTC)) // slotA is an hour away

	customerSees := client.Get(fmt.Sprintf("/vendors/%d/slots?date=2027-03-08", vendor.ID)).AssertOK().JSON[slotList]()
	if hasSlot(customerSees.Slots, slotA) {
		t.Errorf("customers are offered a slot inside the notice: %v", customerSees.Slots)
	}

	vendorSees := client.ActingAs(&owner).Get("/vendor/slots?date=2027-03-08").AssertOK().JSON[slotList]()
	if !hasSlot(vendorSees.Slots, slotA) {
		t.Errorf("the vendor is not offered their own slot: %v", vendorSees.Slots)
	}

	client.ActingAs(&owner).Post("/vendor/appointments", phoneBooking(vendor, url.Values{"name": {"Walk-in"}})).
		AssertRedirect("/appointments?tab=with-me")
	client.AssertDatabaseCount("appointments", 1)
}

func TestAVendorBooksBeyondTheHorizonButNeverInThePast(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client) // the clock reads Monday 2027-03-01
	owner := vendorOwner(t, client, vendor)
	if err := model.Update(client.Context(), &vendor, db.Values{"booking_horizon_days": 7}); err != nil {
		t.Fatal(err)
	}
	far := "2027-03-22T07:00:00Z"

	client.ActingAs(&owner).Post("/vendor/appointments", phoneBooking(vendor, url.Values{"name": {"Far"}, "starts_at": {far}})).
		AssertRedirect("/appointments?tab=with-me")
	client.ActingAs(&owner).Post("/vendor/appointments", phoneBooking(vendor, url.Values{"name": {"Past"}, "starts_at": {"2027-02-22T07:00:00Z"}})).
		AssertInvalid("starts_at")

	customer := client.Create(factories.User)
	client.ActingAs(&customer).Post(bookURL(vendor), url.Values{"starts_at": {"2027-03-29T07:00:00Z"}}).AssertInvalid("starts_at")
}

func TestAVendorMovesAnAppointmentInsideTheMinimumNotice(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer := client.Create(factories.User)
	appointment := bookedFor(t, client, vendor, customer, "2027-03-08T08:00:00Z")
	if err := model.Update(client.Context(), &vendor, db.Values{"min_notice_minutes": 120}); err != nil {
		t.Fatal(err)
	}
	client.TravelTo(time.Date(2027, 3, 8, 6, 0, 0, 0, time.UTC))

	client.ActingAs(&owner).Put(appointmentURL(appointment), url.Values{"starts_at": {slotA}}).AssertRedirect("/appointments?tab=with-me")

	if got := reload(t, client, appointment); got.StartsAt.UTC().Format(time.RFC3339) != slotA {
		t.Errorf("starts_at = %s, the vendor's move was refused", got.StartsAt)
	}
	list := client.ActingAs(&owner).Get(fmt.Sprintf("/vendors/%d/slots?date=2027-03-08&appointment_id=%d", vendor.ID, appointment.ID)).AssertOK().JSON[slotList]()
	if !hasSlot(list.Slots, slotB) {
		t.Errorf("the vendor is not offered a slot inside the notice to move to: %v", list.Slots)
	}
}
