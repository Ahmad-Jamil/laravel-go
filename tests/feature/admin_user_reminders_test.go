package feature_test

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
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

	form := url.Values{"ids[]": {fmt.Sprint(first.ID), fmt.Sprint(second.ID), fmt.Sprint(active.ID)}, "country": {fmt.Sprint(country.ID)}, "reason": {fraudReason}}
	actingAdmin(client, &staff).Post("/admin/users/reminders", form).
		AssertRedirectContains("/admin/users?country="+fmt.Sprint(country.ID)).
		AssertSessionHas("status", "Reminders sent: 2. Not sent: 1 already activated.")

	if got := len(emails.QueuedEmails()); got != 2 {
		t.Fatalf("queued %d emails, want 2", got)
	}
	client.AssertDatabaseMissing("activation_reminders", db.Values{"subject_id": active.ID})
}

func TestAllMatchingNeedsTheNotActivatedStatusAndAReason(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	staff := roleAdmin(client, models.UsersView, models.UsersSendReminder)
	country := client.Create(factories.Country)
	supportAllCountries(t, client)
	directoryUser(t, client, country.ID, func(u *models.User) { u.EmailVerifiedAt = nil })
	id := fmt.Sprint(country.ID)

	bodies := []url.Values{
		{"all_matching": {"1"}, "country": {id}, "reason": {fraudReason}},
		{"all_matching": {"1"}, "country": {id}, "status": {"activated"}, "reason": {fraudReason}},
		{"all_matching": {"1"}, "country": {id}, "status": {"blocked"}, "reason": {fraudReason}},
		{"all_matching": {"1"}, "country": {id}, "status": {"maybe"}, "reason": {fraudReason}},
		{"all_matching": {"1"}, "country": {id}, "status": {"not_activated"}, "created_before": {"yesterday"}, "reason": {fraudReason}},
	}
	for _, body := range bodies {
		actingAdmin(client, &staff).Post("/admin/users/reminders", body).AssertInvalid()
	}
	for _, reason := range []string{"", "short", strings.Repeat("x", 1001)} {
		body := url.Values{"all_matching": {"1"}, "country": {id}, "status": {"not_activated"}, "reason": {reason}}
		actingAdmin(client, &staff).Post("/admin/users/reminders", body).AssertInvalid("reason")
	}
	if got := len(emails.QueuedEmails()); got != 0 {
		t.Fatalf("queued %d emails, want 0", got)
	}

	body := url.Values{"all_matching": {"1"}, "country": {id}, "status": {"not_activated"}, "reason": {fraudReason}}
	actingAdmin(client, &staff).Post("/admin/users/reminders", body).AssertSessionHas("status", "Reminders sent: 1.")
}

func TestBulkReminderTargetsExactlyTheListedUsers(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	staff := roleAdmin(client, models.UsersView, models.UsersSendReminder)
	country, other := client.Create(factories.Country), client.Create(factories.Country)
	supportAllCountries(t, client)
	setZone(t, client, country.ID, "Asia/Nicosia")
	listed := map[int64]bool{}
	for range 7 {
		listed[directoryUser(t, client, country.ID, func(u *models.User) { u.EmailVerifiedAt = nil }).ID] = true
	}
	verified := directoryUser(t, client, country.ID)
	blocked := directoryUser(t, client, country.ID, func(u *models.User) {
		u.EmailVerifiedAt = nil
		u.BlockedAt = new(client.Now())
	})
	gone := directoryUser(t, client, country.ID, func(u *models.User) { u.EmailVerifiedAt = nil })
	if _, err := db.Table("users").WhereEq("id", gone.ID).Update(client.Context(), db.Values{"deleted_at": client.Now()}); err != nil {
		t.Fatal(err)
	}
	abroad := directoryUser(t, client, other.ID, func(u *models.User) { u.EmailVerifiedAt = nil })
	future := directoryUser(t, client, country.ID, func(u *models.User) { u.EmailVerifiedAt = nil })
	if _, err := db.Table("users").WhereEq("id", future.ID).Update(client.Context(), db.Values{"created_at": client.Now().AddDate(0, 0, 3)}); err != nil {
		t.Fatal(err)
	}

	browser := actingAdmin(client, &staff)
	list := browser.Get(usersURL(country.ID, url.Values{"status": {"not_activated"}})).AssertOK().AssertPropCount("users.data", 7).AssertProp("users.total", 7)
	list.AssertProp("filters.created_before", client.Now().In(mustZone(t, "Asia/Nicosia")).Format(time.DateOnly))

	// The list's filters, with the default date left out as the page does, are what the bulk send gets.
	body := url.Values{"all_matching": {"1"}, "country": {fmt.Sprint(country.ID)}, "status": {"not_activated"}, "reason": {fraudReason}}
	browser.Post("/admin/users/reminders", body).AssertSessionHas("status", "Reminders sent: 7.")

	if got := len(emails.QueuedEmails()); got != len(listed) {
		t.Fatalf("queued %d emails, the list shows %d users", got, len(listed))
	}
	for id := range listed {
		client.AssertDatabaseHas("activation_reminders", db.Values{"subject_type": "user", "subject_id": id})
		client.AssertDatabaseHas("audit_logs", db.Values{"action": "user.activation_reminder_sent", "subject_id": id, "reason": fraudReason})
	}
	for _, skipped := range []int64{verified.ID, blocked.ID, gone.ID, abroad.ID, future.ID} {
		client.AssertDatabaseMissing("activation_reminders", db.Values{"subject_id": skipped})
	}
}

