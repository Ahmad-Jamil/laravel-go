package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/actions"
	"app/tests"
)

func addAdminNotification(t *testing.T, client *laraveltest.Client, adminID int64, title string, link *string) int64 {
	t.Helper()

	id, err := db.Table("admin_notifications").InsertGetID(client.Context(), db.Values{
		"admin_id": adminID, "type": "role.created", "title": title, "url": link, "created_at": client.Now(), "updated_at": client.Now(),
	})
	if err != nil {
		t.Fatal(err)
	}

	return id
}

func TestAnAdminSeesOnlyTheirOwnNotifications(t *testing.T) {
	client := tests.New(t)
	mine, other := admin(client), admin(client)
	link := "/admin/roles/1/edit"
	first := addAdminNotification(t, client, mine.ID, "Mine", &link)
	addAdminNotification(t, client, other.ID, "Theirs", nil)

	browser := actingAdmin(client, &mine)
	browser.Get("/admin/notifications").AssertOK().AssertInertia("admin/notifications/Index").AssertPropCount("history.data", 1)
	browser.Get("/admin").AssertOK().AssertProp("notifications.unread", 1).AssertPropCount("notifications.latest", 1)

	// Reading marks it read and follows its admin link.
	browser.Put(fmt.Sprintf("/admin/notifications/%d/read", first), url.Values{}).AssertRedirect(link)
	client.AssertDatabaseMissing("admin_notifications", db.Values{"id": first, "read_at": nil})
	browser.Get("/admin/notifications").AssertProp("notifications.unread", 0)
}

func TestAnotherAdminsNotificationIsNotFound(t *testing.T) {
	client := tests.New(t)
	mine, other := admin(client), admin(client)
	theirs := addAdminNotification(t, client, other.ID, "Theirs", nil)

	actingAdmin(client, &mine).Put(fmt.Sprintf("/admin/notifications/%d/read", theirs), url.Values{}).AssertNotFound()
	client.AssertDatabaseHas("admin_notifications", db.Values{"id": theirs, "read_at": nil})
}

func TestMarkingAllReadTouchesOnlyMyNotifications(t *testing.T) {
	client := tests.New(t)
	mine, other := admin(client), admin(client)
	addAdminNotification(t, client, mine.ID, "One", nil)
	addAdminNotification(t, client, mine.ID, "Two", nil)
	theirs := addAdminNotification(t, client, other.ID, "Theirs", nil)

	actingAdmin(client, &mine).Post("/admin/notifications/read", url.Values{})

	client.AssertDatabaseMissing("admin_notifications", db.Values{"admin_id": mine.ID, "read_at": nil})
	client.AssertDatabaseHas("admin_notifications", db.Values{"id": theirs, "read_at": nil})
}

func TestNotificationsNeedAnAdminLogin(t *testing.T) {
	client := tests.New(t)

	client.NewBrowser().Get("/admin/notifications").AssertRedirect("/admin/login")
	client.NewBrowser().Post("/admin/notifications/read", url.Values{}).AssertRedirect("/admin/login")
}

func TestANotificationCanOnlyLinkInsideTheAdminArea(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	other := admin(client)

	for _, link := range []string{"https://evil.test/x", "//evil.test/admin/x", "/admin//evil.test", "/users", "/admin/../login", `/admin/\evil`, "admin/roles"} {
		err := actions.NotifyAdmins(client.Context(), []int64{other.ID}, boss.ID, actions.AdminNotice{Type: "x", Title: "t", URL: link})
		if err != actions.ErrNotificationURL {
			t.Errorf("link %q: err = %v, want ErrNotificationURL", link, err)
		}
	}
	client.AssertDatabaseMissing("admin_notifications", db.Values{"admin_id": other.ID})

	if err := actions.NotifyAdmins(client.Context(), []int64{other.ID, boss.ID, other.ID}, boss.ID, actions.AdminNotice{Type: "x", Title: "t", URL: "/admin/roles"}); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("admin_notifications", db.Values{"admin_id": other.ID, "url": "/admin/roles"})
	client.AssertDatabaseMissing("admin_notifications", db.Values{"admin_id": boss.ID})
	if count, _ := db.Table("admin_notifications").Count(client.Context()); count != 1 {
		t.Errorf("notifications = %d, want 1 (no creator, no duplicate)", count)
	}
}

func TestAStoredNotificationLinkOutsideTheAdminAreaIsNotFollowed(t *testing.T) {
	client := tests.New(t)
	mine := admin(client)

	for _, link := range []string{"https://evil.example/admin/x", "/admin//evil.example", "/admin/../login", "/admin/a\\b"} {
		id := addAdminNotification(t, client, mine.ID, "Bad", &link)

		actingAdmin(client, &mine).Put(fmt.Sprintf("/admin/notifications/%d/read", id), url.Values{}).AssertRedirect("/admin/notifications")
		client.AssertDatabaseMissing("admin_notifications", db.Values{"id": id, "read_at": nil})
	}
}

func TestMarkingAllReadWithoutAReferrerOpensTheNotificationsPage(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	addAdminNotification(t, client, boss.ID, "One", nil)
	browser := actingAdmin(client, &boss).WithoutRedirects()

	browser.Post("/admin/notifications/read", url.Values{}).AssertRedirect("/admin/notifications")
	client.AssertDatabaseMissing("admin_notifications", db.Values{"admin_id": boss.ID, "read_at": nil})

	browser.WithHeader("Referer", "/admin/login").Post("/admin/notifications/read", url.Values{}).
		AssertRedirect("/admin/notifications")
	browser.WithHeader("Referer", testRoot+"/admin/overview").Post("/admin/notifications/read", url.Values{}).
		AssertRedirect("/admin/overview")
}
