package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/sms"
	"go.laravel.com/smstest"

	"app/actions"
	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

// withSMSProvider sets the app up as if Telnyx were configured. Texts still never leave the test: smstest catches them.
var withSMSProvider = laraveltest.Env(map[string]string{
	"SMS_SENDER": "telnyx",
	"TELNYX_KEY": "test-key",
	"SMS_FROM":   "+15555550100",
})

// chooses sets how the vendor wants to be told.
func chooses(t *testing.T, client *laraveltest.Client, vendor models.Vendor, notifyBy, source string) {
	t.Helper()

	err := model.Update(client.Context(), &vendor, db.Values{"notify_by": notifyBy, "sms_phone_source": source})
	if err != nil {
		t.Fatal(err)
	}
}

// aCustomerBooks books the first slot and returns what the vendor was sent.
func aCustomerBooks(t *testing.T, client *laraveltest.Client, vendor models.Vendor) {
	t.Helper()

	customer := client.Create(factories.User)
	client.ActingAs(&customer).Post(bookURL(vendor), url.Values{"starts_at": {slotA}}).AssertRedirect("/appointments?tab=by-me")
}

func TestVendorsWhoChoseEmailGetNoText(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	emails, texts := mailtest.New(client), smstest.New(client)

	aCustomerBooks(t, client, vendor)

	emails.AssertQueuedTimes[mails.AppointmentNotice](2) // the vendor's notice and the customer's confirmation
	texts.AssertNothingSent()
	if got := notificationsOf(t, client, owner); len(got) != 1 {
		t.Errorf("website notifications = %d, want 1", len(got))
	}
}

func TestVendorsWhoChoseEmailAndSMSGetBoth(t *testing.T) {
	client := tests.New(t, withSMSProvider)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	chooses(t, client, vendor, models.NotifyByEmailSMS, models.SMSPhoneBusiness)
	emails, texts := mailtest.New(client), smstest.New(client)

	aCustomerBooks(t, client, vendor)

	emails.AssertQueuedTimes[mails.AppointmentNotice](2) // the vendor's notice and the customer's confirmation
	texts.AssertQueuedTimes(1)
	texts.AssertQueued(func(m sms.QueuedMessage) bool {
		return m.To == "+205551234567" && strings.Contains(m.Text, "booked 2027-03-08 09:00 (Europe/Athens).")
	})
	if got := notificationsOf(t, client, owner); len(got) != 1 {
		t.Errorf("website notifications = %d, want 1", len(got))
	}
}

func TestVendorsWhoChoseSMSOnlyGetNoEmail(t *testing.T) {
	client := tests.New(t, withSMSProvider)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	chooses(t, client, vendor, models.NotifyBySMS, models.SMSPhoneBusiness)
	emails, texts := mailtest.New(client), smstest.New(client)

	aCustomerBooks(t, client, vendor)

	emails.AssertQueuedTimes[mails.AppointmentNotice](1) // only the customer's confirmation
	emails.AssertQueued(func(_ mails.AppointmentNotice, email mail.QueuedEmail) bool { return !email.HasTo(vendor.Email) })
	texts.AssertQueuedTimes(1)
	if got := notificationsOf(t, client, owner); len(got) != 1 {
		t.Errorf("the website notification is always on, got %d", len(got))
	}
}

func TestSMSGoesToTheProfilePhoneWithTheOwnersCountryPrefix(t *testing.T) {
	client := tests.New(t, withSMSProvider)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	setProfile(t, client, owner, new("6912345678"))
	inCountry(t, client, owner, "+30")
	chooses(t, client, vendor, models.NotifyBySMS, models.SMSPhoneProfile)
	texts := smstest.New(client)

	aCustomerBooks(t, client, vendor)

	texts.AssertQueued(func(m sms.QueuedMessage) bool { return m.To == "+306912345678" })
}

func TestSMSOnlyFallsBackToEmailWhenTheNumberIsGone(t *testing.T) {
	client := tests.New(t, withSMSProvider)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	// The profile phone was chosen, then cleared.
	setProfile(t, client, owner, nil)
	chooses(t, client, vendor, models.NotifyBySMS, models.SMSPhoneProfile)
	emails, texts := mailtest.New(client), smstest.New(client)

	aCustomerBooks(t, client, vendor)

	emails.AssertQueuedTimes[mails.AppointmentNotice](2) // the vendor's notice and the customer's confirmation
	texts.AssertNothingSent()
	if got := notificationsOf(t, client, owner); len(got) != 1 {
		t.Errorf("website notifications = %d, want 1", len(got))
	}
}

