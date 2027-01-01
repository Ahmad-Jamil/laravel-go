package roles

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/admin"
	"app/models"
)

type indexRole struct {
	models.Role
	PermissionsCount   int      `json:"permissions_count"`
	AdminsCount        int      `json:"admins_count"`
	UnknownPermissions []string `json:"unknown_permissions"`
}

// GET /admin/roles
func Index(r *web.Request) *web.Response {
	found, err := model.Query[models.Role]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	ids := make([]int64, len(found))
	for i, role := range found {
		ids[i] = role.ID
	}
	stored, err := models.RolePermissionsFor(r, ids)
	if err != nil {
		return web.Fail(err)
	}
	admins, err := models.AdminsWithRoles(r, ids)
	if err != nil {
		return web.Fail(err)
	}

	list := make([]indexRole, len(found))
	for i, role := range found {
		known, unknown := splitPermissions(stored[role.ID])
		count := len(known)
		if isSuperAdmin(role) {
			count = len(models.Permissions)
		}
		list[i] = indexRole{Role: role, PermissionsCount: count, AdminsCount: admins[role.ID], UnknownPermissions: unknown}
	}

	return inertia.Render("admin/roles/Index", inertia.Props{"roles": list})
}

// GET /admin/roles/create
func Create(r *web.Request) *web.Response {
	return form(r, nil)
}

// GET /admin/roles/{role}/edit
func Edit(r *web.Request) *web.Response {
	role, err := model.FromRoute[models.Role](r)
	if err != nil {
		return web.Fail(err)
	}

	return form(r, &role)
}

type formRole struct {
	ID                 int64    `json:"id"`
	Name               string   `json:"name"`
	Description        *string  `json:"description"`
	Permissions        []string `json:"permissions"`
	UnknownPermissions []string `json:"unknown_permissions"`
	UpdatedAt          string   `json:"updated_at"`
	IsSuperAdmin       bool     `json:"is_super_admin"`
}

type catalogueEntry struct {
	models.PermissionInfo
	Grantable bool `json:"grantable"`
}

func form(r *web.Request, role *models.Role) *web.Response {
	editor := r.User[models.Admin]().Permissions

	catalogue := make([]catalogueEntry, len(models.Permissions))
	for i, info := range models.Permissions {
		catalogue[i] = catalogueEntry{PermissionInfo: info, Grantable: editor.CanGrant(info.Name)}
	}

	var prop *formRole
	admins := 0
	if role != nil {
		stored, err := models.RolePermissions(r, role.ID)
		if err != nil {
			return web.Fail(err)
		}
		if admins, err = models.AdminsWithRole(r, role.ID); err != nil {
			return web.Fail(err)
		}

		known, unknown := splitPermissions(stored)
		prop = &formRole{
			ID:                 role.ID,
			Name:               role.Name,
			Description:        role.Description,
			Permissions:        known,
			UnknownPermissions: unknown,
			UpdatedAt:          role.UpdatedAt.Format(time.RFC3339Nano),
			IsSuperAdmin:       isSuperAdmin(*role),
		}
	}

	return inertia.Render("admin/roles/Form", inertia.Props{
		"role":         prop,
		"catalogue":    catalogue,
		"admins_count": admins,
		"can_manage":   editor.Has(models.RolesManage) && (role == nil || !isSuperAdmin(*role)),
	})
}

// RoleForm is the create and edit form.
type RoleForm struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Permissions []string `json:"permissions"`
	UpdatedAt   string   `json:"updated_at"`
}

func (f *RoleForm) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Min(3), rule.Max(100)),
		rule.Field(&f.Description, rule.Max(500)),
		rule.Field(&f.Permissions, rule.Required, rule.Min(1), rule.Each(rule.Distinct)),
	), nil
}

// permissions turns the posted names into permissions. A name the catalogue no longer has is accepted only
// when the role already holds it, so it can be kept.
func (f RoleForm) permissions(r *web.Request, stored []string) ([]models.Permission, error) {
	permissions := make([]models.Permission, 0, len(f.Permissions))
	for _, name := range f.Permissions {
		if _, known := models.LookupPermission(name); !known && !slices.Contains(stored, name) {
			var invalid validation.Errors
			invalid.Add("permissions", lang.Get(r, "The selected permission does not exist: :permission.", "permission", name))

			return nil, &web.InputError{Fields: invalid}
		}
		permissions = append(permissions, models.Permission(name))
	}

	return permissions, nil
}

