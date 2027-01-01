package feature_test

import (
	"bytes"
	"image"
	"image/png"
	"math/rand/v2"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/models"
	"app/tests"
)

// uploadPicture sends the picture form. Inertia sends a real PUT; the test client can only post, so the method is
// spoofed.
func uploadPicture(browser *laraveltest.Client, files ...webtest.File) *webtest.Response {
	return browser.Upload("/admin/account/picture", url.Values{"_method": {"PUT"}}, files...)
}

func storedAdminPicture(t *testing.T, client *laraveltest.Client, id int64) string {
	t.Helper()

	found := client.Find[models.Admin](id)
	if found.Picture == nil {
		t.Fatal("the admin has no stored picture")
	}

	return *found.Picture
}

func TestAnAdminCanSetReplaceAndRemoveTheirPicture(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	boss := admin(client)
	browser := actingAdmin(client, &boss)

	uploadPicture(browser, webtest.FakeImage("picture", "me.png", 64, 64)).AssertRedirect("/admin/account")
	first := storedAdminPicture(t, client, boss.ID)
	client.Disk("public").AssertExists(first)
	if !strings.HasPrefix(first, "admin-pictures/") || strings.Contains(first, "me.png") {
		t.Fatalf("the file was not stored under a random name: %s", first)
	}

	browser.Get("/admin/account").AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Where("admin.picture", func(value any) bool {
				link, _ := value.(string)
				return strings.HasSuffix(link, first)
			})
			props.Where("account.picture", func(value any) bool {
				link, _ := value.(string)
				return strings.HasSuffix(link, first)
			})
		})

	uploadPicture(browser, webtest.FakeImage("picture", "other.png", 80, 80)).AssertRedirect("/admin/account")
	second := storedAdminPicture(t, client, boss.ID)
	if first == second {
		t.Fatal("the path did not change")
	}
	client.Disk("public").AssertExists(second)
	client.Disk("public").AssertMissing(first)

	browser.DeleteJSON("/admin/account/picture").AssertRedirect("/admin/account")
	client.AssertDatabaseHas("admins", db.Values{"id": boss.ID, "picture": nil})
	client.Disk("public").AssertMissing(second)
	browser.Get("/admin/account").AssertOK().AssertProp("admin.picture", nil)

	client.AssertDatabaseHas("audit_logs", db.Values{"action": "admin.picture_changed", "actor_id": boss.ID})
	logs, err := db.Table("audit_logs").WhereEq("action", "admin.picture_changed").Pluck[string](client.Context(), "changes")
	if err != nil {
		t.Fatal(err)
	}
	if len(logs) != 3 {
		t.Fatalf("want 3 audit rows, got %d", len(logs))
	}
	for _, changes := range logs {
		if strings.Contains(changes, "admin-pictures") || strings.Contains(changes, ".png") {
			t.Fatalf("the audit row names the file: %s", changes)
		}
	}
}

func TestAnAdminPictureMustReallyBeASmallJPEGOrPNG(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	boss := admin(client)
	browser := actingAdmin(client, &boss)

	noise := image.NewNRGBA(image.Rect(0, 0, 1000, 1000))
	for i := range noise.Pix {
		noise.Pix[i] = byte(rand.IntN(256))
	}
	var heavy bytes.Buffer
	if err := png.Encode(&heavy, noise); err != nil {
		t.Fatal(err)
	}
	if heavy.Len() <= 2048*1024 {
		t.Fatalf("the test image is only %d bytes", heavy.Len())
	}

	cases := map[string]webtest.File{
		"a pdf":             webtest.FakeFile("picture", "me.pdf", 10),
		"an svg renamed":    {Field: "picture", Name: "me.png", Content: []byte(`<svg xmlns="http://www.w3.org/2000/svg" onload="alert(1)"></svg>`)},
		"a script renamed":  {Field: "picture", Name: "me.jpg", Content: []byte("<?php echo 1;")},
		"too big in bytes":  {Field: "picture", Name: "me.png", Content: heavy.Bytes()},
		"too small a image": webtest.FakeImage("picture", "me.png", 16, 16),
		"too wide":          webtest.FakeImage("picture", "me.png", 4100, 100),
	}

	for name, file := range cases {
		t.Run(name, func(t *testing.T) {
			uploadPicture(browser, file).AssertInvalid("picture")
		})
	}

	uploadPicture(browser).AssertInvalid("picture")

	client.AssertDatabaseHas("admins", db.Values{"id": boss.ID, "picture": nil})
	client.AssertDatabaseMissing("audit_logs", db.Values{"action": "admin.picture_changed"})
}

func TestAnAdminCannotChangeAnotherAdminsPicture(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	boss := admin(client)
	other := admin(client)
	browser := actingAdmin(client, &boss)

	uploadPicture(actingAdmin(client, &other), webtest.FakeImage("picture", "a.png", 64, 64)).AssertRedirect("/admin/account")
	theirs := storedAdminPicture(t, client, other.ID)

	// The form has no id, and a smuggled one is ignored.
	browser.Upload("/admin/account/picture", url.Values{"_method": {"PUT"}, "id": {"1"}, "admin_id": {"2"}},
		webtest.FakeImage("picture", "b.png", 64, 64)).AssertRedirect("/admin/account")
	browser.DeleteJSON("/admin/account/picture")

	client.AssertDatabaseHas("admins", db.Values{"id": other.ID, "picture": theirs})
	client.Disk("public").AssertExists(theirs)
	client.AssertDatabaseHas("admins", db.Values{"id": boss.ID, "picture": nil})
}

func TestTheAdminPictureNeedsALoggedInAdmin(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))

	uploadPicture(client.NewBrowser(), webtest.FakeImage("picture", "a.png", 64, 64)).AssertRedirect("/admin/login")
	client.NewBrowser().DeleteJSON("/admin/account/picture").AssertStatus(401)
}