func TestSuspendedUsersAreNeverReminded(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	staff := roleAdmin(client, models.UsersView, models.UsersSendReminder)
	country := client.Create(factories.Country)
	supportAllCountries(t, client)
	waiting := directoryUser(t, client, country.ID, func(u *models.User) { u.EmailVerifiedAt = nil })
	suspended := directoryUser(t, client, country.ID, func(u *models.User) {
		u.EmailVerifiedAt = nil
		u.SuspendedAt = new(client.Now())
	})
	browser := actingAdmin(client, &staff)

	browser.Get(usersURL(country.ID, url.Values{"status": {"not_activated"}})).AssertOK().
		AssertPropCount("users.data", 1).AssertProp("users.total", 1)

	body := url.Values{"all_matching": {"1"}, "country": {fmt.Sprint(country.ID)}, "status": {"not_activated"}, "reason": {fraudReason}}
	browser.Post("/admin/users/reminders", body).AssertSessionHas("status", "Reminders sent: 1.")
	client.AssertDatabaseHas("activation_reminders", db.Values{"subject_type": "user", "subject_id": waiting.ID})
	client.AssertDatabaseMissing("activation_reminders", db.Values{"subject_id": suspended.ID})

	// Ticking a suspended user, or using the single button, is refused the same way as a blocked one.
	path := fmt.Sprintf("/admin/users/%d/reminders", suspended.ID)
	browser.Post(path, url.Values{"reason": {fraudReason}}).
		AssertSessionHas("status", "Reminders sent: 0. Not sent: 1 deleted or blocked.")
	browser.Post("/admin/users/reminders", url.Values{"ids[]": {fmt.Sprint(suspended.ID)}, "country": {fmt.Sprint(country.ID)}, "reason": {fraudReason}}).
		AssertSessionHas("status", "Reminders sent: 0. Not sent: 1 deleted or blocked.")

	if got := len(emails.QueuedEmails()); got != 1 {
		t.Fatalf("queued %d emails, want 1", got)
	}
	client.AssertDatabaseMissing("activation_reminders", db.Values{"subject_id": suspended.ID})
}

func mustZone(t *testing.T, name string) *time.Location {
	t.Helper()

	zone, err := time.LoadLocation(name)
	if err != nil {
		t.Fatal(err)
	}

	return zone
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
		"all_matching": {"1"}, "country": {strconv.FormatInt(country.ID, 10)}, "status": {"not_activated"}, "reason": {fraudReason},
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

	actingAdmin(client, &staff).Post(path, nil).AssertInvalid("reason")
	actingAdmin(client, &staff).Post(path, url.Values{"reason": {"short"}}).AssertInvalid("reason")
	if got := len(emails.QueuedEmails()); got != 0 {
		t.Fatalf("queued %d emails without a reason", got)
	}

	withReason := url.Values{"reason": {fraudReason}}
	actingAdmin(client, &staff).Post(path, withReason).
		AssertRedirect(fmt.Sprintf("/admin/users/%d", user.ID)).
		AssertSessionHas("status", "Reminders sent: 1.")
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "user.activation_reminder_sent", "subject_id": user.ID, "reason": fraudReason})
	actingAdmin(client, &staff).Post(path, withReason).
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

	actingAdmin(client, &staff).Get(usersURL(country.ID, url.Values{"status": {"not_activated"}})).AssertOK().
		AssertPropCount("users.data", 2).
		AssertProp("users.data.0.reminders.count", 0).
		AssertProp("users.data.1.id", reminded.ID).
		AssertProp("users.data.1.reminders.count", 1)
}
