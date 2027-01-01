package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"

	"app/actions"
	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

func sendVendorReminders(t *testing.T, client *laraveltest.Client, by models.Admin, ids ...int64) actions.ReminderResult {
	t.Helper()

	result, err := actions.SendActivationReminders(client.Context(), models.ReminderVendor, ids, actorFor(by))
	if err != nil {
		t.Fatal(err)
	}

	return result
}

func TestReminderToAPendingVendor(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	staff := roleAdmin(client, models.VendorsView, models.VendorsSendReminder)
	country := client.Create(factories.Country)
	supportAllCountries(t, client)
	vendor := directoryVendor(t, client, country.ID, models.VendorStatusPending, nil)

	actingAdmin(client, &staff).Post(adminVendorPage(vendor.ID)+"/reminders", nil).
		AssertRedirect(adminVendorPage(vendor.ID)).
		AssertSessionHas("status", "Reminders sent: 1.")

	if got := len(emails.Queued[mails.VendorVerification]()); got != 1 {
		t.Fatalf("queued %d vendor verification emails, want 1", got)
	}
	client.AssertDatabaseHas("activation_reminders", db.Values{"subject_type": "vendor", "subject_id": vendor.ID, "admin_id": staff.ID})
	client.AssertDatabaseHas("audit_logs", db.Values{
		"action": "vendor.activation_reminder_sent", "actor_id": staff.ID, "subject_type": "vendor", "subject_id": vendor.ID,
	})
	actingAdmin(client, &staff).Get(adminVendorPage(vendor.ID)).AssertProp("vendor.reminders.count", 1)
	actingAdmin(client, &staff).Get(vendorsURL(country.ID, nil)).AssertProp("vendors.data.0.reminders.count", 1)
}

func TestReminderSecondWithinADayIsRefused(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	boss := admin(client)
	vendor := directoryVendor(t, client, client.Create(factories.Country).ID, models.VendorStatusPending, nil)

	if result := sendVendorReminders(t, client, boss, vendor.ID); result.Sent != 1 {
		t.Fatalf("first = %+v", result)
	}
	if result := sendVendorReminders(t, client, boss, vendor.ID); result.Sent != 0 || result.Refused["too_soon"] != 1 {
		t.Fatalf("second = %+v, want too_soon", result)
	}
	client.TravelTo(client.Now().Add(actions.ActivationReminderGap + time.Minute))
	if result := sendVendorReminders(t, client, boss, vendor.ID); result.Sent != 1 {
		t.Fatalf("third = %+v", result)
	}
	for range 2 {
		client.TravelTo(client.Now().Add(actions.ActivationReminderGap + time.Minute))
		sendVendorReminders(t, client, boss, vendor.ID)
	}
	if got := len(emails.Queued[mails.VendorVerification]()); got != actions.MaxActivationReminders {
		t.Fatalf("queued %d emails, want %d", got, actions.MaxActivationReminders)
	}
	if result := sendVendorReminders(t, client, boss, vendor.ID); result.Refused["limit_reached"] != 1 {
		t.Fatalf("after the limit = %+v", result)
	}
}

func TestActivatedVendorIsRefused(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	boss := admin(client)
	country := client.Create(factories.Country)
	active := directoryVendor(t, client, country.ID, models.VendorStatusActive, nil)
	disabled := directoryVendor(t, client, country.ID, models.VendorStatusDisabled, nil)
	closed := directoryVendor(t, client, country.ID, models.VendorStatusPending, db.Values{"deleted_at": client.Now()})

	result := sendVendorReminders(t, client, boss, active.ID, disabled.ID, closed.ID)

	if result.Sent != 0 || result.Refused["already_activated"] != 2 || result.Refused["deleted"] != 1 {
		t.Fatalf("result = %+v", result)
	}
	if got := len(emails.QueuedEmails()); got != 0 {
		t.Fatalf("queued %d emails, want 0", got)
	}
	client.AssertDatabaseMissing("activation_reminders", db.Values{"subject_type": "vendor"})
}

