package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createNotificationsTable(ctx context.Context) error {
	return schema.Create(ctx, "notifications", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Enum("type", "appointment.booked", "appointment.rescheduled", "appointment.cancelled")
		table.Enum("audience", "vendor", "customer") // the side of the appointment the user is on
		table.ForeignID("appointment_id").Nullable().Constrained().NullOnDelete()
		table.JSON("data") // facts, not sentences: the page words them in the reader's language
		table.Timestamp("read_at").Nullable()
		table.Timestamps()

		table.Index("user_id", "read_at")
		table.Index("user_id", "created_at")
	})
}
