package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createAdminNotificationsTable keeps the platform notifications shown in an admin's bell. They are never emailed.
func createAdminNotificationsTable(ctx context.Context) error {
	return schema.Create(ctx, "admin_notifications", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("admin_id").References("admins").CascadeOnDelete()
		table.String("type").Length(64)
		table.String("title")
		table.Text("body").Nullable()
		table.JSON("data").Nullable()
		table.String("url").Nullable() // an /admin/ path only
		table.Timestamp("read_at").Nullable()
		table.Timestamps()

		table.Index("admin_id", "read_at", "id")
	})
}
