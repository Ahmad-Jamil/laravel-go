package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addSessionsRevokedAtToAdminsTable lets one column end every session an admin has open.
func addSessionsRevokedAtToAdminsTable(ctx context.Context) error {
	return schema.Alter(ctx, "admins", func(table *schema.Blueprint) {
		table.Timestamp("sessions_revoked_at").Nullable() // sessions that logged in before this time are refused
	})
}
