package feature_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/jobs"
	"app/mails"
	"app/models"
	"app/tests"
)

// requestExport asks for the user's data, which the test queue builds at once, and returns the export and its address.
func requestExport(t *testing.T, client *laraveltest.Client, user models.User) (models.DataExport, string) {
	t.Helper()

	client.ActingAs(&user).Post("/profile/export", url.Values{}).AssertRedirect("/profile")

	export, err := model.Query[models.DataExport]().WhereEq("user_id", user.ID).OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatalf("no export was recorded: %v", err)
	}

	// The queue runs jobs at once in tests, so the file is already there.
	return export, fmt.Sprintf("/profile/export/%d", export.ID)
}

func TestRequestingAnExportQueuesIt(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	queued := queuetest.New(client)
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/profile/export", url.Values{}).AssertRedirect("/profile")

	queued.AssertPushedTimes[jobs.ExportUserData](1)
	client.AssertDatabaseHas("data_exports", db.Values{"user_id": user.ID, "status": "pending"})
}

func TestExportContainsOnlyOwnData(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	vendor := availableVendor(t, client)
	me := client.Create(factories.User, func(u *models.User) { u.Name = "Maria Exporter" })
	stranger := client.Create(factories.User, func(u *models.User) { u.Name = "Stranger Danger" })

	mine := bookedFor(t, client, vendor, me, "2027-03-08T07:00:00Z")
	if err := model.Update(client.Context(), &mine, db.Values{"note": "my own note"}); err != nil {
		t.Fatal(err)
	}
	bookedFor(t, client, vendor, stranger, "2027-03-08T08:00:00Z")
	if err := models.SaveCustomerNote(client.Context(), vendor.ID, models.CustomerRef(&me.ID, nil), "vendor secret about Maria"); err != nil {
		t.Fatal(err)
	}
	review := models.Review{VendorID: vendor.ID, UserID: &me.ID, Rating: 4, Status: "published"}
	review.Body = new("Good work")
	if err := model.Create(client.Context(), &review); err != nil {
		t.Fatal(err)
	}
	other := models.Review{VendorID: vendor.ID, UserID: &stranger.ID, Rating: 1, Status: "published"}
	other.Body = new("Terrible, said the stranger")
	if err := model.Create(client.Context(), &other); err != nil {
		t.Fatal(err)
	}

	_, path := requestExport(t, client, me)
	response := client.ActingAs(&me).Get(path).AssertOK().AssertHeaderContains("Content-Disposition", "attachment")

	var data map[string]any
	if err := json.Unmarshal([]byte(response.Body), &data); err != nil {
		t.Fatalf("the export is not JSON: %v\n%s", err, response.Body)
	}
	for _, section := range []string{"profile", "appointments", "reviews", "notifications"} {
		if _, ok := data[section]; !ok {
			t.Errorf("the export has no %q section", section)
		}
	}

	for _, want := range []string{"Maria Exporter", me.Email, "my own note", "Good work", vendor.Name} {
		if !strings.Contains(response.Body, want) {
			t.Errorf("the export lacks %q", want)
		}
	}
	for _, secret := range []string{"Stranger Danger", stranger.Email, "vendor secret", "Terrible, said the stranger"} {
		if strings.Contains(response.Body, secret) {
			t.Errorf("the export holds another person's data: %q", secret)
		}
	}
}

func TestTheCustomerIsToldWhenTheExportIsReady(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	user := client.Create(factories.User)
	emails := mailtest.New(client)

	requestExport(t, client, user)

	emails.AssertQueuedTimes[mails.AppointmentNotice](1)
	client.AssertDatabaseHas("data_exports", db.Values{"user_id": user.ID, "status": "ready"})
}

func TestExportLinkRequiresLogin(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	user := client.Create(factories.User)
	someoneElse := client.Create(factories.User)
	_, path := requestExport(t, client, user)

	client.Get(path).AssertRedirect("/login")
	client.ActingAs(&someoneElse).Get(path).AssertNotFound()
	client.ActingAs(&user).Get(path).AssertOK()
}

func TestAnExportThatIsNotReadyIsNotFound(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	queuetest.New(client)
	user := client.Create(factories.User)
	client.ActingAs(&user).Post("/profile/export", url.Values{}).AssertRedirect("/profile")
	export, err := model.Query[models.DataExport]().WhereEq("user_id", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Get(fmt.Sprintf("/profile/export/%d", export.ID)).AssertNotFound()
}

func TestExportFileExpires(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	user := client.Create(factories.User)
	export, path := requestExport(t, client, user)
	client.ActingAs(&user).Get(path).AssertOK()

	client.TravelTo(export.CreatedAt.Add(models.ExportLifetime + time.Minute))
	client.ActingAs(&user).Get(path).AssertNotFound()

	client.Command("exports:prune").AssertSuccessful()

	client.AssertDatabaseCount("data_exports", 0)
	client.Disk("local").AssertMissing(models.ExportPath(export.ID))
}

func TestExportIsRateLimited(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	queuetest.New(client)
	user := client.Create(factories.User)

	for range 3 {
		client.ActingAs(&user).Post("/profile/export", url.Values{}).AssertRedirect("/profile")
	}

	client.ActingAs(&user).Post("/profile/export", url.Values{}).AssertStatus(429)
}

func TestDeletingTheAccountDeletesItsExports(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	user := client.Create(factories.User)
	export, _ := requestExport(t, client, user)
	client.Disk("local").AssertExists(models.ExportPath(export.ID))

	client.ActingAs(&user).DeleteJSON("/account", deleteAccountForm("password")).AssertRedirect("/")

	client.Disk("local").AssertMissing(models.ExportPath(export.ID))
}

func TestTheExportJobBuildsTheFileAndMarksItReady(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	queuetest.New(client)
	user := client.Create(factories.User)
	export := models.DataExport{UserID: user.ID}
	if err := model.Create(client.Context(), &export); err != nil {
		t.Fatal(err)
	}

	client.Attempt(jobs.ExportUserData{ExportID: export.ID}).AssertSucceeded()

	client.Disk("local").AssertExists(models.ExportPath(export.ID))
	client.AssertDatabaseHas("data_exports", db.Values{"id": export.ID, "status": "ready"})
}

func TestAnExportThatFailsIsMarkedFailedAndCanBeRequestedAgain(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	user := client.Create(factories.User)
	export := models.DataExport{UserID: user.ID}
	if err := model.Create(client.Context(), &export); err != nil {
		t.Fatal(err)
	}

	if err := (jobs.ExportUserData{ExportID: export.ID}).Failed(client.Context(), errors.New("the disk is full")); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("data_exports", db.Values{"id": export.ID, "status": "failed"})
	client.ActingAs(&user).Get("/profile").AssertOK().AssertProp("data_export.status", "failed")
	client.ActingAs(&user).Get(fmt.Sprintf("/profile/export/%d", export.ID)).AssertNotFound()

	queued := queuetest.New(client)
	client.ActingAs(&user).Post("/profile/export", url.Values{}).AssertRedirect("/profile")
	queued.AssertPushedTimes[jobs.ExportUserData](1)
	client.ActingAs(&user).Get("/profile").AssertOK().AssertProp("data_export.status", "pending")
}