func TestAVendorThatVerifiesAfterAReminderIsNoLongerReminded(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	boss := admin(client)
	vendor := directoryVendor(t, client, client.Create(factories.Country).ID, models.VendorStatusPending, nil)
	owner := vendorOwner(t, client, vendor)

	actingAdmin(client, &boss).Post(adminVendorPage(vendor.ID)+"/reminders", nil).AssertSessionHas("status", "Reminders sent: 1.")
	link := vendorLink(t, emails)
	client.ActingAs(&owner).Get(link.RequestURI()).AssertRedirect("/vendor")
	client.AssertDatabaseHas("vendors", db.Values{"id": vendor.ID, "status": models.VendorStatusActive})

	client.TravelTo(client.Now().Add(actions.ActivationReminderGap + time.Minute))
	if result := sendVendorReminders(t, client, boss, vendor.ID); result.Sent != 0 || result.Refused["already_activated"] != 1 {
		t.Fatalf("result = %+v, want already_activated", result)
	}
}

func TestVendorBulkReminderNeedsNotActivatedAndADate(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	staff := roleAdmin(client, models.VendorsView, models.VendorsSendReminder)
	country := client.Create(factories.Country)
	supportAllCountries(t, client)
	waiting := directoryVendor(t, client, country.ID, models.VendorStatusPending, nil)
	directoryVendor(t, client, country.ID, models.VendorStatusActive, nil)
	id := fmt.Sprint(country.ID)
	tomorrow := client.Now().AddDate(0, 0, 1).Format(time.DateOnly)

	bodies := []url.Values{
		{"all_matching": {"1"}, "country": {id}, "activated": {"no"}},
		{"all_matching": {"1"}, "country": {id}, "created_before": {tomorrow}},
		{"all_matching": {"1"}, "country": {id}, "activated": {"yes"}, "created_before": {tomorrow}},
		{"all_matching": {"1"}, "country": {id}, "activated": {"no"}, "created_before": {tomorrow}, "status": {"frozen"}},
	}
	for _, body := range bodies {
		actingAdmin(client, &staff).Post("/admin/vendors/reminders", body).AssertInvalid()
	}
	actingAdmin(client, &staff).Post("/admin/vendors/reminders", url.Values{}).AssertInvalid("ids")
	if got := len(emails.QueuedEmails()); got != 0 {
		t.Fatalf("queued %d emails, want 0", got)
	}

	body := url.Values{"all_matching": {"1"}, "country": {id}, "activated": {"no"}, "created_before": {tomorrow}}
	actingAdmin(client, &staff).Post("/admin/vendors/reminders", body).
		AssertRedirectContains("/admin/vendors?").
		AssertSessionHas("status", "Reminders sent: 1.")
	client.AssertDatabaseHas("activation_reminders", db.Values{"subject_type": "vendor", "subject_id": waiting.ID})

	ticked := url.Values{"ids[]": {fmt.Sprint(waiting.ID)}, "country": {id}}
	client.TravelTo(client.Now().Add(actions.ActivationReminderGap + time.Minute))
	actingAdmin(client, &staff).Post("/admin/vendors/reminders", ticked).AssertSessionHas("status", "Reminders sent: 1.")
}

func TestVendorRemindersNeedTheirPermission(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	staff := roleAdmin(client, models.VendorsView, models.UsersSendReminder)
	vendor := directoryVendor(t, client, client.Create(factories.Country).ID, models.VendorStatusPending, nil)

	browser := actingAdmin(client, &staff)
	browser.Post("/admin/vendors/reminders", url.Values{"ids[]": {fmt.Sprint(vendor.ID)}}).AssertForbidden()
	browser.Post(adminVendorPage(vendor.ID)+"/reminders", nil).AssertForbidden()

	if got := len(emails.QueuedEmails()); got != 0 {
		t.Fatalf("queued %d emails, want 0", got)
	}
}
