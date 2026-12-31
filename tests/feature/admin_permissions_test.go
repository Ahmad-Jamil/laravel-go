package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// roleAdmin is an admin whose only role holds exactly the permissions.
func roleAdmin(client *laraveltest.Client, permissions ...models.Permission) models.Admin {
	return roleAdminUntil(client, nil, permissions...)
}

func roleAdminUntil(client *laraveltest.Client, expires *time.Time, permissions ...models.Permission) models.Admin {
	country := client.Create(factories.Country, func(c *models.Country) {
		c.Supported = true
		c.Timezone = new("Asia/Nicosia")
	})
	staff := client.Create(factories.Admin, func(a *models.Admin) { a.CountryID = country.ID })
	giveRole(client, staff.ID, expires, permissions...)

	return staff
}

func giveRole(client *laraveltest.Client, adminID int64, expires *time.Time, permissions ...models.Permission) int64 {
	ctx := client.Context()
	roleID, err := db.Table("roles").InsertGetID(ctx, db.Values{
		"name":       fmt.Sprintf("Role %d", time.Now().UnixNano()),
		"created_at": client.Now(),
		"updated_at": client.Now(),
	})
	if err != nil {
		panic(err)
	}
	for _, p := range permissions {
		if err := db.Table("role_permissions").Insert(ctx, db.Values{"role_id": roleID, "permission": string(p)}); err != nil {
			panic(err)
		}
	}
	err = db.Table("admin_roles").Insert(ctx, db.Values{
		"admin_id": adminID, "role_id": roleID, "assigned_at": client.Now(), "expires_at": expires,
	})
	if err != nil {
		panic(err)
	}

	return roleID
}

func TestASuperAdminHasEveryPermission(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)

	set, err := models.LoadPermissions(client.Context(), boss.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !set.IsSuperAdmin() {
		t.Fatal("the super admin is not a super admin")
	}
	for _, info := range models.Permissions {
		if !set.Has(info.Name) {
			t.Fatalf("the super admin lacks %s", info.Name)
		}
	}
	if len(set.Names()) != len(models.Permissions) {
		t.Fatalf("names = %d, want %d", len(set.Names()), len(models.Permissions))
	}
}

func TestPermissionsAreTheUnionOfUnexpiredRoles(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.AnalyticsView)
	giveRole(client, staff.ID, nil, models.VendorsView, "removed.permission")
	giveRole(client, staff.ID, new(client.Now().Add(-time.Minute)), models.UsersView)

	set, err := models.LoadPermissions(client.Context(), staff.ID)
	if err != nil {
		t.Fatal(err)
	}
	want := []models.Permission{models.AnalyticsView, models.VendorsView}
	if names := set.Names(); !slices.Equal(names, want) {
		t.Fatalf("names = %v, want %v", names, want)
	}
	if set.Has(models.UsersView) || set.IsSuperAdmin() {
		t.Fatal("an expired role still gave permissions")
	}
}

func TestOnlyASuperAdminGrantsSuperAdminOnlyPermissions(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.RolesView, models.AdminsEdit)
	set, err := models.LoadPermissions(client.Context(), staff.ID)
	if err != nil {
		t.Fatal(err)
	}
	if set.CanGrant(models.AdminsEdit) || !set.CanGrant(models.RolesView) || set.CanGrant(models.VendorsView) {
		t.Fatalf("wrong grants for %v", set.Names())
	}

	boss := admin(client)
	super, err := models.LoadPermissions(client.Context(), boss.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !super.CanGrant(models.AdminsEdit) {
		t.Fatal("a super admin could not grant admins.edit")
	}
}

