package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func unactivatedUser(client *laraveltest.Client, edit ...func(*models.User)) models.User {
	return client.Create(factories.User.State(factories.Unverified), edit...)
}

func sendReminders(t *testing.T, client *laraveltest.Client, by models.Admin, ids ...int64) actions.ReminderResult {
	t.Helper()

	result, err := actions.SendActivationReminders(client.Context(), models.ReminderUser, ids, "Activation reminder for the test.", actorFor(by))
	if err != nil {
		t.Fatal(err)
	}

	return result
}

func TestAReminderIsSentAndCounted(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	boss := admin(client)
	user := unactivatedUser(client)

	result := sendReminders(t, client, boss, user.ID)

	if result.Sent != 1 || len(result.Refused) != 0 {
		t.Fatalf("result = %+v, want one sent", result)
	}
	if got := len(emails.Queued[auth.VerificationEmail]()); got != 1 {
		t.Fatalf("queued %d verification emails, want 1", got)
	}
	client.AssertDatabaseHas("activation_reminders", db.Values{"subject_type": "user", "subject_id": user.ID, "admin_id": boss.ID})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "user.activation_reminder_sent", "subject_type": "user", "subject_id": user.ID})

	summaries, err := models.ReminderSummaries(client.Context(), models.ReminderUser, []int64{user.ID})
	if err != nil {
		t.Fatal(err)
	}
	if summaries[user.ID].Count != 1 || summaries[user.ID].LastAt == nil {
		t.Fatalf("summary = %+v, want count 1", summaries[user.ID])
	}
}

func TestASecondReminderWithinADayIsRefused(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	boss := admin(client)
	user := unactivatedUser(client)

	sendReminders(t, client, boss, user.ID)
	result := sendReminders(t, client, boss, user.ID)

	if result.Sent != 0 || result.Refused["too_soon"] != 1 {
		t.Fatalf("result = %+v, want too_soon", result)
	}
	if got := len(emails.QueuedEmails()); got != 1 {
		t.Fatalf("queued %d emails, want 1", got)
	}
}

func TestAReminderAfterTheGapIsSent(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	boss := admin(client)
	user := unactivatedUser(client)

	sendReminders(t, client, boss, user.ID)
	client.Travel(actions.ActivationReminderGap + time.Hour)
	result := sendReminders(t, client, boss, user.ID)

	if result.Sent != 1 {
		t.Fatalf("result = %+v, want one sent", result)
	}
}

func TestTheFourthReminderIsRefused(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	boss := admin(client)
	user := unactivatedUser(client)

	for range actions.MaxActivationReminders {
		if result := sendReminders(t, client, boss, user.ID); result.Sent != 1 {
			t.Fatalf("result = %+v, want one sent", result)
		}
		client.Travel(actions.ActivationReminderGap + time.Hour)
	}
	result := sendReminders(t, client, boss, user.ID)

	if result.Sent != 0 || result.Refused["limit_reached"] != 1 {
		t.Fatalf("result = %+v, want limit_reached", result)
	}
	if got := len(emails.QueuedEmails()); got != actions.MaxActivationReminders {
		t.Fatalf("queued %d emails, want %d", got, actions.MaxActivationReminders)
	}
}

func TestActivatedDeletedAndBlockedUsersAreRefused(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	boss := admin(client)
	activated := client.Create(factories.User)
	deleted := unactivatedUser(client, func(u *models.User) { u.DeletedAt = new(client.Now()) })
	blocked := unactivatedUser(client, func(u *models.User) { u.BlockedAt = new(client.Now()) })

	result := sendReminders(t, client, boss, activated.ID, deleted.ID, blocked.ID)

	if result.Sent != 0 || result.Refused["already_activated"] != 1 || result.Refused["deleted"] != 1 || result.Refused["blocked"] != 1 {
		t.Fatalf("result = %+v, want one of each refusal", result)
	}
	if got := len(emails.QueuedEmails()); got != 0 {
		t.Fatalf("queued %d emails, want 0", got)
	}
	client.AssertDatabaseMissing("activation_reminders", db.Values{"subject_type": "user"})
}

func TestOneRefusalDoesNotStopTheBatch(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	boss := admin(client)
	activated := client.Create(factories.User)
	first, second := unactivatedUser(client), unactivatedUser(client)

	result := sendReminders(t, client, boss, first.ID, activated.ID, second.ID)

	if result.Sent != 2 || result.Refused["already_activated"] != 1 {
		t.Fatalf("result = %+v, want two sent and one refused", result)
	}
	if got := len(emails.QueuedEmails()); got != 2 {
		t.Fatalf("queued %d emails, want 2", got)
	}
}

func TestReminderSummariesCountPerUser(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	boss := admin(client)
	one, two, none := unactivatedUser(client), unactivatedUser(client), unactivatedUser(client)

	sendReminders(t, client, boss, one.ID, two.ID)
	client.Travel(actions.ActivationReminderGap + time.Hour)
	sendReminders(t, client, boss, one.ID)

	summaries, err := models.ReminderSummaries(client.Context(), models.ReminderUser, []int64{one.ID, two.ID, none.ID})
	if err != nil {
		t.Fatal(err)
	}
	if summaries[one.ID].Count != 2 || summaries[two.ID].Count != 1 || summaries[none.ID].Count != 0 {
		t.Fatalf("summaries = %+v, want 2, 1 and 0", summaries)
	}
}

func TestTheBatchStopsAtTheMaximum(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	boss := admin(client)

	ids := make([]int64, actions.MaxRemindersPerBatch+5)
	for i := range ids {
		ids[i] = unactivatedUser(client).ID
	}

	result := sendReminders(t, client, boss, ids...)

	if result.Sent != actions.MaxRemindersPerBatch {
		t.Fatalf("sent = %d, want %d", result.Sent, actions.MaxRemindersPerBatch)
	}
}
