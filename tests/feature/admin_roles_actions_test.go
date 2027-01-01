package feature_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/actions"
	"app/models"
	"app/tests"
)

func permissionsOf(t *testing.T, client *laraveltest.Client, who models.Admin) models.PermissionSet {
	t.Helper()

	set, err := models.LoadPermissions(client.Context(), who.ID)
	if err != nil {
		t.Fatal(err)
	}

	return set
}

func actorOf(who models.Admin) models.AdminActor {
	return models.AdminActor{AdminID: who.ID, IP: "127.0.0.1", UserAgent: "test"}
}

func auditChanges(t *testing.T, client *laraveltest.Client, action string) string {
	t.Helper()

	entry, err := db.Table("audit_logs").WhereEq("action", action).OrderByDesc("id").First[struct {
		Changes string `db:"changes"`
	}](client.Context())
	if err != nil {
		t.Fatalf("audit %s: %v", action, err)
	}

	var changes map[string]any
	if err := json.Unmarshal([]byte(entry.Changes), &changes); err != nil {
		t.Fatal(err)
	}

	return fmt.Sprint(changes)
}

func TestARoleCanOnlyHoldPermissionsTheCreatorCanGrant(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	editor := roleAdmin(client, models.RolesManage, models.VendorsView)
	granter := permissionsOf(t, client, editor)

	role, err := actions.CreateRole(ctx, granter, actions.RoleInput{Name: "Viewer", Permissions: []models.Permission{models.VendorsView}}, actorOf(editor), "")
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("role_permissions", db.Values{"role_id": role.ID, "permission": "vendors.view"})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "role.created", "actor_id": editor.ID, "subject_id": role.ID})

	_, err = actions.CreateRole(ctx, granter, actions.RoleInput{Name: "Disabler", Permissions: []models.Permission{models.VendorsDisable}}, actorOf(editor), "")
	if got, ok := errors.AsType[actions.ErrCannotGrant](err); !ok || got.Permission != models.VendorsDisable || got.SuperAdminOnly {
		t.Fatalf("err = %v", err)
	}

	_, err = actions.CreateRole(ctx, granter, actions.RoleInput{Name: "Editor", Permissions: []models.Permission{models.AdminsEdit}}, actorOf(editor), "")
	if got, ok := errors.AsType[actions.ErrCannotGrant](err); !ok || got.Permission != models.AdminsEdit || !got.SuperAdminOnly {
		t.Fatalf("err = %v", err)
	}
	client.AssertDatabaseMissing("roles", db.Values{"name": "Editor"})

	boss := admin(client)
	if _, err := actions.CreateRole(ctx, permissionsOf(t, client, boss), actions.RoleInput{Name: "Editor", Permissions: []models.Permission{models.AdminsEdit}}, actorOf(boss), ""); err != nil {
		t.Fatal(err)
	}
}

func TestEditingChecksOnlyAddedPermissions(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	boss := admin(client)
	role, err := actions.CreateRole(ctx, permissionsOf(t, client, boss), actions.RoleInput{
		Name: "Mixed", Permissions: []models.Permission{models.AdminsEdit, models.VendorsView},
	}, actorOf(boss), "")
	if err != nil {
		t.Fatal(err)
	}

	editor := roleAdmin(client, models.RolesManage, models.VendorsView, models.AnalyticsView)
	client.Travel(time.Minute)
	input := actions.RoleInput{Name: "Mixed", Permissions: []models.Permission{models.AdminsEdit, models.AnalyticsView}}
	if err := actions.UpdateRole(ctx, &role, permissionsOf(t, client, editor), input, role.UpdatedAt, actorOf(editor), ""); err != nil {
		t.Fatal(err)
	}

	stored, _ := models.RolePermissions(ctx, role.ID)
	if !slices.Equal(stored, []string{"admins.edit", "analytics.view"}) {
		t.Fatalf("stored = %v", stored)
	}
	if got := auditChanges(t, client, "role.permissions_changed"); got != "map[added:[analytics.view] removed:[vendors.view]]" {
		t.Fatalf("changes = %s", got)
	}

	// Adding a permission the editor cannot give is still refused.
	client.Travel(time.Minute)
	input.Permissions = append(input.Permissions, models.VendorsDisable)
	err = actions.UpdateRole(ctx, &role, permissionsOf(t, client, editor), input, role.UpdatedAt, actorOf(editor), "")
	if _, ok := errors.AsType[actions.ErrCannotGrant](err); !ok {
		t.Fatalf("err = %v", err)
	}

	// A rename is audited on its own.
	client.Travel(time.Minute)
	input = actions.RoleInput{Name: "Renamed", Permissions: []models.Permission{models.AdminsEdit, models.AnalyticsView}}
	if err := actions.UpdateRole(ctx, &role, permissionsOf(t, client, editor), input, role.UpdatedAt, actorOf(editor), ""); err != nil {
		t.Fatal(err)
	}
	if got := auditChanges(t, client, "role.updated"); got != "map[name:[Mixed Renamed]]" {
		t.Fatalf("changes = %s", got)
	}
}

