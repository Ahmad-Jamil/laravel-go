package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

const (
	suspendedText    = "Your account has been suspended. Contact support."
	suspensionReason = "Abusive messages to three vendors"
)

func suspensionPath(id int64) string { return fmt.Sprintf("/admin/users/%d/suspension", id) }

// suspend has boss suspend the user with suspensionReason and a valid code.
func suspend(t *testing.T, client *laraveltest.Client, boss models.Admin, user models.User) {
	t.Helper()

	form := url.Values{"reason": {suspensionReason}, "code": {validCode(t, client, boss)}}
	actingAdmin(client, &boss).Post(suspensionPath(user.ID), form).AssertRedirect(userPage(user.ID))
}

func reactivate(t *testing.T, client *laraveltest.Client, boss models.Admin, user models.User) {
	t.Helper()

	form := map[string]string{"reason": "Spoke with the user on the phone", "code": validCode(t, client, boss)}
	actingAdmin(client, &boss).DeleteJSON(suspensionPath(user.ID), form).AssertRedirect(userPage(user.ID))
}

func logIn(browser *laraveltest.Client, user models.User) {
	browser.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}, "remember": {"1"}})
}

func TestASuspendedUserCannotLogIn(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	user := client.Create(factories.User)

	suspend(t, client, boss, user)

	client.NewBrowser().Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertInvalidMessage("email", suspendedText).
		AssertGuest()
}

func TestASuspendedUsersOpenSessionEnds(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	user := client.Create(factories.User)
	browser := client.NewBrowser()
	logIn(browser, user)
	browser.Get("/appointments").AssertOK().AssertAuthenticatedAs(&user)

	suspend(t, client, boss, user)

	// The remember token is gone, so the "remember me" cookie cannot log the user back in either.
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "remember_token": nil})
	browser.Get("/appointments").AssertRedirect("/login").AssertSessionHas("status", suspendedText).AssertGuest()
	browser.Get("/appointments").AssertRedirect("/login").AssertGuest()
}

func TestSuspendingNeedsAReasonAndACode(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	user := client.Create(factories.User)
	browser := actingAdmin(client, &boss)

	browser.Post(suspensionPath(user.ID), url.Values{}).AssertInvalid("reason", "code")
	browser.Post(suspensionPath(user.ID), url.Values{"reason": {suspensionReason}, "code": {wrongCode(t, client, boss)}}).AssertInvalid("code")
	long := url.Values{"reason": {strings.Repeat("a", 501)}, "code": {validCode(t, client, boss)}}
	browser.Post(suspensionPath(user.ID), long).AssertInvalid("reason")

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "suspended_at": nil})
	client.AssertDatabaseMissing("audit_logs", db.Values{"action": "user.suspended"})
}

func TestSuspendingNeedsItsPermission(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.UsersView, models.UsersUnblock)
	user := client.Create(factories.User)

	actingAdmin(client, &staff).Post(suspensionPath(user.ID), confirmation(t, client, staff)).AssertForbidden()
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "suspended_at": nil})
}

func TestSuspensionIsAuditedAndTheUserIsEmailed(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	boss := admin(client)
	user := client.Create(factories.User)

	suspend(t, client, boss, user)

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "suspended_by": boss.ID, "suspended_reason": suspensionReason})
	client.AssertDatabaseHas("audit_logs", db.Values{
		"action": "user.suspended", "actor_id": boss.ID, "subject_type": "user", "subject_id": user.ID, "reason": suspensionReason,
	})
	sent := emails.Queued[mails.AccountSuspended]()
	if len(sent) != 1 || !sent[0].HasTo(user.Email) {
		t.Fatalf("suspension emails = %d, want 1 to the user", len(sent))
	}
	if strings.Contains(sent[0].HTML, suspensionReason) || strings.Contains(sent[0].Text, suspensionReason) {
		t.Fatal("the suspension email holds the admin's reason")
	}

	reactivate(t, client, boss, user)

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "suspended_at": nil, "suspended_by": nil, "suspended_reason": nil})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "user.reactivated", "actor_id": boss.ID, "subject_id": user.ID})
	emails.AssertQueued(func(m mails.AccountReactivated, email mail.QueuedEmail) bool { return email.HasTo(user.Email) })
	client.NewBrowser().Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticatedAs(&user)
}

