package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// dropTwoFactorFromAdminsTable removes the authenticator app columns: admins confirm with a code sent by email.
func dropTwoFactorFromAdminsTable(ctx context.Context) error {
	return schema.Alter(ctx, "admins", func(table *schema.Blueprint) {
		table.DropColumn("two_factor_secret", "two_factor_recovery_codes", "two_factor_confirmed_at")
	})
}
