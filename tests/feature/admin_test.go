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

func admin(client *laraveltest.Client) models.Admin {
	country := client.Create(factories.Country, func(c *models.Country) {
		c.Supported = true
		c.Timezone = new("Asia/Nicosia")
	})
	boss := client.Create(factories.Admin, func(a *models.Admin) { a.CountryID = country.ID })

	role, err := models.SuperAdminRole(client.Context())
	if err != nil {
		panic(err)
	}
	if err := models.AssignRole(client.Context(), boss.ID, role.ID, nil); err != nil {
		panic(err)
	}

	return boss
}

// actingAdmin is a new browser with boss logged in. ActingAs can't do this: the app-wide customer session guard
// replaces the user it sets before the admin guard runs.
func actingAdmin(client *laraveltest.Client, boss *models.Admin) *laraveltest.Client {
	browser := client.NewBrowser()
	now := browser.Now().Unix()

	return browser.WithSession(map[string]any{"admin.id": boss.ID, "admin.logged_in_at": now, "admin.last_seen_at": now})
}

func TestTheAdminAreaIsHiddenFromEveryoneButAdmins(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	vendor := vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusActive)

	paths := []string{"/admin/vendors", "/admin/categories"}

	for _, path := range paths {
		client.NewBrowser().Get(path).AssertRedirect("/admin/login")
		client.NewBrowser().ActingAs(&user).Get(path).AssertRedirect("/admin/login")
	}

	other := client.NewBrowser().ActingAs(&user)
	other.Post(fmt.Sprintf("/admin/vendors/%d/disabled", vendor.ID), url.Values{}).AssertRedirect("/admin/login")
	other.Post("/admin/categories", url.Values{"name": {"Roofing"}}).AssertRedirect("/admin/login")

	client.AssertDatabaseHas("vendors", db.Values{"id": vendor.ID, "status": "active"})
	client.AssertDatabaseMissing("categories", db.Values{"name": "Roofing"})
}

func TestAdminsSeeEveryVendorOfACountry(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	country := client.Create(factories.Country)
	supportAllCountries(t, client)
	directoryVendor(t, client, country.ID, models.VendorStatusActive, nil)
	directoryVendor(t, client, country.ID, models.VendorStatusPending, nil)
	directoryVendor(t, client, country.ID, models.VendorStatusDisabled, nil)

	actingAdmin(client, &boss).Get(vendorsURL(country.ID, nil)).
		AssertOK().
		AssertPropCount("vendors.data", 3)
}

func TestAdminsCanDisableAVendor(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)

	for _, status := range []string{models.VendorStatusActive, models.VendorStatusPending} {
		vendor := vendorWithStatus(t, client, client.Create(factories.User), status)

		actingAdmin(client, &boss).Post(fmt.Sprintf("/admin/vendors/%d/disabled", vendor.ID), withReason()).
			AssertRedirect(fmt.Sprintf("/admin/vendors/%d", vendor.ID))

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

	actingAdmin(client, &boss).DeleteJSON(fmt.Sprintf("/admin/vendors/%d/disabled", verified.ID), reasonBody).
		AssertRedirect(fmt.Sprintf("/admin/vendors/%d", verified.ID))
	actingAdmin(client, &boss).DeleteJSON(fmt.Sprintf("/admin/vendors/%d/disabled", unverified.ID), reasonBody)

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

	actingAdmin(client, &boss).Post(fmt.Sprintf("/admin/vendors/%d/disabled", vendor.ID), withReason())

	client.ActingAs(&owner).Get("/vendor/settings").AssertRedirect("/vendor")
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

	actingAdmin(client, &boss).Post(fmt.Sprintf("/admin/vendors/%d/disabled", vendor.ID), withReason()).
		AssertRedirect(fmt.Sprintf("/admin/vendors/%d", vendor.ID))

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

	actingAdmin(client, &boss).Post(fmt.Sprintf("/admin/vendors/%d/disabled", vendor.ID), withReason())

	client.AssertDatabaseHas("appointments", db.Values{"id": started.ID, "status": "booked"})
}

func TestDisablingAVendorRecordsWhoAndWhy(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	vendor := vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusActive)
	path := fmt.Sprintf("/admin/vendors/%d/disabled", vendor.ID)

	actingAdmin(client, &boss).Post(path, withReason()).AssertRedirect(fmt.Sprintf("/admin/vendors/%d", vendor.ID))

	client.AssertDatabaseHas("vendors", db.Values{
		"id": vendor.ID, "status": "disabled", "disabled_by": boss.ID, "disabled_reason": fraudReason,
	})
	client.AssertDatabaseHas("audit_logs", db.Values{
		"action": "vendor.disabled", "actor_type": "admin", "actor_id": boss.ID,
		"subject_type": "vendor", "subject_id": vendor.ID, "country_id": vendor.CountryID, "reason": fraudReason,
	})
	supportAllCountries(t, client)
	actingAdmin(client, &boss).Get(vendorsURL(vendor.CountryID, nil)).AssertProp("vendors.data.0.disabled_by", boss.Name).
		AssertProp("vendors.data.0.disabled_reason", fraudReason)

	actingAdmin(client, &boss).DeleteJSON(path, reasonBody).AssertRedirect(fmt.Sprintf("/admin/vendors/%d", vendor.ID))

	row, err := model.Find[models.Vendor](client.Context(), vendor.ID)
	if err != nil {
		t.Fatal(err)
	}
	if row.DisabledAt != nil || row.DisabledBy != nil || row.DisabledReason != nil {
		t.Fatalf("enabling kept %v %v %v", row.DisabledAt, row.DisabledBy, row.DisabledReason)
	}
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "vendor.enabled", "actor_id": boss.ID, "subject_id": vendor.ID})
}

func TestADeletedAccountStillDisablesItsVendorWithoutAnAdmin(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)

	deleteAccount(t, client, owner)

	client.AssertDatabaseHas("vendors", db.Values{"id": vendor.ID, "status": models.VendorStatusDisabled, "disabled_by": nil})
	client.AssertDatabaseMissing("audit_logs", db.Values{"action": "vendor.disabled"})
}

func TestUnblockingIsAudited(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	blocked := client.Create(factories.User, func(u *models.User) { u.BlockedAt = new(client.Now()) })

	actingAdmin(client, &boss).DeleteJSON(blockPath(blocked.ID), reasonBody).AssertRedirect(userPage(blocked.ID))
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "user.unblocked", "actor_id": boss.ID, "subject_type": "user", "subject_id": blocked.ID})
}
