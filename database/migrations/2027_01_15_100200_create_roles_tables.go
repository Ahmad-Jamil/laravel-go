package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// createRolesTables adds roles, their permissions and who holds them, with the one built-in Super admin role.
func createRolesTables(ctx context.Context) error {
	err := schema.Create(ctx, "roles", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(100).Unique()
		table.Text("description").Nullable()
		table.Boolean("is_super_admin").Nullable().Unique() // true on the built-in role, NULL on the rest, so only one can exist
		table.ForeignID("created_by").Nullable().References("admins").NullOnDelete()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "role_permissions", func(table *schema.Blueprint) {
		table.ForeignID("role_id").Constrained().CascadeOnDelete()
		table.String("permission").Length(64)

		table.Primary("role_id", "permission")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "admin_roles", func(table *schema.Blueprint) {
		table.ForeignID("admin_id").Constrained().CascadeOnDelete()
		table.ForeignID("role_id").Constrained().RestrictOnDelete() // a role still assigned cannot be deleted
		table.ForeignID("assigned_by").Nullable().References("admins").NullOnDelete()
		table.Timestamp("assigned_at")
		table.Timestamp("expires_at").Nullable()

		table.Primary("admin_id", "role_id")
		table.Index("role_id")
	})
	if err != nil {
		return err
	}

	return db.Table("roles").Insert(ctx, db.Values{
		"name":           "Super admin",
		"description":    "Every permission. Cannot be changed or deleted.",
		"is_super_admin": true,
		"created_at":     db.Raw("CURRENT_TIMESTAMP"),
		"updated_at":     db.Raw("CURRENT_TIMESTAMP"),
	})
}
