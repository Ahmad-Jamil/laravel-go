package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUserLastLoginTable(ctx context.Context) error {
	return schema.Create(ctx, "user_last_login", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Timestamp("last_login_at")
		table.String("login_platform") // web or mobile
		table.String("ip_address").Nullable()
		table.Text("user_agent").Nullable()
		table.Timestamps()
		table.Index("user_id", "last_login_at")
	})
}