func TestEveryAdminRouteNeedsItsPermission(t *testing.T) {
	client := tests.New(t)
	vendor := vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusActive)
	category := client.Create(factories.Category)
	blocked := client.Create(factories.User, func(u *models.User) { u.BlockedAt = new(client.Now()) })

	routes := []struct {
		method, path string
		permission   models.Permission
	}{
		{"GET", "/admin/overview", models.AnalyticsView},
		{"GET", "/admin/vendors", models.VendorsView},
		{"GET", fmt.Sprintf("/admin/vendors/%d", vendor.ID), models.VendorsView},
		{"GET", fmt.Sprintf("/admin/vendors/%d/appointments", vendor.ID), models.AppointmentsView},
		{"POST", "/admin/vendors/reminders", models.VendorsSendReminder},
		{"POST", fmt.Sprintf("/admin/vendors/%d/reminders", vendor.ID), models.VendorsSendReminder},
		{"POST", fmt.Sprintf("/admin/vendors/%d/disabled", vendor.ID), models.VendorsDisable},
		{"DELETE", fmt.Sprintf("/admin/vendors/%d/disabled", vendor.ID), models.VendorsEnable},
		{"GET", "/admin/users", models.UsersView},
		{"GET", fmt.Sprintf("/admin/users/%d", blocked.ID), models.UsersView},
		{"GET", fmt.Sprintf("/admin/users/%d/appointments", blocked.ID), models.AppointmentsView},
		{"POST", "/admin/users/reminders", models.UsersSendReminder},
		{"POST", fmt.Sprintf("/admin/users/%d/reminders", blocked.ID), models.UsersSendReminder},
		{"GET", "/admin/blocked-users", models.UsersView},
		{"DELETE", blockPath(blocked.ID), models.UsersUnblock},
		{"POST", suspensionPath(blocked.ID), models.UsersSuspend},
		{"DELETE", suspensionPath(blocked.ID), models.UsersSuspend},
		{"POST", passwordResetPath(blocked.ID), models.UsersSendPasswordReset},
		{"DELETE", sessionsPath(blocked.ID), models.UsersLogoutEverywhere},
		{"POST", userNotesPath(blocked.ID), models.NotesWrite},
		{"POST", vendorNotesPath(vendor.ID), models.NotesWrite},
		{"GET", searchPath("abc"), models.UsersView},
		{"GET", searchPath("abc"), models.VendorsView},
		{"GET", searchPath("abc"), models.AppointmentsView},
		{"GET", "/admin/review-reports", models.ReviewsView},
		{"PUT", "/admin/review-reports/999", models.ReviewsModerate},
		{"GET", "/admin/categories", models.CategoriesView},
		{"POST", "/admin/categories", models.CategoriesManage},
		{"PUT", fmt.Sprintf("/admin/categories/%d", category.ID), models.CategoriesManage},
		{"DELETE", fmt.Sprintf("/admin/categories/%d", category.ID), models.CategoriesManage},
	}

	send := func(browser *laraveltest.Client, method, path string) int {
		form := url.Values{"name": {"Roofing"}}
		switch method {
		case "POST":
			return browser.Post(path, form).Status
		case "PUT":
			return browser.Put(path, form).Status
		case "DELETE":
			return browser.Delete(path).Status
		}

		return browser.Get(path).Status
	}

	without := roleAdmin(client, models.RolesView)
	for _, route := range routes {
		if status := send(actingAdmin(client, &without).WithoutRedirects(), route.method, route.path); status != http.StatusForbidden {
			t.Errorf("%s %s without %s = %d, want 403", route.method, route.path, route.permission, status)
		}
	}
	client.AssertDatabaseHas("vendors", db.Values{"id": vendor.ID, "status": "active"})
	client.AssertDatabaseHas("categories", db.Values{"id": category.ID, "name": category.Name})
	client.AssertDatabaseMissing("categories", db.Values{"name": "Roofing"})
	client.AssertDatabaseHas("users", db.Values{"id": blocked.ID, "suspended_at": nil})
	client.AssertDatabaseEmpty("staff_notes")

	for _, route := range routes {
		with := roleAdmin(client, route.permission)
		if status := send(actingAdmin(client, &with).WithoutRedirects(), route.method, route.path); status == http.StatusForbidden {
			t.Errorf("%s %s with %s = 403", route.method, route.path, route.permission)
		}
	}
}
