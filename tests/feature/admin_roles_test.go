package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func catalogueIndex(name models.Permission) int {
	return slices.IndexFunc(models.Permissions, func(info models.PermissionInfo) bool { return info.Name == name })
}

func roleID(t *testing.T, client *laraveltest.Client, name string) int64 {
	t.Helper()

	row, err := db.Table("roles").WhereEq("name", name).First[struct {
		ID int64 `db:"id"`
	}](client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return row.ID
}

func TestTheRolesPages(t *testing.T) {
	client := tests.New(t)
	viewer := roleAdmin(client, models.RolesView)
	existing := giveRole(client, roleAdmin(client).ID, nil, models.VendorsView)
	look := actingAdmin(client, &viewer)

	look.Get("/admin/roles").AssertOK().AssertInertia("admin/roles/Index")
	look.Get("/admin/roles/create").AssertForbidden()
	look.Get(fmt.Sprintf("/admin/roles/%d/edit", existing)).AssertOK().AssertInertia("admin/roles/Form").AssertProp("can_manage", false)
	if status := look.Put(fmt.Sprintf("/admin/roles/%d", existing), url.Values{"name": {"Renamed"}}).Status; status != http.StatusForbidden {
		t.Fatalf("PUT status = %d", status)
	}
	if status := look.Delete(fmt.Sprintf("/admin/roles/%d", existing)).Status; status != http.StatusForbidden {
		t.Fatalf("DELETE status = %d", status)
	}

	manager := roleAdmin(client, models.RolesView, models.RolesManage, models.VendorsView)
	browser := actingAdmin(client, &manager)
	browser.Get("/admin/roles/create").AssertOK().AssertInertia("admin/roles/Form").AssertProp("can_manage", true)

	body := confirmation(t, client, manager)
	body.Set("name", "Support")
	body.Set("description", "Looks at vendors")
	body.Add("permissions[]", "vendors.view")
	browser.Post("/admin/roles", body).AssertRedirect(fmt.Sprintf("/admin/roles/%d/edit", roleID(t, client, "Support")))

	id := roleID(t, client, "Support")
	client.AssertDatabaseHas("role_permissions", db.Values{"role_id": id, "permission": "vendors.view"})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "role.created", "subject_id": id, "actor_id": manager.ID})

	browser.Post("/admin/roles", url.Values{"name": {"x"}, "permissions[]": {"vendors.view"}}).AssertInvalid("name")
	browser.Post("/admin/roles", url.Values{"name": {"No reason"}, "permissions[]": {"vendors.view"}}).AssertInvalid("reason")
	bad := confirmation(t, client, manager)
	bad.Set("name", "Escalator")
	bad.Add("permissions[]", "vendors.disable")
	browser.Post("/admin/roles", bad).AssertInvalid("permissions")
	client.AssertDatabaseMissing("roles", db.Values{"name": "Escalator"})
}

func TestTheEditorMarksWhatCannotBeGranted(t *testing.T) {
	client := tests.New(t)
	editor := roleAdmin(client, models.RolesView, models.RolesManage, models.VendorsView)

	response := actingAdmin(client, &editor).Get("/admin/roles/create").AssertOK()
	for name, grantable := range map[models.Permission]bool{models.AdminsEdit: false, models.VendorsView: true, models.VendorsDisable: false} {
		response.AssertProp(fmt.Sprintf("catalogue.%d.grantable", catalogueIndex(name)), grantable)
	}
}

func TestUnknownPermissionsAreShownAndRemovable(t *testing.T) {
	client := tests.New(t)
	manager := roleAdmin(client, models.RolesView, models.RolesManage, models.VendorsView)
	browser := actingAdmin(client, &manager)
	id := giveRole(client, roleAdmin(client).ID, nil, models.VendorsView)
	if err := db.Table("role_permissions").Insert(client.Context(), db.Values{"role_id": id, "permission": "old.permission"}); err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/admin/roles/%d", id)

	browser.Get(path+"/edit").AssertOK().AssertProp("role.unknown_permissions", []any{"old.permission"})

	role := findRole(t, client, id)
	keep := confirmation(t, client, manager)
	keep.Set("name", "Kept")
	keep.Set("updated_at", role.UpdatedAt.Format("2006-01-02T15:04:05.999999999Z07:00"))
	keep.Add("permissions[]", "vendors.view")
	keep.Add("permissions[]", "old.permission")
	browser.Put(path, keep).AssertRedirect(path + "/edit")
	client.AssertDatabaseHas("role_permissions", db.Values{"role_id": id, "permission": "old.permission"})

	role = findRole(t, client, id)
	drop := confirmation(t, client, manager)
	drop.Set("name", "Kept")
	drop.Set("updated_at", role.UpdatedAt.Format("2006-01-02T15:04:05.999999999Z07:00"))
	drop.Add("permissions[]", "vendors.view")
	browser.Put(path, drop).AssertRedirect(path + "/edit")
	client.AssertDatabaseMissing("role_permissions", db.Values{"role_id": id, "permission": "old.permission"})
}

func TestTheSuperAdminRolePageIsReadOnly(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	browser := actingAdmin(client, &boss)
	super, err := models.SuperAdminRole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/admin/roles/%d", super.ID)

	browser.Get(path+"/edit").AssertOK().AssertProp("role.is_super_admin", true).AssertProp("can_manage", false)
	if status := browser.Put(path, confirmation(t, client, boss)).Status; status != http.StatusForbidden {
		t.Fatalf("PUT status = %d", status)
	}
	if status := browser.Delete(path).Status; status != http.StatusForbidden {
		t.Fatalf("DELETE status = %d", status)
	}
}

func findRole(t *testing.T, client *laraveltest.Client, id int64) models.Role {
	t.Helper()

	role, err := model.Find[models.Role](client.Context(), id)
	if err != nil {
		t.Fatal(err)
	}

	return role
}
