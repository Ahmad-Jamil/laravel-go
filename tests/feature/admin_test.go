package feature_test

import (
	"fmt"
	"net/url"
	"slices"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

func admin(client *laraveltest.Client) models.User {
	return client.Create(factories.User, func(u *models.User) { u.IsAdmin = true })
}

func TestTheAdminAreaIsHiddenFromEveryoneButAdmins(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	vendor := vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusActive)

	paths := []string{"/admin/vendors", "/admin/categories"}

	for _, path := range paths {
		client.NewBrowser().Get(path).AssertRedirect("/login")
		client.NewBrowser().ActingAs(&user).Get(path).AssertNotFound()
	}

	other := client.NewBrowser().ActingAs(&user)
	other.PostJSON(fmt.Sprintf("/admin/vendors/%d/disabled", vendor.ID), nil).AssertNotFound()
	other.PostJSON("/admin/categories", map[string]string{"name": "Roofing"}).AssertNotFound()

	client.AssertDatabaseHas("vendors", db.Values{"id": vendor.ID, "status": "active"})
	client.AssertDatabaseMissing("categories", db.Values{"name": "Roofing"})
}

func TestAdminsSeeEveryVendor(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusActive)
	vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusPending)
	vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusDisabled)

	client.ActingAs(&boss).Get("/admin/vendors").
		AssertOK().
		AssertPropCount("vendors.data", 3)
}

func TestAdminsCanDisableAVendor(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)

	for _, status := range []string{models.VendorStatusActive, models.VendorStatusPending} {
		vendor := vendorWithStatus(t, client, client.Create(factories.User), status)

		client.ActingAs(&boss).Post(fmt.Sprintf("/admin/vendors/%d/disabled", vendor.ID), url.Values{}).
			AssertRedirect("/admin/vendors")

		client.AssertDatabaseHas("vendors", db.Values{"id": vendor.ID, "status": "disabled"})
	}
}

func TestAdminsCanEnableAVendorAgain(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)

	verified := vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusDisabled)
	unverified := vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusDisabled)
	if _, err := db.Table("vendors").WhereEq("id", unverified.ID).Update(client.Context(), db.Values{"email_verified_at": nil}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&boss).DeleteJSON(fmt.Sprintf("/admin/vendors/%d/disabled", verified.ID)).
		AssertRedirect("/admin/vendors")
	client.ActingAs(&boss).DeleteJSON(fmt.Sprintf("/admin/vendors/%d/disabled", unverified.ID))

	// Enabling restores what the owner's email verification allows; it never skips verification.
	client.AssertDatabaseHas("vendors", db.Values{"id": verified.ID, "status": "active"})
	client.AssertDatabaseHas("vendors", db.Values{"id": unverified.ID, "status": "pending"})
}

func TestDisablingAVendorLocksItsOwnerOutOfActiveViews(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	owner := client.Create(factories.User)
	vendor := vendorWithStatus(t, client, owner, models.VendorStatusActive)

	client.ActingAs(&owner).Get("/vendor/settings").AssertOK()

	client.ActingAs(&boss).Post(fmt.Sprintf("/admin/vendors/%d/disabled", vendor.ID), url.Values{})

	client.ActingAs(&owner).Get("/vendor/settings").AssertRedirect("/vendor")
}

func TestAdminsSeeTheirAdminFlagInTheNavigation(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	user := client.Create(factories.User)

	client.ActingAs(&boss).Get("/").AssertProp("auth.is_admin", true)
	client.ActingAs(&user).Get("/").AssertProp("auth.is_admin", false)
}

func TestAdminsCanManageCategories(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	existing := client.Create(factories.Category)

	client.ActingAs(&boss).Post("/admin/categories", url.Values{"name": {"Roofing"}}).
		AssertRedirect("/admin/categories")
	client.AssertDatabaseHas("categories", db.Values{"name": "Roofing"})

	client.ActingAs(&boss).Get("/admin/categories").AssertOK().AssertPropCount("categories", 2)

	client.ActingAs(&boss).Put(fmt.Sprintf("/admin/categories/%d", existing.ID), url.Values{"name": {"Painting"}}).
		AssertRedirect("/admin/categories")
	client.AssertDatabaseHas("categories", db.Values{"id": existing.ID, "name": "Painting"})

	client.ActingAs(&boss).DeleteJSON(fmt.Sprintf("/admin/categories/%d", existing.ID)).
		AssertRedirect("/admin/categories")
	client.AssertDatabaseMissing("categories", db.Values{"id": existing.ID})
}

