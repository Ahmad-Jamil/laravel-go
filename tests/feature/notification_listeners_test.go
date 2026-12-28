package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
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

func notificationsOf(t *testing.T, client *laraveltest.Client, user models.User) []models.Notification {
	t.Helper()

	found, err := model.Query[models.Notification]().WhereEq("user_id", user.ID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return found
}

// wantNotice checks that exactly one notification and one email reached the recipient.
func wantNotice(t *testing.T, client *laraveltest.Client, emails *mailtest.Fake, recipient models.User, address, kind, audience, subject string) models.Notification {
	t.Helper()

	return wantNoticeAmong(t, 1, client, emails, recipient, address, kind, audience, subject)
}

// wantNoticeAmong is wantNotice when total emails were queued, because someone else was told too.
func wantNoticeAmong(t *testing.T, total int, client *laraveltest.Client, emails *mailtest.Fake, recipient models.User, address, kind, audience, subject string) models.Notification {
	t.Helper()

	found := notificationsOf(t, client, recipient)
	if len(found) != 1 || found[0].Type != kind || found[0].Audience != audience {
		t.Fatalf("notifications = %+v, want one %s for the %s", found, kind, audience)
	}

	emails.AssertQueuedTimes[mails.AppointmentNotice](total)
	emails.AssertQueued(func(m mails.AppointmentNotice, email mail.QueuedEmail) bool {
		return email.HasTo(address) && m.Subject == subject
	})

	return found[0]
}

func TestBookingNotifiesTheVendor(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer := client.Create(factories.User)
	emails := mailtest.New(client)

	client.ActingAs(&customer).
		Post(bookURL(vendor), url.Values{"starts_at": {slotA}, "note": {"Leaking tap"}}).
		AssertRedirect("/appointments?tab=by-me")

	subject := "New appointment: " + customer.Name + ", 2027-03-08 09:00 (Europe/Athens)"
	notice := wantNoticeAmong(t, 2, client, emails, owner, vendor.Email, models.NotificationBooked, models.AudienceVendor, subject)

	data := notice.Data.V
	if data.CustomerName != customer.Name || data.VendorName != vendor.Name || data.Timezone != "Europe/Athens" {
		t.Errorf("data = %+v", data)
	}
	if data.StartsAt.Format("2006-01-02T15:04:05Z") != slotA || data.Note == nil || *data.Note != "Leaking tap" {
		t.Errorf("data = %+v", data)
	}
	if got := notificationsOf(t, client, customer); len(got) != 0 {
		t.Errorf("the customer who booked was notified: %+v", got)
	}

	emails.AssertQueued(func(m mails.AppointmentNotice, _ mail.QueuedEmail) bool { return m.Note == "Leaking tap" })

	email, err := mail.Render(client.Context(), mails.AppointmentNotice{
		Subject: "s", Heading: "New appointment", Line: "Sara booked 2027-03-08 09:00.", Note: "Leaking tap", Button: "View my appointments",
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"New appointment", "Sara booked 2027-03-08 09:00.", "Leaking tap", "View my appointments", "/appointments"} {
		if !strings.Contains(email.HTML, want) || !strings.Contains(email.Text, strings.Split(want, "/")[0]) {
			t.Errorf("email lacks %q:\nHTML: %s\nText: %s", want, email.HTML, email.Text)
		}
	}
}

func TestUsersReschedulingNotifyTheVendor(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer := client.Create(factories.User)
	appointment := bookedFor(t, client, vendor, customer, slotA)
	emails := mailtest.New(client)

	client.ActingAs(&customer).Put(appointmentURL(appointment), url.Values{"starts_at": {slotB}}).AssertRedirect("/appointments?tab=by-me")

	subject := "Appointment moved: " + customer.Name + ", 2027-03-08 09:30 (Europe/Athens)"
	notice := wantNotice(t, client, emails, owner, vendor.Email, models.NotificationRescheduled, models.AudienceVendor, subject)

	if old := notice.Data.V.OldStartsAt; old == nil || old.Format("2006-01-02T15:04:05Z") != slotA {
		t.Errorf("old_starts_at = %v, want %s", old, slotA)
	}
	if got := notificationsOf(t, client, customer); len(got) != 0 {
		t.Errorf("the customer who moved it was notified: %+v", got)
	}
}

func TestUsersCancellingNotifyTheVendor(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer := client.Create(factories.User)
	appointment := bookedFor(t, client, vendor, customer, slotA)
	emails := mailtest.New(client)

	client.ActingAs(&customer).Delete(appointmentURL(appointment)).AssertRedirect("/appointments?tab=by-me")

	subject := "Appointment cancelled: " + customer.Name + ", 2027-03-08 09:00 (Europe/Athens)"
	wantNotice(t, client, emails, owner, vendor.Email, models.NotificationCancelled, models.AudienceVendor, subject)

	if got := notificationsOf(t, client, customer); len(got) != 0 {
		t.Errorf("the customer who cancelled was notified: %+v", got)
	}
}

func TestVendorsCancellingNotifyTheUser(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer := client.Create(factories.User)
	appointment := bookedFor(t, client, vendor, customer, slotA)
	emails := mailtest.New(client)

	client.ActingAs(&owner).Delete(appointmentURL(appointment)).AssertRedirect("/appointments?tab=with-me")

	subject := "Your appointment with " + vendor.Name + " was cancelled"
	wantNotice(t, client, emails, customer, customer.Email, models.NotificationCancelled, models.AudienceCustomer, subject)

	if got := notificationsOf(t, client, owner); len(got) != 0 {
		t.Errorf("the vendor who cancelled was notified: %+v", got)
	}
}

func TestVendorsReschedulingNotifyTheUser(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer := client.Create(factories.User)
	appointment := bookedFor(t, client, vendor, customer, slotA)
	emails := mailtest.New(client)

	client.ActingAs(&owner).Put(appointmentURL(appointment), url.Values{"starts_at": {slotB}}).AssertRedirect("/appointments?tab=with-me")

	subject := "Your appointment with " + vendor.Name + " was moved to 2027-03-08 09:30 (Europe/Athens)"
	wantNotice(t, client, emails, customer, customer.Email, models.NotificationRescheduled, models.AudienceCustomer, subject)

	if got := notificationsOf(t, client, owner); len(got) != 0 {
		t.Errorf("the vendor who moved it was notified: %+v", got)
	}
}

func TestEmailsAreWrittenInTheRecipientsLanguage(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := userSpeaking(t, client, "el")
	appointment := bookedFor(t, client, vendor, customer, slotA)
	owner := vendorOwner(t, client, vendor) // English, and the one acting
	emails := mailtest.New(client)

	client.ActingAs(&owner).Delete(appointmentURL(appointment)).AssertRedirect("/appointments?tab=with-me")

	emails.AssertQueued(func(m mails.AppointmentNotice, email mail.QueuedEmail) bool {
		return email.HasTo(customer.Email) &&
			strings.Contains(m.Subject, "ακυρώθηκε") &&
			strings.Contains(m.Line, "ακύρωσε") &&
			m.Button == "Δείτε τα ραντεβού μου"
	})
}

func TestAFailingNotificationNeverFailsTheListener(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	err := listeners.NotifyBooked(client.Context(), events.AppointmentBooked{AppointmentID: 999999})
	if err != nil {
		t.Fatalf("listener returned %v, want nil", err)
	}

	emails.AssertNothingSent()
}
