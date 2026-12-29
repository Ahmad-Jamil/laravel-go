package feature_test

import (
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/events"
	"app/listeners"
	"app/mails"
	"app/models"
	"app/tests"
)

func noticeTo(t *testing.T, emails *mailtest.Fake, address string) mailtest.QueuedEmail[mails.AppointmentNotice] {
	t.Helper()

	for _, queued := range emails.Queued[mails.AppointmentNotice]() {
		if queued.Email.HasTo(address) {
			return queued
		}
	}

	t.Fatalf("no notice was queued for %s", address)

	return mailtest.QueuedEmail[mails.AppointmentNotice]{}
}

func TestCustomerGetsConfirmationEmailWithCalendarLinks(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	emails := mailtest.New(client)

	client.ActingAs(&customer).
		Post(bookURL(vendor), url.Values{"starts_at": {slotA}, "note": {"Leaking tap"}}).
		AssertRedirect("/appointments?tab=by-me")

	emails.AssertQueuedTimes[mails.AppointmentNotice](2)

	confirmation := noticeTo(t, emails, customer.Email)
	wantSubject := "Appointment confirmed: " + vendor.Name + ", 2027-03-08 09:00 (Europe/Athens)"
	if confirmation.Mailable.Subject != wantSubject {
		t.Errorf("subject = %q, want %q", confirmation.Mailable.Subject, wantSubject)
	}

	event := confirmation.Mailable.Calendar
	if event == nil || event.StartsAt.UTC().Format(time.RFC3339) != slotA || !strings.Contains(event.Title, vendor.Name) {
		t.Fatalf("calendar event = %+v", event)
	}

	for _, want := range []string{"https://calendar.google.com/calendar/render", "https://outlook.live.com/calendar/0/deeplink/compose"} {
		if !strings.Contains(confirmation.Email.HTML, want) {
			t.Errorf("email lacks %q", want)
		}
	}

	if len(confirmation.Email.Attachments) != 1 || confirmation.Email.Attachments[0].Name() != "appointment.ics" {
		t.Fatalf("attachments = %+v", confirmation.Email.Attachments)
	}
	body, err := confirmation.Email.Attachments[0].Read(client.Context())
	if err != nil || !strings.Contains(string(body), "BEGIN:VEVENT") || !strings.Contains(string(body), "DTSTART:20270308T070000Z") {
		t.Errorf("ics = %q, err %v", body, err)
	}

	if got := notificationsOf(t, client, customer); len(got) != 0 {
		t.Errorf("the confirmation is an email only, got website notifications %+v", got)
	}
}

func TestVendorStillGetsTheirOwnBookingNoticeWithoutACalendarEntry(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	emails := mailtest.New(client)

	client.ActingAs(&customer).Post(bookURL(vendor), url.Values{"starts_at": {slotA}}).AssertRedirect("/appointments?tab=by-me")

	notice := noticeTo(t, emails, vendor.Email)
	if notice.Mailable.Calendar != nil || len(notice.Email.Attachments) != 0 {
		t.Errorf("the vendor's notice carries a calendar entry: %+v", notice.Mailable.Calendar)
	}
}

func TestVendorMovingAnAppointmentSendsTheSameCalendarEntryUpdated(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer := client.Create(factories.User)
	appointment := bookedFor(t, client, vendor, customer, slotA)
	emails := mailtest.New(client)

	client.ActingAs(&owner).Put(appointmentURL(appointment), url.Values{"starts_at": {slotB}}).AssertRedirect("/appointments?tab=with-me")

	event := noticeTo(t, emails, customer.Email).Mailable.Calendar
	if event == nil {
		t.Fatal("the moved appointment has no calendar entry")
	}
	if !strings.HasPrefix(event.UID, "appointment-"+strconv.FormatInt(appointment.ID, 10)+"@") {
		t.Errorf("uid = %q, want one stable per appointment", event.UID)
	}
	if event.StartsAt.UTC().Format(time.RFC3339) != slotB {
		t.Errorf("starts_at = %v, want %s", event.StartsAt, slotB)
	}
}

func TestACancellationCarriesNoCalendarEntry(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer := client.Create(factories.User)
	appointment := bookedFor(t, client, vendor, customer, slotA)
	emails := mailtest.New(client)

	client.ActingAs(&owner).Delete(appointmentURL(appointment)).AssertRedirect("/appointments?tab=with-me")

	notice := noticeTo(t, emails, customer.Email)
	if notice.Mailable.Calendar != nil || len(notice.Email.Attachments) != 0 {
		t.Error("a cancellation must not add an event to the calendar")
	}
}

func TestAnAppointmentWithoutAnAccountSendsNoConfirmation(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	start := time.Date(2027, 3, 8, 7, 0, 0, 0, time.UTC)
	appointment := models.Appointment{
		VendorID: vendor.ID, BookedBy: models.BookedByVendor, StartsAt: start, EndsAt: start.Add(30 * time.Minute),
		Status: models.AppointmentBooked, BookedStartsAt: &start,
	}
	if err := model.Create(client.Context(), &appointment); err != nil {
		t.Fatal(err)
	}
	emails := mailtest.New(client)

	if err := listeners.NotifyBooked(client.Context(), events.AppointmentBooked{AppointmentID: appointment.ID}); err != nil {
		t.Fatal(err)
	}

	emails.AssertQueuedTimes[mails.AppointmentNotice](1)
	emails.AssertQueued(func(_ mails.AppointmentNotice, email mail.QueuedEmail) bool { return email.HasTo(vendor.Email) })
}

func TestEveryMoveRaisesTheCalendarSequenceEvenWithinOneSecond(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer := client.Create(factories.User)
	appointment := bookedFor(t, client, vendor, customer, slotA)
	emails := mailtest.New(client)

	client.ActingAs(&owner).Put(appointmentURL(appointment), url.Values{"starts_at": {slotB}}).AssertRedirect("/appointments?tab=with-me")
	client.ActingAs(&owner).Put(appointmentURL(appointment), url.Values{"starts_at": {"2027-03-08T08:00:00Z"}}).AssertRedirect("/appointments?tab=with-me")

	var sequences []int
	for _, queued := range emails.Queued[mails.AppointmentNotice]() {
		if queued.Mailable.Calendar != nil {
			sequences = append(sequences, queued.Mailable.Calendar.Sequence)
		}
	}
	if len(sequences) != 2 || sequences[0] != 1 || sequences[1] != 2 {
		t.Fatalf("sequences = %v, want [1 2]", sequences)
	}
	if got := reload(t, client, appointment); got.Revision != 2 {
		t.Errorf("revision = %d, want 2", got.Revision)
	}
}

func TestTheConfirmationEmailNamesTheTimezone(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	emails := mailtest.New(client)

	client.ActingAs(&customer).Post(bookURL(vendor), url.Values{"starts_at": {slotA}}).AssertRedirect("/appointments?tab=by-me")

	confirmation := noticeTo(t, emails, customer.Email)
	for name, body := range map[string]string{"html": confirmation.Email.HTML, "text": confirmation.Email.Text} {
		if !strings.Contains(body, "2027-03-08 09:00 (Europe/Athens)") {
			t.Errorf("the %s body does not name the vendor's timezone:\n%s", name, body)
		}
	}
}
