package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createAdminDevicesTable keeps the browsers an admin proved with a texted code. Only the hash of each device's
// token is stored.
func createAdminDevicesTable(ctx context.Context) error {
	return schema.Create(ctx, "admin_devices", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("admin_id").References("admins").CascadeOnDelete()
		table.String("token_hash").Length(64).Unique() // SHA-256 hex of the cookie value
		table.String("user_agent").Length(255).Nullable()
		table.IPAddress("ip").Nullable()
		table.Timestamp("last_used_at")
		table.Timestamp("expires_at")
		table.Timestamps()

		table.Index("admin_id")
	})
}
