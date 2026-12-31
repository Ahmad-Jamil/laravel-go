package models

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

type Role struct {
	ID           int64     `json:"id"`
	Name         string    `json:"name"`
	Description  *string   `json:"description"`
	IsSuperAdmin *bool     `json:"is_super_admin"`
	CreatedBy    *int64    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// SuperAdminRole is the built-in role that holds every permission.
func SuperAdminRole(ctx context.Context) (Role, error) {
	return model.Query[Role]().WhereEq("is_super_admin", true).First(ctx)
}

// AssignRole gives the admin the role.
func AssignRole(ctx context.Context, adminID, roleID int64, assignedBy *int64) error {
	return db.Table("admin_roles").Insert(ctx, db.Values{
		"admin_id":    adminID,
		"role_id":     roleID,
		"assigned_by": assignedBy,
		"assigned_at": date.Now(ctx),
	})
}

// RolePermissions are the permission names stored for the role, including names the code no longer knows.
func RolePermissions(ctx context.Context, roleID int64) ([]string, error) {
	rows, err := db.Table("role_permissions").WhereEq("role_id", roleID).OrderBy("permission").Get[struct {
		Permission string `db:"permission"`
	}](ctx)
	if err != nil {
		return nil, err
	}

	names := make([]string, len(rows))
	for i, row := range rows {
		names[i] = row.Permission
	}

	return names, nil
}

// AdminsWithRole counts the admins the role is given to.
func AdminsWithRole(ctx context.Context, roleID int64) (int, error) {
	count, err := db.Table("admin_roles").WhereEq("role_id", roleID).Count(ctx)

	return int(count), err
}