func TestCategoryNamesAreValidated(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	existing := client.Create(factories.Category)
	other := client.Create(factories.Category)

	post := func() *laraveltest.Client { return client.NewBrowser().ActingAs(&boss) }

	post().Post("/admin/categories", url.Values{"name": {""}}).AssertInvalid("name")
	post().Post("/admin/categories", url.Values{"name": {existing.Name}}).AssertInvalid("name")
	post().Post("/admin/categories", url.Values{"name": {string(make([]byte, 256))}}).AssertInvalid("name")

	path := fmt.Sprintf("/admin/categories/%d", other.ID)
	post().Put(path, url.Values{"name": {existing.Name}}).AssertInvalid("name")
	post().Put(path, url.Values{"name": {other.Name}}).AssertRedirect("/admin/categories")
}

func TestACategoryInUseCannotBeDeleted(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	owner := client.Create(factories.User)
	vendor := vendorWithStatus(t, client, owner, models.VendorStatusActive)

	client.ActingAs(&boss).DeleteJSON(fmt.Sprintf("/admin/categories/%d", vendor.CategoryID)).
		AssertInvalid("category")

	client.AssertDatabaseHas("categories", db.Values{"id": vendor.CategoryID})
}

func TestDisablingAVendorCancelsItsUpcomingAppointmentsAndTellsCustomers(t *testing.T) {
	client := tests.New(t)
	vendor := approvingVendor(t, client)
	boss := admin(client)
	requester, request := requested(t, client, vendor, slotA)

	if err := model.Update(client.Context(), &vendor, db.Values{"requires_approval": false}); err != nil {
		t.Fatal(err)
	}
	booker := client.Create(factories.User)
	booked := bookedFor(t, client, vendor, booker, slotB)
	emails := mailtest.New(client)

	client.ActingAs(&boss).Post(fmt.Sprintf("/admin/vendors/%d/disabled", vendor.ID), url.Values{}).
		AssertRedirect("/admin/vendors")

	for _, appointment := range []models.Appointment{request, booked} {
		client.AssertDatabaseHas("appointments", db.Values{"id": appointment.ID, "status": "cancelled", "cancelled_by": "vendor"})
	}
	for _, customer := range []models.User{requester, booker} {
		if got := typesOf(notificationsOf(t, client, customer)); !slices.Contains(got, models.NotificationCancelled) {
			t.Errorf("notifications of %s = %v, want a cancellation", customer.Email, got)
		}
		emails.AssertQueued(func(m mails.AppointmentNotice, email mail.QueuedEmail) bool {
			return email.HasTo(customer.Email) && m.Heading == "Appointment cancelled"
		})
	}
}

func TestDisabledVendorsCannotAnswerRequestsOrCloseAppointments(t *testing.T) {
	client := tests.New(t)
	vendor := approvingVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	_, request := requested(t, client, vendor, slotA)

	if err := model.Update(client.Context(), &vendor, db.Values{"requires_approval": false}); err != nil {
		t.Fatal(err)
	}
	started := bookedFor(t, client, vendor, client.Create(factories.User), slotB)
	client.TravelTo(slotAStart.Add(3 * time.Hour))
	if err := model.Update(client.Context(), &vendor, db.Values{"status": models.VendorStatusDisabled}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&owner).Put(approvalURL(request), url.Values{"decision": {"accept"}}).AssertRedirect("/vendor")
	client.ActingAs(&owner).Put(outcomeURL(started), url.Values{"outcome": {"completed"}}).AssertRedirect("/vendor")

	client.AssertDatabaseHas("appointments", db.Values{"id": request.ID, "status": "pending"})
	client.AssertDatabaseHas("appointments", db.Values{"id": started.ID, "status": "booked"})
}

func TestDisablingKeepsStartedAppointments(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	boss := admin(client)
	started := bookedFor(t, client, vendor, client.Create(factories.User), slotA)
	client.TravelTo(slotAStart.Add(time.Hour))

	client.ActingAs(&boss).Post(fmt.Sprintf("/admin/vendors/%d/disabled", vendor.ID), url.Values{})

	client.AssertDatabaseHas("appointments", db.Values{"id": started.ID, "status": "booked"})
}