func TestTheTextIsInTheVendorsLanguage(t *testing.T) {
	client := tests.New(t, withSMSProvider)
	vendor := availableVendor(t, client)
	greek := userSpeaking(t, client, "el")
	if err := model.Update(client.Context(), &vendor, db.Values{"user_id": greek.ID, "notify_by": models.NotifyBySMS}); err != nil {
		t.Fatal(err)
	}
	texts := smstest.New(client)

	aCustomerBooks(t, client, vendor)

	texts.AssertQueued(func(m sms.QueuedMessage) bool { return strings.Contains(m.Text, "κλείσε ραντεβού") })
}

func TestCustomersAreNeverTexted(t *testing.T) {
	client := tests.New(t, withSMSProvider)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer := client.Create(factories.User)
	appointment := bookedFor(t, client, vendor, customer, slotA)
	chooses(t, client, vendor, models.NotifyByEmailSMS, models.SMSPhoneBusiness)
	emails, texts := mailtest.New(client), smstest.New(client)

	client.ActingAs(&owner).Delete(appointmentURL(appointment)).AssertRedirect("/appointments?tab=with-me")

	emails.AssertQueuedTimes[mails.AppointmentNotice](1)
	texts.AssertNothingSent()
	if got := notificationsOf(t, client, customer); len(got) != 1 {
		t.Errorf("the customer's website notifications = %d, want 1", len(got))
	}
}

func TestWithoutAnSMSProviderVendorsAreStillToldAndNothingFails(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	chooses(t, client, vendor, models.NotifyBySMS, models.SMSPhoneBusiness)
	emails, texts := mailtest.New(client), smstest.New(client)

	// The default setup has the log sender and no Telnyx key, so no provider is ready.
	aCustomerBooks(t, client, vendor)

	texts.AssertNothingSent()
	emails.AssertQueuedTimes[mails.AppointmentNotice](2) // SMS only falls back to email; the customer is also sent a confirmation
	if got := notificationsOf(t, client, owner); len(got) != 1 {
		t.Errorf("website notifications = %d, want 1", len(got))
	}
}

func TestWithoutAnSMSProviderEmailAndSMSVendorsGetTheEmail(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	chooses(t, client, vendor, models.NotifyByEmailSMS, models.SMSPhoneBusiness)
	emails, texts := mailtest.New(client), smstest.New(client)

	aCustomerBooks(t, client, vendor)

	emails.AssertQueuedTimes[mails.AppointmentNotice](2) // the vendor's notice and the customer's confirmation
	texts.AssertNothingSent()
}

func TestSendingASMSReturnsTrueUntilAProviderIsSetUp(t *testing.T) {
	client := tests.New(t)
	texts := smstest.New(client)

	if !actions.SendSMS(client.Context(), "+306912345678", "Hello") {
		t.Error("SendSMS returned false without a provider")
	}
	texts.AssertNothingSent()
	if actions.SMSProviderReady(client.Context()) {
		t.Error("the default setup should have no provider")
	}
}

func TestSendingASMSQueuesItOnceAProviderIsSetUp(t *testing.T) {
	client := tests.New(t, withSMSProvider)
	texts := smstest.New(client)

	if !actions.SMSProviderReady(client.Context()) {
		t.Fatal("the provider should be ready")
	}
	if !actions.SendSMS(client.Context(), "+306912345678", "Hello") {
		t.Error("SendSMS returned false")
	}
	texts.AssertQueued(func(m sms.QueuedMessage) bool { return m.To == "+306912345678" && m.Text == "Hello" })

	// A bad number is refused by the queue and reported as false, never as a panic or an error.
	if actions.SendSMS(client.Context(), "not a number", "Hello") {
		t.Error("SendSMS returned true for an invalid number")
	}
}

func TestAProviderWithoutAKeyIsNotReady(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"SMS_SENDER": "telnyx", "SMS_FROM": "+15555550100"}))

	if actions.SMSProviderReady(client.Context()) {
		t.Error("Telnyx without a key should not be ready")
	}
}
