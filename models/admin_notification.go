package models

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

const AdminNotificationRoleCreated = "role.created"

// AdminNotification tells an admin that something happened on the platform. It is shown in the admin's bell only.
type AdminNotification struct {
	model.Model

	ID        int64                    `json:"id"`
	AdminID   int64                    `json:"admin_id"`
	Type      string                   `json:"type"`
	Title     string                   `json:"title"`
	Body      *string                  `json:"body"`
	Data      *db.JSON[map[string]any] `json:"data"`
	URL       *string                  `json:"url" db:"url"`
	ReadAt    *time.Time               `json:"read_at"`
	CreatedAt time.Time                `json:"created_at"`
	UpdatedAt time.Time                `json:"updated_at"`
}

// AdminNotificationItem is an admin notification as the pages show it.
type AdminNotificationItem struct {
	ID        int64     `json:"id"`
	Type      string    `json:"type"`
	Title     string    `json:"title"`
	Body      *string   `json:"body"`
	URL       *string   `json:"url"`
	Read      bool      `json:"read"`
	CreatedAt time.Time `json:"created_at"`
}

func (n AdminNotification) Item() AdminNotificationItem {
	return AdminNotificationItem{ID: n.ID, Type: n.Type, Title: n.Title, Body: n.Body, URL: n.URL, Read: n.ReadAt != nil, CreatedAt: n.CreatedAt.UTC()}
}

// UnreadAdminNotificationCount is how many notifications the admin has not read.
func UnreadAdminNotificationCount(ctx context.Context, adminID int64) (int, error) {
	return model.Query[AdminNotification]().WhereEq("admin_id", adminID).WhereNull("read_at").Count(ctx)
}

// LatestAdminNotifications are the admin's newest notifications, newest first.
func LatestAdminNotifications(ctx context.Context, adminID int64, limit int) ([]AdminNotification, error) {
	return model.Query[AdminNotification]().
		WhereEq("admin_id", adminID).
		OrderByDesc("created_at").
		OrderByDesc("id").
		Limit(limit).
		Get(ctx)
}

// ActiveSuperAdminIDs are the admins who can sign in and hold the super admin role now.
func ActiveSuperAdminIDs(ctx context.Context) ([]int64, error) {
	rows, err := db.Table("admins").
		Join("admin_roles", "admin_roles.admin_id", "=", "admins.id").
		Join("roles", "roles.id", "=", "admin_roles.role_id").
		WhereEq("roles.is_super_admin", true).
		WhereNull("admins.deactivated_at").
		WhereNotNull("admins.password").
		WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereNull("admin_roles.expires_at").OrWhereGt("admin_roles.expires_at", date.Now(ctx))
		}).
		Select("admins.id").
		Distinct().
		Get[struct {
		ID int64 `db:"id"`
	}](ctx)
	if err != nil {
		return nil, err
	}

	ids := make([]int64, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
	}

	return ids, nil
}
