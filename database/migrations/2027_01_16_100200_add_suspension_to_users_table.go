package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addSuspensionToUsersTable records an admin's suspension of a user: when, by whom and why. The user sees a
// fixed message, never the reason.
func addSuspensionToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Timestamp("suspended_at").Nullable()
		table.ForeignID("suspended_by").Nullable().References("admins").NullOnDelete()
		table.Text("suspended_reason").Nullable()
	})
}
