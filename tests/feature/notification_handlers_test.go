package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func notificationFor(client *laraveltest.Client, user models.User, with ...func(*models.Notification)) models.Notification {
	return client.Create(factories.Notification, append([]func(*models.Notification){
		func(n *models.Notification) { n.UserID = user.ID },
	}, with...)...)
}

func readURL(notification models.Notification) string {
	return fmt.Sprintf("/notifications/%d/read", notification.ID)
}

func isRead(t *testing.T, client *laraveltest.Client, notification models.Notification) bool {
	t.Helper()

	fresh, err := model.Find[models.Notification](client.Context(), notification.ID)
	if err != nil {
		t.Fatal(err)
	}

	return fresh.ReadAt != nil
}

func TestNotificationRoutesNeedAVerifiedUser(t *testing.T) {
	client := tests.New(t)
	unverified := client.Create(factories.User.State(factories.Unverified))
	owner := client.Create(factories.User)
	notification := notificationFor(client, owner)

	client.Get("/notifications").AssertRedirect("/login")
	client.Post("/notifications/read", nil).AssertRedirect("/login")
	client.Put(readURL(notification), nil).AssertRedirect("/login")

	client.ActingAs(&unverified).Get("/notifications").AssertRedirect("/email/verify")
}

func TestUsersListTheirOwnNotificationsNewestFirst(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)

	older := notificationFor(client, user, func(n *models.Notification) { n.CreatedAt = time.Now().Add(-time.Hour) })
	newer := notificationFor(client, user)
	notificationFor(client, other)

	client.ActingAs(&user).Get("/notifications").
		AssertInertia("notifications/Index").
		AssertPropCount("history.data", 2).
		AssertProp("history.data.0.id", newer.ID).
		AssertProp("history.data.1.id", older.ID).
		AssertProp("history.data.0.audience", "vendor").
		AssertProp("history.data.0.data.timezone", "Europe/Athens").
		AssertProp("history.data.0.read", false).
		AssertProp("notifications.unread", 2) // the bell's shared prop is not replaced by the page's own
}

func TestTheHistoryIsPaginated(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for range 21 {
		notificationFor(client, user)
	}

	browser := client.ActingAs(&user)
	browser.Get("/notifications").AssertPropCount("history.data", 20)
	browser.Get("/notifications?page=2").AssertPropCount("history.data", 1)
}

func TestUsersMarkOneNotificationRead(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	notification := notificationFor(client, user)
	untouched := notificationFor(client, user)

	client.ActingAs(&user).Put(readURL(notification), nil).AssertRedirect("/appointments?tab=with-me")

	if !isRead(t, client, notification) {
		t.Error("the notification is still unread")
	}
	if isRead(t, client, untouched) {
		t.Error("another notification was marked read")
	}

	client.ActingAs(&user).Put(readURL(notification), nil).AssertRedirect("/appointments?tab=with-me")
}

func TestUsersCannotMarkSomeoneElsesNotificationRead(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	theirs := notificationFor(client, other)

	client.ActingAs(&user).Put(readURL(theirs), nil).AssertNotFound()

	if isRead(t, client, theirs) {
		t.Error("someone else's notification was marked read")
	}
}

func TestUsersMarkAllTheirNotificationsRead(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	first := notificationFor(client, user)
	second := notificationFor(client, user)
	theirs := notificationFor(client, other)

	client.ActingAs(&user).From("/notifications").Post("/notifications/read", nil).AssertRedirect("/notifications")

	if !isRead(t, client, first) || !isRead(t, client, second) {
		t.Error("the user's notifications are not all read")
	}
	if isRead(t, client, theirs) {
		t.Error("someone else's notification was marked read")
	}
}

func TestPagesShareTheUnreadCountAndLatestNotifications(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	notificationFor(client, user)
	notificationFor(client, user)
	notificationFor(client, user, func(n *models.Notification) { n.ReadAt = new(time.Now()) })
	notificationFor(client, other)

	browser := client.ActingAs(&user)
	browser.Get("/profile").
		AssertProp("notifications.unread", 2).
		AssertPropCount("notifications.latest", 3)

	browser.Post("/notifications/read", nil)
	browser.Get("/profile").AssertProp("notifications.unread", 0)

	client.Get("/").AssertProp("notifications", nil)
}

func TestTheBellListsOnlyTheLatestEight(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for range 10 {
		notificationFor(client, user)
	}

	client.ActingAs(&user).Get("/profile").
		AssertProp("notifications.unread", 10).
		AssertPropCount("notifications.latest", 8)
}

func TestThePollingReloadReturnsOnlyTheNotifications(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	notificationFor(client, user)

	page := client.ActingAs(&user).Get("/profile")
	page.AssertProp("notifications.unread", 1)

	notificationFor(client, user)

	page.ReloadOnly("notifications").
		AssertProp("notifications.unread", 2).
		AssertPropMissing("auth")
}