func TestReactivatingDoesNotUnblock(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	user := blockedUser(t, client)

	suspend(t, client, boss, user)
	reactivate(t, client, boss, user)

	client.NewBrowser().Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertInvalidMessage("email", blockedText).
		AssertGuest()

	actingAdmin(client, &boss).Delete(blockPath(user.ID))
	client.NewBrowser().Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticatedAs(&user)
}

func TestUnblockingDoesNotReactivate(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	user := blockedUser(t, client)

	suspend(t, client, boss, user)
	actingAdmin(client, &boss).Delete(blockPath(user.ID)).AssertRedirect(userPage(user.ID))

	client.NewBrowser().Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertInvalidMessage("email", suspendedText).
		AssertGuest()
}

func TestSuspendingTwiceIsRefused(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	user := client.Create(factories.User)

	suspend(t, client, boss, user)
	actingAdmin(client, &boss).Post(suspensionPath(user.ID), url.Values{"reason": {suspensionReason}, "code": {validCode(t, client, boss)}}).
		AssertRedirect(userPage(user.ID)).
		AssertSessionHas("status", "This user is already suspended.")
	client.AssertDatabaseCount("audit_logs", countAudits(t, client, "user.suspended", 1))

	other := client.Create(factories.User)
	actingAdmin(client, &boss).DeleteJSON(suspensionPath(other.ID), map[string]string{"reason": "Spoke with the user on the phone", "code": validCode(t, client, boss)}).
		AssertRedirect(userPage(other.ID)).
		AssertSessionHas("status", "This user is not suspended.")
	client.AssertDatabaseMissing("audit_logs", db.Values{"action": "user.reactivated"})
}

func TestADeletedUserCannotBeSuspended(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	user := client.Create(factories.User, func(u *models.User) { u.DeletedAt = new(client.Now()) })

	actingAdmin(client, &boss).Post(suspensionPath(user.ID), confirmation(t, client, boss)).AssertNotFound()
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "suspended_at": nil})
}

func TestTheUserSeesAFixedMessage(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	user := client.Create(factories.User)
	browser := client.NewBrowser()
	logIn(browser, user)

	suspend(t, client, boss, user)

	browser.Get("/appointments").AssertDontSee(suspensionReason)
	browser.Get("/login").AssertOK().AssertDontSee(suspensionReason)
	client.NewBrowser().Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertDontSee(suspensionReason)

	// Admins see the reason on the user's page.
	actingAdmin(client, &boss).Get(userPage(user.ID)).AssertProp("person.suspended_reason", suspensionReason)
}

func TestSuspendingAUserLeavesAnAdminWithTheSameEmail(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	staff := roleAdmin(client, models.UsersView)
	user := client.Create(factories.User, func(u *models.User) { u.Email = staff.Email })

	suspend(t, client, boss, user)

	client.AssertDatabaseHas("admins", db.Values{"id": staff.ID, "email": staff.Email, "deactivated_at": nil})
	actingAdmin(client, &staff).Get(userPage(user.ID)).AssertOK()
}

// countAudits checks that the action was audited want times, and returns how many audit rows there are in all.
func countAudits(t *testing.T, client *laraveltest.Client, action string, want int) int {
	t.Helper()

	got, err := db.Table("audit_logs").WhereEq("action", action).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("%s audited %d times, want %d", action, got, want)
	}
	total, err := db.Table("audit_logs").Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return total
}

func TestANewPasswordDoesNotLetASuspendedUserIn(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	boss := admin(client)
	user := client.Create(factories.User)

	suspend(t, client, boss, user)
	client.NewBrowser().Post("/forgot-password", url.Values{"email": {user.Email}})

	client.NewBrowser().Post("/reset-password", url.Values{
		"token": {resetToken(t, emails)}, "email": {user.Email},
		"password": {"a-new-Passw0rd!"}, "password_confirmation": {"a-new-Passw0rd!"},
	}).AssertRedirect("/login").AssertSessionHas("status", suspendedText).AssertGuest()
}