// POST /admin/roles
func Store(r *web.Request) *web.Response {
	input, err := r.Validate[RoleForm]()
	if err != nil {
		return web.Fail(err)
	}
	permissions, err := input.permissions(r, nil)
	if err != nil {
		return web.Fail(err)
	}
	reason, err := admin.Reason(r)
	if err != nil {
		return web.Fail(err)
	}

	role, err := actions.CreateRole(r, r.User[models.Admin]().Permissions, actions.RoleInput{
		Name: input.Name, Description: input.Description, Permissions: permissions,
	}, admin.Actor(r), reason)
	if err != nil {
		return fail(r, err)
	}

	return web.RedirectRoute("admin.roles.edit", "role", role.ID).With("status", lang.Get(r, "Role created."))
}

// PUT /admin/roles/{role}
func Update(r *web.Request) *web.Response {
	role, err := model.FromRoute[models.Role](r)
	if err != nil {
		return web.Fail(err)
	}
	if isSuperAdmin(role) {
		return forbidden(r)
	}

	input, err := r.Validate[RoleForm]()
	if err != nil {
		return web.Fail(err)
	}
	seen, err := time.Parse(time.RFC3339Nano, input.UpdatedAt)
	if err != nil {
		return fail(r, actions.ErrRoleChanged)
	}
	stored, err := models.RolePermissions(r, role.ID)
	if err != nil {
		return web.Fail(err)
	}
	permissions, err := input.permissions(r, stored)
	if err != nil {
		return web.Fail(err)
	}
	reason, err := admin.Reason(r)
	if err != nil {
		return web.Fail(err)
	}

	err = actions.UpdateRole(r, &role, r.User[models.Admin]().Permissions, actions.RoleInput{
		Name: input.Name, Description: input.Description, Permissions: permissions,
	}, seen, admin.Actor(r), reason)
	if err != nil {
		return fail(r, err)
	}

	return web.RedirectRoute("admin.roles.edit", "role", role.ID).With("status", lang.Get(r, "Role saved."))
}

// DELETE /admin/roles/{role}
func Destroy(r *web.Request) *web.Response {
	role, err := model.FromRoute[models.Role](r)
	if err != nil {
		return web.Fail(err)
	}
	if isSuperAdmin(role) {
		return forbidden(r)
	}

	reason, err := admin.Reason(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.DeleteRole(r, &role, admin.Actor(r), reason); err != nil {
		return fail(r, err)
	}

	return web.RedirectRoute("admin.roles.index").With("status", lang.Get(r, "Role deleted."))
}

// fail turns the action's refusals into messages the editor can read.
func fail(r *web.Request, err error) *web.Response {
	if grant, ok := errors.AsType[actions.ErrCannotGrant](err); ok {
		message := "You cannot give a permission you do not have: :permission."
		if grant.SuperAdminOnly {
			message = "Only a super admin can give this permission: :permission."
		}

		return web.Invalid("permissions", lang.Get(r, message, "permission", string(grant.Permission)))
	}
	if use, ok := errors.AsType[actions.ErrRoleInUse](err); ok {
		return web.Invalid("role", lang.Get(r, "This role is still given to :count admins. Remove it from them first.", "count", fmt.Sprint(use.Admins)))
	}
	if errors.Is(err, actions.ErrRoleChanged) {
		return web.Invalid("role", lang.Get(r, err.Error()))
	}
	if errors.Is(err, actions.ErrSuperAdminRole) {
		return forbidden(r)
	}

	return web.Fail(err)
}

func forbidden(r *web.Request) *web.Response {
	return web.Abortf(http.StatusForbidden, "%s", lang.Get(r, "You do not have permission to do this."))
}

func isSuperAdmin(role models.Role) bool {
	return role.IsSuperAdmin != nil && *role.IsSuperAdmin
}

// splitPermissions separates the stored names the catalogue knows, in catalogue order, from those it no longer has.
func splitPermissions(stored []string) (known, unknown []string) {
	known, unknown = []string{}, []string{}
	for _, info := range models.Permissions {
		if slices.Contains(stored, string(info.Name)) {
			known = append(known, string(info.Name))
		}
	}
	for _, name := range stored {
		if _, ok := models.LookupPermission(name); !ok {
			unknown = append(unknown, name)
		}
	}

	return known, unknown
}