func TestTheSuperAdminRoleNeverChanges(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	boss := admin(client)
	granter := permissionsOf(t, client, boss)
	role, err := models.SuperAdminRole(ctx)
	if err != nil {
		t.Fatal(err)
	}

	input := actions.RoleInput{Name: "Hacked", Permissions: []models.Permission{models.VendorsView}}
	if err := actions.UpdateRole(ctx, &role, granter, input, role.UpdatedAt, actorOf(boss), ""); !errors.Is(err, actions.ErrSuperAdminRole) {
		t.Fatalf("update err = %v", err)
	}
	if err := actions.DeleteRole(ctx, &role, actorOf(boss), "no"); !errors.Is(err, actions.ErrSuperAdminRole) {
		t.Fatalf("delete err = %v", err)
	}
	client.AssertDatabaseHas("roles", db.Values{"id": role.ID, "name": "Super admin"})
}

func TestAnAssignedRoleIsNotDeleted(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	boss := admin(client)
	granter := permissionsOf(t, client, boss)

	used, err := actions.CreateRole(ctx, granter, actions.RoleInput{Name: "Used", Permissions: []models.Permission{models.VendorsView}}, actorOf(boss), "")
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := models.AssignRole(ctx, roleAdmin(client).ID, used.ID, nil); err != nil {
			t.Fatal(err)
		}
	}

	err = actions.DeleteRole(ctx, &used, actorOf(boss), "cleanup of unused roles")
	if got, ok := errors.AsType[actions.ErrRoleInUse](err); !ok || got.Admins != 2 {
		t.Fatalf("err = %v", err)
	}
	client.AssertDatabaseHas("roles", db.Values{"id": used.ID})

	free, err := actions.CreateRole(ctx, granter, actions.RoleInput{Name: "Free", Permissions: []models.Permission{models.VendorsView}}, actorOf(boss), "")
	if err != nil {
		t.Fatal(err)
	}
	if err := actions.DeleteRole(ctx, &free, actorOf(boss), "cleanup of unused roles"); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseMissing("roles", db.Values{"id": free.ID})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "role.deleted", "subject_id": free.ID, "reason": "cleanup of unused roles"})
}

func TestAStaleEditIsRefused(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	boss := admin(client)
	granter := permissionsOf(t, client, boss)
	role, err := actions.CreateRole(ctx, granter, actions.RoleInput{Name: "Shared", Permissions: []models.Permission{models.VendorsView}}, actorOf(boss), "")
	if err != nil {
		t.Fatal(err)
	}

	seen := role.UpdatedAt
	first := role
	second := role
	client.Travel(time.Minute)
	if err := actions.UpdateRole(ctx, &first, granter, actions.RoleInput{Name: "First", Permissions: []models.Permission{models.VendorsView}}, seen, actorOf(boss), ""); err != nil {
		t.Fatal(err)
	}
	err = actions.UpdateRole(ctx, &second, granter, actions.RoleInput{Name: "Second", Permissions: []models.Permission{models.UsersView}}, seen, actorOf(boss), "")
	if !errors.Is(err, actions.ErrRoleChanged) {
		t.Fatalf("err = %v", err)
	}
	client.AssertDatabaseHas("roles", db.Values{"id": role.ID, "name": "First"})
	client.AssertDatabaseMissing("role_permissions", db.Values{"role_id": role.ID, "permission": "users.view"})
}

