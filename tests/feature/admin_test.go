package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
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
