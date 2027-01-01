package actions

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
)

type RoleInput struct {
	Name        string
	Description string
	Permissions []models.Permission
}

// ErrCannotGrant means the editor tried to give a permission they may not give.
type ErrCannotGrant struct {
	Permission     models.Permission
	SuperAdminOnly bool
}

func (e ErrCannotGrant) Error() string {
	if e.SuperAdminOnly {
		return fmt.Sprintf("Only a super admin can give this permission: %s.", e.Permission)
	}

	return fmt.Sprintf("You cannot give a permission you do not have: %s.", e.Permission)
}

var ErrSuperAdminRole = errors.New("the Super admin role cannot be changed")

// ErrRoleInUse means the role is still given to admins.
type ErrRoleInUse struct{ Admins int }

func (e ErrRoleInUse) Error() string {
	return fmt.Sprintf("This role is still given to %d admins. Remove it from them first.", e.Admins)
}

var ErrRoleChanged = errors.New("This role changed while you were editing it. Reload and try again.")

// CreateRole makes a role whose permissions the granter may all give.
func CreateRole(ctx context.Context, granter models.PermissionSet, input RoleInput, by models.AdminActor, reason string) (models.Role, error) {
	input = cleanRoleInput(input)
	if err := checkGrantable(granter, input.Permissions); err != nil {
		return models.Role{}, err
	}

	role := models.Role{Name: input.Name, Description: nullable(input.Description), CreatedBy: &by.AdminID}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &role); err != nil {
			return roleNameError(ctx, err)
		}
		if err := addRolePermissions(ctx, role.ID, input.Permissions); err != nil {
			return err
		}

		err := by.Audit(ctx, models.AuditEntry{
			Action:      "role.created",
			SubjectType: "role",
			SubjectID:   &role.ID,
			Reason:      nullable(reason),
			Changes:     map[string]any{"permissions": permissionNames(input.Permissions)},
		})
		if err != nil {
			return err
		}

		return notifyRoleCreated(ctx, role, by.AdminID, reason)
	})

	return role, err
}

// notifyRoleCreated tells the other super admins, inside the role's transaction, that a role was created.
func notifyRoleCreated(ctx context.Context, role models.Role, creatorID int64, reason string) error {
	creator, err := model.Find[models.Admin](ctx, creatorID)
	if err != nil {
		return err
	}

	return NotifySuperAdmins(ctx, creatorID, AdminNotice{
		Type:  models.AdminNotificationRoleCreated,
		Title: lang.Get(ctx, "New role: :name", "name", role.Name),
		Body:  lang.Get(ctx, ":admin created the role :name. Reason: :reason", "admin", creator.Name, "name", role.Name, "reason", reason),
		URL:   fmt.Sprintf("/admin/roles/%d/edit", role.ID),
		Data:  map[string]any{"role_id": role.ID},
	})
}

// UpdateRole saves the role if nobody changed it since the editor loaded it at seen. Only the permissions
// the input adds are checked against the granter; kept and removed ones are not.
func UpdateRole(ctx context.Context, role *models.Role, granter models.PermissionSet, input RoleInput, seen time.Time, by models.AdminActor, reason string) error {
	if isSuperAdminRole(role) {
		return ErrSuperAdminRole
	}

	input = cleanRoleInput(input)
	previousName, previousDescription := role.Name, description(role.Description)

	return db.Transaction(ctx, func(ctx context.Context) error {
		changed, err := model.Query[models.Role]().WhereEq("id", role.ID).WhereEq("updated_at", seen).
			Update(ctx, db.Values{"name": input.Name, "description": nullable(input.Description)})
		if err != nil {
			return roleNameError(ctx, err)
		}
		if changed == 0 {
			return ErrRoleChanged
		}

		stored, err := models.RolePermissions(ctx, role.ID)
		if err != nil {
			return err
		}

		wanted := permissionNames(input.Permissions)
		added := difference(wanted, stored)
		removed := difference(stored, wanted)

		for _, name := range added {
			if err := checkGrantable(granter, []models.Permission{models.Permission(name)}); err != nil {
				return err
			}
		}
		if err := addRolePermissions(ctx, role.ID, permissionsOf(added)); err != nil {
			return err
		}
		if len(removed) > 0 {
			if _, err := db.Table("role_permissions").WhereEq("role_id", role.ID).WhereIn("permission", removed).Delete(ctx); err != nil {
				return err
			}
		}

		if err := model.Refresh(ctx, role); err != nil {
			return err
		}

		changes := map[string]any{}
		if previousName != input.Name {
			changes["name"] = []string{previousName, input.Name}
		}
		if previousDescription != input.Description {
			changes["description"] = []string{previousDescription, input.Description}
		}
		if len(changes) > 0 {
			err := by.Audit(ctx, models.AuditEntry{Action: "role.updated", SubjectType: "role", SubjectID: &role.ID, Reason: nullable(reason), Changes: changes})
			if err != nil {
				return err
			}
		}
		if len(added) > 0 || len(removed) > 0 {
			return by.Audit(ctx, models.AuditEntry{
				Action:      "role.permissions_changed",
				SubjectType: "role",
				SubjectID:   &role.ID,
				Reason:      nullable(reason),
				Changes:     map[string]any{"added": nonNil(added), "removed": nonNil(removed)},
			})
		}

		return nil
	})
}

