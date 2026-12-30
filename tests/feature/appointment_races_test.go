package feature_test

import (
	"errors"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

func historyRows(t *testing.T, client *laraveltest.Client, appointment models.Appointment, action string) int {
	t.Helper()

	count, err := db.Table("appointment_events").
		WhereEq("appointment_id", appointment.ID).
		WhereEq("action", action).
		Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return count
}

func TestMovingAnAppointmentCancelledMeanwhileFailsAndFreesTheSlot(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	stale := bookedFor(t, client, vendor, customer, slotA)
	fresh := reload(t, client, stale)

	if err := actions.CancelAppointment(client.Context(), &fresh, models.CancelledByVendor); err != nil {
		t.Fatal(err)
	}

	slot, _ := time.Parse(time.RFC3339, slotB)
	err := actions.RescheduleAppointment(client.Context(), &stale, vendor, slot, models.ByUser)
	if !errors.Is(err, actions.ErrNotBooked) {
		t.Fatalf("err = %v, want ErrNotBooked", err)
	}

	got := reload(t, client, stale)
	if got.Status != models.AppointmentCancelled || got.BookedStartsAt != nil || got.Revision != 0 {
		t.Errorf("appointment = %+v, want cancelled, unbooked and revision 0", got)
	}

	other := client.Create(factories.User)
	client.ActingAs(&other).Post(bookURL(vendor), url.Values{"starts_at": {slotB}}).
		AssertRedirect("/appointments?tab=by-me")
}

func TestCancellingTwiceTellsTheOtherPartyOnce(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer := client.Create(factories.User)
	stale := bookedFor(t, client, vendor, customer, slotA)
	fresh := reload(t, client, stale)
	emails := mailtest.New(client)

	if err := actions.CancelAppointment(client.Context(), &fresh, models.CancelledByUser); err != nil {
		t.Fatal(err)
	}

	err := actions.CancelAppointment(client.Context(), &stale, models.CancelledByUser)
	if !errors.Is(err, actions.ErrNotBooked) {
		t.Fatalf("err = %v, want ErrNotBooked", err)
	}

	found := notificationsOf(t, client, owner)
	if len(found) != 1 || found[0].Type != models.NotificationCancelled {
		t.Fatalf("notifications = %+v, want one cancellation", found)
	}
	emails.AssertQueuedTimes[mails.AppointmentNotice](1)
}

func TestClosingTwiceKeepsTheFirstOutcomeAndTellsOnce(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	stale := startedAppointment(t, client, vendor, customer, slotA)
	fresh := reload(t, client, stale)

	if err := actions.CloseAppointment(client.Context(), &fresh, models.AppointmentCompleted); err != nil {
		t.Fatal(err)
	}

	err := actions.CloseAppointment(client.Context(), &stale, models.AppointmentNoShow)
	if !errors.Is(err, actions.ErrNotClosable) {
		t.Fatalf("err = %v, want ErrNotClosable", err)
	}

	if got := reload(t, client, stale); got.Status != models.AppointmentCompleted {
		t.Errorf("status = %s, want completed", got.Status)
	}
	if found := notificationsOf(t, client, customer); len(found) != 1 {
		t.Errorf("notifications = %+v, want one", found)
	}
	if n := historyRows(t, client, stale, models.AppointmentCompleted) + historyRows(t, client, stale, models.AppointmentNoShow); n != 1 {
		t.Errorf("close rows = %d, want 1", n)
	}
}

func TestHistoryRecordsOneCancellation(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	stale := bookedFor(t, client, vendor, customer, slotA)
	fresh := reload(t, client, stale)

	if err := actions.CancelAppointment(client.Context(), &fresh, models.CancelledByUser); err != nil {
		t.Fatal(err)
	}
	_ = actions.CancelAppointment(client.Context(), &stale, models.CancelledByUser)

	if n := historyRows(t, client, stale, "cancelled"); n != 1 {
		t.Errorf("cancel rows = %d, want 1", n)
	}
}

func TestConfirmingACancelledAppointmentChangesNothing(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	stale := bookedFor(t, client, vendor, client.Create(factories.User), slotA)
	if err := model.Update(client.Context(), &stale, db.Values{"confirmed_at": nil}); err != nil {
		t.Fatal(err)
	}
	fresh := reload(t, client, stale)
	if err := actions.CancelAppointment(client.Context(), &fresh, models.CancelledByVendor); err != nil {
		t.Fatal(err)
	}

	err := actions.ConfirmAppointment(client.Context(), &stale)
	if !errors.Is(err, actions.ErrNotBooked) {
		t.Fatalf("err = %v, want ErrNotBooked", err)
	}
	if got := reload(t, client, stale); got.ConfirmedAt != nil {
		t.Errorf("confirmed_at = %v, want nil on a cancelled appointment", got.ConfirmedAt)
	}
}
