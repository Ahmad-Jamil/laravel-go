package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createAuditLogsTable adds the append-only record of who did what; rows outlive the people and records they point to.
func createAuditLogsTable(ctx context.Context) error {
	return schema.Create(ctx, "audit_logs", func(table *schema.Blueprint) {
		table.ID()
		table.Timestamp("created_at").Precision(6)
		table.Enum("actor_type", "admin", "user", "system", "cli")
		table.BigInteger("actor_id").Unsigned().Nullable() // an admin or a user, so no foreign key
		table.String("action").Length(64)
		table.String("subject_type").Length(32).Nullable()
		table.BigInteger("subject_id").Unsigned().Nullable()
		table.ForeignID("country_id").Nullable().References("countries").NullOnDelete()
		table.Text("reason").Nullable()
		table.JSON("changes").Nullable()
		table.IPAddress("ip").Nullable()
		table.String("user_agent").Length(512).Nullable()
		table.String("request_id").Length(64).Nullable()

		table.Index("subject_type", "subject_id", "created_at")
		table.Index("actor_type", "actor_id", "created_at")
		table.Index("action", "created_at")
		table.Index("created_at")
	})
}
