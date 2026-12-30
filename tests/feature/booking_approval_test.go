package feature_test

import (
	"fmt"
	"net/url"
	"slices"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

// approvingVendor is availableVendor with bookings that wait for the vendor to accept them.
func approvingVendor(t *testing.T, client *laraveltest.Client) models.Vendor {
	t.Helper()

	vendor := availableVendor(t, client)
	if err := model.Update(client.Context(), &vendor, db.Values{"requires_approval": true}); err != nil {
		t.Fatal(err)
	}

	return vendor
}

// requested has a new customer ask for the slot, and returns the request.
func requested(t *testing.T, client *laraveltest.Client, vendor models.Vendor, slot string) (models.User, models.Appointment) {
	t.Helper()

	customer := client.Create(factories.User)
	client.ActingAs(&customer).Post(bookURL(vendor), url.Values{"starts_at": {slot}}).AssertRedirect("/appointments?tab=by-me")

	request, err := model.Query[models.Appointment]().WhereEq("user_id", customer.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return customer, request
}

func approvalURL(appointment models.Appointment) string {
	return fmt.Sprintf("/appointments/%d/approval", appointment.ID)
}

func expire(client *laraveltest.Client) {
	client.Command("appointments:expire").AssertSuccessful()
}

func typesOf(notifications []models.Notification) []string {
	kinds := make([]string, len(notifications))
	for i, n := range notifications {
		kinds[i] = n.Type
	}

	return kinds
}

func TestABookingWithAVendorWhoApprovesIsPending(t *testing.T) {
	client := tests.New(t)
	vendor := approvingVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	emails := mailtest.New(client)

	customer := client.Create(factories.User)
	client.ActingAs(&customer).Post(bookURL(vendor), url.Values{"starts_at": {slotA}}).
		AssertRedirect("/appointments?tab=by-me").
		AssertSessionHas("status", "Request sent. The vendor has 24 hours to accept it.")
	request, err := model.Query[models.Appointment]().WhereEq("user_id", customer.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if request.Status != models.AppointmentPending {
		t.Errorf("status = %s, want pending", request.Status)
	}
	if want := mondayMorning.Add(24 * time.Hour); request.ExpiresAt == nil || !request.ExpiresAt.Equal(want) {
		t.Errorf("expires at %v, want %v", request.ExpiresAt, want)
	}
	if got := typesOf(notificationsOf(t, client, owner)); len(got) != 1 || got[0] != models.NotificationRequested {
		t.Errorf("vendor notifications = %v, want one request", got)
	}
	// The customer is told once the vendor answers, not now.
	emails.AssertQueued(func(_ mails.AppointmentNotice, email mail.QueuedEmail) bool { return email.HasTo(owner.Email) })
	emails.AssertQueuedTimes[mails.AppointmentNotice](1)

	client.ActingAs(&customer).Get("/appointments").AssertProp("booked_by_me.upcoming.0.status", models.AppointmentPending)
	client.ActingAs(&owner).Get("/appointments?tab=with-me&view=list").AssertProp("booked_with_me.upcoming.0.status", models.AppointmentPending)
}

func TestAPendingRequestHoldsTheSlot(t *testing.T) {
	client := tests.New(t)
	vendor := approvingVendor(t, client)
	requested(t, client, vendor, slotA)

	if offered(t, client, vendor, slotA, 30*time.Minute) {
		t.Error("the requested slot is still offered")
	}
	other := client.Create(factories.User)
	client.ActingAs(&other).Post(bookURL(vendor), url.Values{"starts_at": {slotA}}).
		AssertInvalidMessage("starts_at", slotTakenMessage)
}

func TestTheVendorAcceptsAndTheCustomerIsTold(t *testing.T) {
	client := tests.New(t)
	vendor := approvingVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer, request := requested(t, client, vendor, slotA)
	emails := mailtest.New(client)

	client.ActingAs(&owner).Put(approvalURL(request), url.Values{"decision": {"accept"}}).
		AssertRedirect("/appointments?tab=with-me").
		AssertSessionHas("status", "Request accepted.")

	got := reload(t, client, request)
	if got.Status != models.AppointmentBooked || got.ExpiresAt != nil || got.BookedStartsAt == nil {
		t.Errorf("appointment = %s, expires %v, want booked with no expiry", got.Status, got.ExpiresAt)
	}
	if kinds := typesOf(notificationsOf(t, client, customer)); len(kinds) != 1 || kinds[0] != models.NotificationAccepted {
		t.Errorf("customer notifications = %v, want one acceptance", kinds)
	}
	emails.AssertQueued(func(m mails.AppointmentNotice, email mail.QueuedEmail) bool {
		return email.HasTo(customer.Email) && m.Calendar != nil
	})

	// Answering again finds no request.
	client.ActingAs(&owner).Put(approvalURL(request), url.Values{"decision": {"decline"}}).AssertNotFound()
}

func TestTheVendorDeclinesAndTheSlotIsFree(t *testing.T) {
	client := tests.New(t)
	vendor := approvingVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer, request := requested(t, client, vendor, slotA)
	waiter := client.Create(factories.User)
	waiting(t, client, vendor, waiter, "2027-03-08")

	client.ActingAs(&owner).Put(approvalURL(request), url.Values{"decision": {"decline"}}).
		AssertRedirect("/appointments?tab=with-me").
		AssertSessionHas("status", "Request declined.")

	got := reload(t, client, request)
	if got.Status != models.AppointmentCancelled || got.CancelledBy == nil || *got.CancelledBy != models.CancelledByVendor || got.BookedStartsAt != nil || got.Seat != nil {
		t.Errorf("appointment = %+v, want cancelled by the vendor, with the slot freed", got)
	}
	if !offered(t, client, vendor, slotA, 30*time.Minute) {
		t.Error("the declined slot is not offered again")
	}
	if kinds := typesOf(notificationsOf(t, client, customer)); len(kinds) != 1 || kinds[0] != models.NotificationDeclined {
		t.Errorf("customer notifications = %v, want one decline", kinds)
	}
	if kinds := typesOf(notificationsOf(t, client, waiter)); len(kinds) != 1 || kinds[0] != models.NotificationSlotFree {
		t.Errorf("waiting customer notifications = %v, want the slot", kinds)
	}
}

func TestOnlyTheVendorAnswersARequest(t *testing.T) {
	client := tests.New(t)
	vendor := approvingVendor(t, client)
	customer, request := requested(t, client, vendor, slotA)
	stranger := client.Create(factories.User)

	rival := vendorOwner(t, client, availableVendor(t, client))
	client.ActingAs(&customer).Put(approvalURL(request), url.Values{"decision": {"accept"}}).AssertRedirect("/vendor")
	client.ActingAs(&stranger).Put(approvalURL(request), url.Values{"decision": {"accept"}}).AssertRedirect("/vendor")
	client.ActingAs(&rival).Put(approvalURL(request), url.Values{"decision": {"accept"}}).AssertNotFound()
	owner := vendorOwner(t, client, vendor)
	client.ActingAs(&owner).Put(approvalURL(request), url.Values{"decision": {"maybe"}}).AssertInvalid("decision")

	if got := reload(t, client, request); got.Status != models.AppointmentPending {
		t.Errorf("status = %s, want pending", got.Status)
	}
}

func TestAnUnansweredRequestExpiresAfter24Hours(t *testing.T) {
	client := tests.New(t)
	vendor := approvingVendor(t, client)
	customer, request := requested(t, client, vendor, slotA)

	client.TravelTo(mondayMorning.Add(24*time.Hour - time.Minute))
	expire(client)
	if got := reload(t, client, request); got.Status != models.AppointmentPending {
		t.Fatalf("status = %s a minute early, want pending", got.Status)
	}

	client.TravelTo(mondayMorning.Add(24 * time.Hour))
	expire(client)
	expire(client)

	got := reload(t, client, request)
	if got.Status != models.AppointmentCancelled || got.BookedStartsAt != nil {
		t.Errorf("appointment = %s, want cancelled with the slot freed", got.Status)
	}
	if kinds := typesOf(notificationsOf(t, client, customer)); len(kinds) != 1 || kinds[0] != models.NotificationExpired {
		t.Errorf("customer notifications = %v, want one expiry", kinds)
	}
}

func TestARequestExpiresAtItsStartIfThatIsSooner(t *testing.T) {
	client := tests.New(t)
	vendor := approvingVendor(t, client)
	// Monday at 10:30 in Athens, half an hour after the clock.
	soon := "2027-03-01T08:30:00Z"
	_, request := requested(t, client, vendor, soon)

	if want := at(t, soon); request.ExpiresAt == nil || !request.ExpiresAt.Equal(want) {
		t.Errorf("expires at %v, want the start %v", request.ExpiresAt, want)
	}

	client.TravelTo(at(t, soon))
	expire(client)
	if got := reload(t, client, request); got.Status != models.AppointmentCancelled {
		t.Errorf("status = %s, want cancelled at its start", got.Status)
	}
}

func TestAcceptRacingExpiryHasOneWinner(t *testing.T) {
	client := tests.New(t)
	vendor := approvingVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer, request := requested(t, client, vendor, slotA)

	// Past its expiry, before the command ran: the vendor is too late.
	client.TravelTo(mondayMorning.Add(25 * time.Hour))
	client.ActingAs(&owner).Put(approvalURL(request), url.Values{"decision": {"accept"}}).AssertNotFound()

	stale := request
	expire(client)
	if err := actions.AcceptRequest(client.Context(), &stale); err != actions.ErrNotPending {
		t.Errorf("accepting an expired request = %v, want ErrNotPending", err)
	}

	if got := reload(t, client, request); got.Status != models.AppointmentCancelled {
		t.Errorf("status = %s, want cancelled by the expiry", got.Status)
	}
	if kinds := typesOf(notificationsOf(t, client, customer)); len(kinds) != 1 {
		t.Errorf("customer notifications = %v, want only the expiry", kinds)
	}
}

func TestPhoneBookingsAreNeverPending(t *testing.T) {
	client := tests.New(t)
	vendor := approvingVendor(t, client)

	appointment := bookedByVendorFor(t, client, vendor, callerWithPhone(t, client, vendor, callerPhone))

	if appointment.Status != models.AppointmentBooked || appointment.ExpiresAt != nil {
		t.Errorf("phone booking = %s, want booked", appointment.Status)
	}
}

func TestTheCustomerCancelsAPendingRequest(t *testing.T) {
	client := tests.New(t)
	vendor := approvingVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer, request := requested(t, client, vendor, slotA)
	browser := client.ActingAs(&customer)

	// A request is not moved: it is cancelled and asked again.
	browser.Put(fmt.Sprintf("/appointments/%d", request.ID), url.Values{"starts_at": {slotB}}).AssertNotFound()

	browser.Delete(fmt.Sprintf("/appointments/%d", request.ID)).AssertRedirect("/appointments?tab=by-me")

	if got := reload(t, client, request); got.Status != models.AppointmentCancelled || got.BookedStartsAt != nil {
		t.Errorf("status = %s, want cancelled", got.Status)
	}
	if kinds := typesOf(notificationsOf(t, client, owner)); len(kinds) != 2 || kinds[1] != models.NotificationCancelled {
		t.Errorf("vendor notifications = %v, want the request and its cancellation", kinds)
	}
	expire(client)
	if kinds := typesOf(notificationsOf(t, client, customer)); len(kinds) != 0 {
		t.Errorf("customer notifications = %v, want none", kinds)
	}
}

func TestTurningApprovalOffAcceptsWaitingRequests(t *testing.T) {
	client := tests.New(t)
	vendor := approvingVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	first, one := requested(t, client, vendor, slotA)
	second, two := requested(t, client, vendor, slotB)

	client.ActingAs(&owner).Put("/vendor/settings", url.Values{"booking_enabled": {"1"}}).AssertRedirect("/vendor/settings")

	for _, request := range []models.Appointment{one, two} {
		if got := reload(t, client, request); got.Status != models.AppointmentBooked || got.ExpiresAt != nil {
			t.Errorf("request %d = %s, expires %v, want booked with no expiry", request.ID, got.Status, got.ExpiresAt)
		}
	}
	for _, customer := range []models.User{first, second} {
		if kinds := typesOf(notificationsOf(t, client, customer)); !slices.Contains(kinds, models.NotificationAccepted) {
			t.Errorf("notifications of %s = %v, want an acceptance", customer.Email, kinds)
		}
	}
}

func TestKeepingApprovalOnLeavesRequestsWaiting(t *testing.T) {
	client := tests.New(t)
	vendor := approvingVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	_, request := requested(t, client, vendor, slotA)

	client.ActingAs(&owner).Put("/vendor/settings", url.Values{"booking_enabled": {"1"}, "requires_approval": {"1"}}).
		AssertRedirect("/vendor/settings")

	if got := reload(t, client, request); got.Status != models.AppointmentPending {
		t.Errorf("status = %s, want pending", got.Status)
	}
}