// DeleteRole removes a role nobody holds.
func DeleteRole(ctx context.Context, role *models.Role, by models.AdminActor, reason string) error {
	if isSuperAdminRole(role) {
		return ErrSuperAdminRole
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		admins, err := models.AdminsWithRole(ctx, role.ID)
		if err != nil {
			return err
		}
		if admins > 0 {
			return ErrRoleInUse{Admins: admins}
		}

		stored, err := models.RolePermissions(ctx, role.ID)
		if err != nil {
			return err
		}
		if err := model.Delete(ctx, role); err != nil {
			return err
		}

		return by.Audit(ctx, models.AuditEntry{
			Action:      "role.deleted",
			SubjectType: "role",
			SubjectID:   &role.ID,
			Reason:      nullable(reason),
			Changes:     map[string]any{"name": role.Name, "permissions": stored},
		})
	})
}

func isSuperAdminRole(role *models.Role) bool {
	return role.IsSuperAdmin != nil && *role.IsSuperAdmin
}

func cleanRoleInput(input RoleInput) RoleInput {
	input.Name = strings.TrimSpace(input.Name)
	input.Description = strings.TrimSpace(input.Description)
	input.Permissions = slices.Compact(slices.Sorted(slices.Values(input.Permissions)))

	return input
}

func checkGrantable(granter models.PermissionSet, permissions []models.Permission) error {
	for _, p := range permissions {
		if !granter.CanGrant(p) {
			return ErrCannotGrant{Permission: p, SuperAdminOnly: slices.Contains(models.SuperAdminOnly, p)}
		}
	}

	return nil
}

func roleNameError(ctx context.Context, err error) error {
	if !db.IsUniqueViolation(err) {
		return err
	}

	var invalid validation.Errors
	invalid.Add("name", lang.Get(ctx, "A role with this name already exists."))

	return &web.InputError{Fields: invalid}
}

func addRolePermissions(ctx context.Context, roleID int64, permissions []models.Permission) error {
	for _, p := range permissions {
		if err := db.Table("role_permissions").Insert(ctx, db.Values{"role_id": roleID, "permission": string(p)}); err != nil {
			return err
		}
	}

	return nil
}

func nullable(s string) *string {
	if s == "" {
		return nil
	}

	return &s
}

func description(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}

func permissionNames(permissions []models.Permission) []string {
	names := make([]string, len(permissions))
	for i, p := range permissions {
		names[i] = string(p)
	}

	return names
}

func permissionsOf(names []string) []models.Permission {
	permissions := make([]models.Permission, len(names))
	for i, name := range names {
		permissions[i] = models.Permission(name)
	}

	return permissions
}

// difference are the names in a that b lacks.
func difference(a, b []string) []string {
	var only []string
	for _, name := range a {
		if !slices.Contains(b, name) {
			only = append(only, name)
		}
	}

	return only
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}

	return s
}