func TestARoleNameIsUnique(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	boss := admin(client)
	granter := permissionsOf(t, client, boss)
	input := actions.RoleInput{Name: "Analyst", Permissions: []models.Permission{models.AnalyticsView}}

	if _, err := actions.CreateRole(ctx, granter, input, actorOf(boss), ""); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.CreateRole(ctx, granter, input, actorOf(boss), ""); err == nil {
		t.Fatal("duplicate name was accepted")
	}
}

func notificationCount(t *testing.T, client *laraveltest.Client, adminID int64) int {
	t.Helper()

	count, err := db.Table("admin_notifications").WhereEq("admin_id", adminID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return count
}

func TestCreatingARoleNotifiesTheOtherActiveSuperAdminsOnly(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	creator, peer := admin(client), admin(client)
	gone := admin(client)
	if _, err := db.Table("admins").WhereEq("id", gone.ID).Update(ctx, db.Values{"deactivated_at": client.Now()}); err != nil {
		t.Fatal(err)
	}
	staff := roleAdmin(client, models.RolesManage, models.VendorsView)

	role, err := actions.CreateRole(ctx, permissionsOf(t, client, creator), actions.RoleInput{Name: "Viewer", Permissions: []models.Permission{models.VendorsView}}, actorOf(creator), "Needed for the new team")
	if err != nil {
		t.Fatal(err)
	}

	link := fmt.Sprintf("/admin/roles/%d/edit", role.ID)
	client.AssertDatabaseHas("admin_notifications", db.Values{"admin_id": peer.ID, "type": "role.created", "title": "New role: Viewer", "url": link})
	if n := notificationCount(t, client, peer.ID); n != 1 {
		t.Errorf("peer notifications = %d, want 1", n)
	}
	for name, id := range map[string]int64{"creator": creator.ID, "deactivated": gone.ID, "non-super": staff.ID} {
		if n := notificationCount(t, client, id); n != 0 {
			t.Errorf("%s notifications = %d, want 0", name, n)
		}
	}

	entry, err := db.Table("admin_notifications").WhereEq("admin_id", peer.ID).First[struct {
		Body string `db:"body"`
	}](ctx)
	if err != nil || !strings.Contains(entry.Body, "Needed for the new team") || !strings.Contains(entry.Body, creator.Name) {
		t.Errorf("body = %q, %v, want the creator and the reason", entry.Body, err)
	}
}

func TestAFailedRoleCreateNotifiesNobody(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	creator, peer := admin(client), admin(client)
	granter := permissionsOf(t, client, creator)

	input := actions.RoleInput{Name: "Twice", Permissions: []models.Permission{models.VendorsView}}
	if _, err := actions.CreateRole(ctx, granter, input, actorOf(creator), "First time around"); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.CreateRole(ctx, granter, input, actorOf(creator), "Second time around"); err == nil {
		t.Fatal("a duplicate name was accepted")
	}
	if _, err := actions.CreateRole(ctx, permissionsOf(t, client, roleAdmin(client, models.RolesManage)), actions.RoleInput{Name: "Bad", Permissions: []models.Permission{models.AdminsEdit}}, actorOf(creator), "Not allowed"); err == nil {
		t.Fatal("an ungrantable permission was accepted")
	}

	if n := notificationCount(t, client, peer.ID); n != 1 {
		t.Errorf("peer notifications = %d, want only the one for the role that was stored", n)
	}
}

func TestUpdatingAndDeletingARoleNotifiesNobody(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	creator, peer := admin(client), admin(client)
	granter := permissionsOf(t, client, creator)

	role, err := actions.CreateRole(ctx, granter, actions.RoleInput{Name: "Short lived", Permissions: []models.Permission{models.VendorsView}}, actorOf(creator), "Temporary role")
	if err != nil {
		t.Fatal(err)
	}
	if err := actions.DeleteRole(ctx, &role, actorOf(creator), "Not needed any more"); err != nil {
		t.Fatal(err)
	}

	if n := notificationCount(t, client, peer.ID); n != 1 {
		t.Errorf("peer notifications = %d, want only the creation notice", n)
	}
}
