package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createAdminsTable adds the platform's staff, kept apart from customers and vendors.
func createAdminsTable(ctx context.Context) error {
	return schema.Create(ctx, "admins", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("email").Unique()
		table.String("password").Nullable() // empty until the invitation is accepted
		table.ForeignID("country_id").References("countries").RestrictOnDelete()
		table.Text("two_factor_secret").Nullable()
		table.Text("two_factor_recovery_codes").Nullable()
		table.Timestamp("two_factor_confirmed_at").Nullable()
		table.ForeignID("invited_by").Nullable().References("admins").NullOnDelete()
		table.String("invitation_token_hash").Length(64).Nullable().Unique()
		table.Timestamp("invitation_expires_at").Nullable()
		table.Timestamp("last_login_at").Nullable()
		table.IPAddress("last_login_ip").Nullable()
		table.SmallInteger("failed_logins").Unsigned().Default(0)
		table.Timestamp("locked_until").Nullable()
		table.Timestamp("deactivated_at").Nullable() // admins are deactivated, never deleted
		table.Timestamps()

		table.Index("deactivated_at")
	})
}
