package feature_test

import (
	"fmt"
	"net/url"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/mailtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestBulkReminderToTickedUsers(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	staff := roleAdmin(client, models.UsersView, models.UsersSendReminder)
	country := client.Create(factories.Country)
	supportAllCountries(t, client)
	first := directoryUser(t, client, country.ID, func(u *models.User) { u.EmailVerifiedAt = nil })
	second := directoryUser(t, client, country.ID, func(u *models.User) { u.EmailVerifiedAt = nil })
	active := directoryUser(t, client, country.ID)

	form := url.Values{"ids[]": {fmt.Sprint(first.ID), fmt.Sprint(second.ID), fmt.Sprint(active.ID)}, "country": {fmt.Sprint(country.ID)}}
	actingAdmin(client, &staff).Post("/admin/users/reminders", form).
		AssertRedirectContains("/admin/users?country="+fmt.Sprint(country.ID)).
		AssertSessionHas("status", "Reminders sent: 2. Not sent: 1 already activated.")

	if got := len(emails.QueuedEmails()); got != 2 {
		t.Fatalf("queued %d emails, want 2", got)
	}
	client.AssertDatabaseMissing("activation_reminders", db.Values{"subject_id": active.ID})
}

func TestAllMatchingNeedsNotActivatedAndADate(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	staff := roleAdmin(client, models.UsersView, models.UsersSendReminder)
	country := client.Create(factories.Country)
	supportAllCountries(t, client)
	directoryUser(t, client, country.ID, func(u *models.User) { u.EmailVerifiedAt = nil })
	id := fmt.Sprint(country.ID)
	tomorrow := client.Now().AddDate(0, 0, 1).Format(time.DateOnly)

	bodies := []url.Values{
		{"all_matching": {"1"}, "country": {id}, "activated": {"no"}},
		{"all_matching": {"1"}, "country": {id}, "created_before": {tomorrow}},
		{"all_matching": {"1"}, "country": {id}, "activated": {"yes"}, "created_before": {tomorrow}},
	}
	for _, body := range bodies {
		if status := actingAdmin(client, &staff).WithoutRedirects().Post("/admin/users/reminders", body).Status; status == 302 && len(emails.QueuedEmails()) > 0 {
			t.Fatalf("%v sent mail", body)
		}
	}
	if got := len(emails.QueuedEmails()); got != 0 {
		t.Fatalf("queued %d emails, want 0", got)
	}

	body := url.Values{"all_matching": {"1"}, "country": {id}, "activated": {"no"}, "created_before": {tomorrow}}
	actingAdmin(client, &staff).Post("/admin/users/reminders", body).AssertSessionHas("status", "Reminders sent: 1.")
}

func TestAllMatchingSendsOldestFirstUpToTheMaximum(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	staff := roleAdmin(client, models.UsersView, models.UsersSendReminder)
	country := client.Create(factories.Country)
	supportAllCountries(t, client)
	for range actions.MaxRemindersPerBatch + 50 {
		directoryUser(t, client, country.ID, func(u *models.User) { u.EmailVerifiedAt = nil })
	}
	newest := directoryUser(t, client, country.ID, func(u *models.User) {
		u.EmailVerifiedAt = nil
		u.CreatedAt = client.Now().Add(-time.Minute)
	})
	oldest := directoryUser(t, client, country.ID, func(u *models.User) {
		u.EmailVerifiedAt = nil
		u.CreatedAt = client.Now().Add(-48 * time.Hour)
	})

	body := url.Values{
		"all_matching": {"1"}, "country": {strconv.FormatInt(country.ID, 10)}, "activated": {"no"},
		"created_before": {client.Now().AddDate(0, 0, 1).Format(time.DateOnly)},
	}
	actingAdmin(client, &staff).Post("/admin/users/reminders", body).
		AssertSessionHas("status", "Reminders sent: 100. 52 more matched and were not included.")

	if got := len(emails.QueuedEmails()); got != actions.MaxRemindersPerBatch {
		t.Fatalf("queued %d emails, want %d", got, actions.MaxRemindersPerBatch)
	}
	client.AssertDatabaseHas("activation_reminders", db.Values{"subject_id": oldest.ID})
	_ = newest
}

func TestSingleReminderFromTheUserPage(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	staff := roleAdmin(client, models.UsersView, models.UsersSendReminder)
	country := client.Create(factories.Country)
	supportAllCountries(t, client)
	user := directoryUser(t, client, country.ID, func(u *models.User) { u.EmailVerifiedAt = nil })
	path := fmt.Sprintf("/admin/users/%d/reminders", user.ID)

	actingAdmin(client, &staff).Post(path, nil).
		AssertRedirect(fmt.Sprintf("/admin/users/%d", user.ID)).
		AssertSessionHas("status", "Reminders sent: 1.")
	actingAdmin(client, &staff).Post(path, nil).
		AssertSessionHas("status", "Reminders sent: 0. Not sent: 1 too soon since the last one.")

	if got := len(emails.QueuedEmails()); got != 1 {
		t.Fatalf("queued %d emails, want 1", got)
	}
	actingAdmin(client, &staff).Get(fmt.Sprintf("/admin/users/%d", user.ID)).AssertOK().
		AssertProp("person.reminders.count", 1)
}

func TestRemindersNeedTheirPermission(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	staff := roleAdmin(client, models.UsersView)
	country := client.Create(factories.Country)
	supportAllCountries(t, client)
	user := directoryUser(t, client, country.ID, func(u *models.User) { u.EmailVerifiedAt = nil })

	browser := actingAdmin(client, &staff)
	browser.Post("/admin/users/reminders", url.Values{"ids[]": {fmt.Sprint(user.ID)}}).AssertForbidden()
	browser.Post(fmt.Sprintf("/admin/users/%d/reminders", user.ID), nil).AssertForbidden()

	if got := len(emails.QueuedEmails()); got != 0 {
		t.Fatalf("queued %d emails, want 0", got)
	}
}

func TestTheListShowsReminderCounts(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	staff := roleAdmin(client, models.UsersView)
	boss := admin(client)
	country := client.Create(factories.Country)
	supportAllCountries(t, client)
	reminded := directoryUser(t, client, country.ID, func(u *models.User) {
		u.EmailVerifiedAt = nil
		u.CreatedAt = client.Now().Add(-time.Hour)
	})
	directoryUser(t, client, country.ID, func(u *models.User) { u.EmailVerifiedAt = nil })
	sendReminders(t, client, boss, reminded.ID)

	actingAdmin(client, &staff).Get(usersURL(country.ID, url.Values{"activated": {"no"}})).AssertOK().
		AssertPropCount("users.data", 2).
		AssertProp("users.data.0.reminders.count", 0).
		AssertProp("users.data.1.id", reminded.ID).
		AssertProp("users.data.1.reminders.count", 1)
}
