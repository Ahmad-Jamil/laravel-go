package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addEmailCodeToAdminsTable keeps the one-time code emailed at login and for critical actions. Only its hash is stored.
func addEmailCodeToAdminsTable(ctx context.Context) error {
	return schema.Alter(ctx, "admins", func(table *schema.Blueprint) {
		table.String("email_code_hash").Length(64).Nullable() // SHA-256 hex of the code; cleared once it is used
		table.Timestamp("email_code_expires_at").Nullable()
	})
}
