package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// dropIsAdminFromUsersTable removes the flag: platform admins now live in the admins table.
func dropIsAdminFromUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.DropColumn("is_admin")
	})
}
