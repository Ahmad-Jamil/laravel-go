package models

import (
	"context"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

type Permission string

const (
	AnalyticsView          Permission = "analytics.view"
	UsersView              Permission = "users.view"
	UsersUnblock           Permission = "users.unblock"
	UsersViewContact       Permission = "users.view_contact"
	UsersSendReminder      Permission = "users.send_reminder"
	UsersSuspend           Permission = "users.suspend"
	UsersSendPasswordReset Permission = "users.send_password_reset"
	UsersLogoutEverywhere  Permission = "users.logout_everywhere"
	AppointmentsView       Permission = "appointments.view"
	VendorsView            Permission = "vendors.view"
	VendorsEnable          Permission = "vendors.enable"
	VendorsDisable         Permission = "vendors.disable"
	VendorsSendReminder    Permission = "vendors.send_reminder"
	ReviewsView            Permission = "reviews.view"
	ReviewsModerate        Permission = "reviews.moderate"
	CategoriesView         Permission = "categories.view"
	CategoriesManage       Permission = "categories.manage"
	CountriesManage        Permission = "countries.manage"
	AdminsView             Permission = "admins.view"
	AdminsInvite           Permission = "admins.invite"
	AdminsEdit             Permission = "admins.edit"
	AdminsDeactivate       Permission = "admins.deactivate"
	RolesView              Permission = "roles.view"
	RolesManage            Permission = "roles.manage"
	NotesWrite             Permission = "notes.write"
)

type PermissionLevel string

const (
	LevelView     PermissionLevel = "view"
	LevelChange   PermissionLevel = "change"
	LevelCritical PermissionLevel = "critical"
)

type PermissionInfo struct {
	Name  Permission      `json:"name"`
	Group string          `json:"group"`
	Level PermissionLevel `json:"level"`
}

// Permissions is the catalogue of what admin code checks. Later phases add theirs with their features.
var Permissions = []PermissionInfo{
	{AnalyticsView, "Analytics", LevelView},
	{UsersView, "Users", LevelView},
	{UsersUnblock, "Users", LevelChange},
	{UsersViewContact, "Users", LevelView},
	{UsersSendReminder, "Users", LevelChange},
	{UsersSuspend, "Users", LevelCritical},
	{UsersSendPasswordReset, "Users", LevelChange},
	{UsersLogoutEverywhere, "Users", LevelChange},
	{AppointmentsView, "Appointments", LevelView},
	{VendorsView, "Vendors", LevelView},
	{VendorsEnable, "Vendors", LevelChange},
	{VendorsDisable, "Vendors", LevelCritical},
	{VendorsSendReminder, "Vendors", LevelChange},
	{ReviewsView, "Reviews", LevelView},
	{ReviewsModerate, "Reviews", LevelChange},
	{CategoriesView, "Content", LevelView},
	{CategoriesManage, "Content", LevelChange},
	{CountriesManage, "Content", LevelCritical},
	{NotesWrite, "Notes", LevelChange},
	{AdminsView, "Administration", LevelView},
	{AdminsInvite, "Administration", LevelChange},
	{AdminsEdit, "Administration", LevelCritical},
	{AdminsDeactivate, "Administration", LevelCritical},
	{RolesView, "Administration", LevelView},
	{RolesManage, "Administration", LevelCritical},
}

func LookupPermission(name string) (PermissionInfo, bool) {
	for _, info := range Permissions {
		if string(info.Name) == name {
			return info, true
		}
	}

	return PermissionInfo{}, false
}

// SuperAdminOnly are the permissions only a super admin may grant.
var SuperAdminOnly = []Permission{AdminsEdit, RolesManage}

// PermissionSet is what an admin may do right now.
type PermissionSet struct {
	super bool
	names map[Permission]bool
}

func (s PermissionSet) Has(p Permission) bool {
	return s.super || s.names[p]
}

func (s PermissionSet) IsSuperAdmin() bool { return s.super }

// Names are the permissions in catalogue order; a super admin has every one.
func (s PermissionSet) Names() []Permission {
	names := make([]Permission, 0, len(Permissions))
	for _, info := range Permissions {
		if s.Has(info.Name) {
			names = append(names, info.Name)
		}
	}

	return names
}

// CanGrant reports whether the admin may give p to a role.
func (s PermissionSet) CanGrant(p Permission) bool {
	if s.super {
		return true
	}

	return s.Has(p) && !slices.Contains(SuperAdminOnly, p)
}

type permissionRow struct {
	IsSuperAdmin *bool   `db:"is_super_admin"`
	Permission   *string `db:"permission"`
}

// LoadPermissions is the union of the admin's unexpired roles. Names the code no longer knows are dropped.
func LoadPermissions(ctx context.Context, adminID int64) (PermissionSet, error) {
	now := date.Now(ctx)

	rows, err := db.Table("admin_roles").
		Join("roles", "roles.id", "=", "admin_roles.role_id").
		LeftJoin("role_permissions", "role_permissions.role_id", "=", "roles.id").
		WhereEq("admin_roles.admin_id", adminID).
		WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereNull("admin_roles.expires_at").OrWhereGt("admin_roles.expires_at", now)
		}).
		Select("roles.is_super_admin", "role_permissions.permission").
		Get[permissionRow](ctx)
	if err != nil {
		return PermissionSet{}, err
	}

	set := PermissionSet{names: map[Permission]bool{}}
	for _, row := range rows {
		if row.IsSuperAdmin != nil && *row.IsSuperAdmin {
			set.super = true
		}
		if row.Permission == nil {
			continue
		}
		if info, ok := LookupPermission(*row.Permission); ok {
			set.names[info.Name] = true
		}
	}

	return set, nil
}
