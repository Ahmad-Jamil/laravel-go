package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func userNotesPath(id int64) string   { return fmt.Sprintf("/admin/users/%d/notes", id) }
func vendorNotesPath(id int64) string { return fmt.Sprintf("/admin/vendors/%d/notes", id) }

func note(body string) url.Values { return url.Values{"body": {body}} }

func TestANoteIsSavedAndShownNewestFirstOnStaffNotes(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	user := client.Create(factories.User)
	vendor := vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusActive)
	browser := actingAdmin(client, &boss)

	browser.Post(userNotesPath(user.ID), note("Called about a refund.")).
		AssertRedirect(userPage(user.ID)).
		AssertSessionHas("status", "Note added.")
	client.TravelTo(client.Now().Add(time.Minute))
	browser.Post(userNotesPath(user.ID), note("  Refund settled by the vendor.\nNothing else to do.  ")).AssertRedirect(userPage(user.ID))
	browser.Post(vendorNotesPath(vendor.ID), note("Asked for a new category.")).AssertRedirect(adminVendorPage(vendor.ID))

	browser.Get(userPage(user.ID)).
		AssertPropCount("person.notes", 2).
		AssertProp("person.notes.0.body", "Refund settled by the vendor.\nNothing else to do.").
		AssertProp("person.notes.0.author", boss.Name).
		AssertProp("person.notes.1.body", "Called about a refund.")
	browser.Get(adminVendorPage(vendor.ID)).
		AssertPropCount("vendor.notes", 1).
		AssertProp("vendor.notes.0.body", "Asked for a new category.")
}

func TestBlankAndTooLongNotesAreRefusedOnStaffNotes(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	user := client.Create(factories.User)
	browser := actingAdmin(client, &boss)

	browser.Post(userNotesPath(user.ID), note("")).AssertInvalid("body")
	browser.Post(userNotesPath(user.ID), note("    \n  ")).AssertInvalid("body")
	browser.Post(userNotesPath(user.ID), note(strings.Repeat("é", 2001))).AssertInvalid("body")
	client.AssertDatabaseEmpty("staff_notes")

	browser.Post(userNotesPath(user.ID), note(strings.Repeat("é", 2000))).AssertRedirect(userPage(user.ID))
	html := "<b>VIP</b> <script>alert(1)</script>"
	browser.Post(userNotesPath(user.ID), note(html)).AssertRedirect(userPage(user.ID))

	// HTML is kept as typed; the page shows it as text.
	browser.Get(userPage(user.ID)).AssertProp("person.notes.0.body", html)
}

func TestNotesNeedAPermissionToWriteOnStaffNotes(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.UsersView, models.VendorsView)
	user := client.Create(factories.User)
	vendor := vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusActive)

	actingAdmin(client, &staff).Post(userNotesPath(user.ID), note("A note")).AssertForbidden()
	actingAdmin(client, &staff).Post(vendorNotesPath(vendor.ID), note("A note")).AssertForbidden()
	client.AssertDatabaseEmpty("staff_notes")

	writer := roleAdmin(client, models.UsersView, models.NotesWrite)
	actingAdmin(client, &writer).Post(userNotesPath(user.ID), note("A note")).AssertRedirect(userPage(user.ID))
}

func TestOnlyViewersSeeNotesOnStaffNotes(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	vendor := availableVendor(t, client)
	user := client.Create(factories.User)
	appointment := bookedFor(t, client, vendor, user, slotA)
	secret := "Prefers to be called after six."
	actingAdmin(client, &boss).Post(userNotesPath(user.ID), note(secret)).AssertRedirect(userPage(user.ID))
	actingAdmin(client, &boss).Post(vendorNotesPath(vendor.ID), note(secret)).AssertRedirect(adminVendorPage(vendor.ID))

	viewer := roleAdmin(client, models.UsersView)
	actingAdmin(client, &viewer).Get(userPage(user.ID)).AssertProp("person.notes.0.body", secret)

	// Appointments alone open the history, never the notes.
	booker := roleAdmin(client, models.AppointmentsView)
	actingAdmin(client, &booker).Get(userPage(user.ID)).AssertForbidden()
	actingAdmin(client, &booker).Get(appointmentPage(user.ID, appointment.ID)).AssertOK().AssertDontSee(secret)
	actingAdmin(client, &booker).Get(fmt.Sprintf("/admin/vendors/%d/appointments/%d", vendor.ID, appointment.ID)).AssertOK().AssertDontSee(secret)
}

func TestNotesAreAuditedAndCannotBeChangedOnStaffNotes(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	user := client.Create(factories.User)
	vendor := vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusActive)
	browser := actingAdmin(client, &boss)

	browser.Post(userNotesPath(user.ID), note("First contact.")).AssertRedirect(userPage(user.ID))
	browser.Post(vendorNotesPath(vendor.ID), note("Vendor first contact.")).AssertRedirect(adminVendorPage(vendor.ID))
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "note.added", "actor_id": boss.ID, "subject_type": "user", "subject_id": user.ID})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "note.added", "actor_id": boss.ID, "subject_type": "vendor", "subject_id": vendor.ID})

	id, err := db.Table("staff_notes").WhereEq("subject_type", "user").Value[int64](client.Context(), "id")
	if err != nil {
		t.Fatal(err)
	}
	for _, status := range []int{
		browser.WithoutRedirects().Put(fmt.Sprintf("%s/%d", userNotesPath(user.ID), id), note("Changed")).Status,
		browser.WithoutRedirects().Delete(fmt.Sprintf("%s/%d", userNotesPath(user.ID), id)).Status,
		browser.WithoutRedirects().Delete(userNotesPath(user.ID)).Status,
	} {
		if status != http.StatusNotFound && status != http.StatusMethodNotAllowed {
			t.Errorf("changing a note answered %d, want 404 or 405", status)
		}
	}
	client.AssertDatabaseHas("staff_notes", db.Values{"id": id, "body": "First contact."})
}
