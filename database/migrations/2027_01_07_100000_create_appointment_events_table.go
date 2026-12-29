package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createAppointmentEventsTable keeps what happened to each appointment, who did it and when, so that both
// sides can see how an appointment came to be where it is. A cancelled appointment keeps its history.
func createAppointmentEventsTable(ctx context.Context) error {
	return schema.Create(ctx, "appointment_events", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("appointment_id").Constrained().CascadeOnDelete()
		table.Enum("actor", "user", "vendor", "system", "admin")
		table.String("action").Length(30)
		table.Timestamp("old_starts_at").Nullable()
		table.Timestamp("new_starts_at").Nullable()
		table.Timestamp("created_at")

		table.Index("appointment_id")
	})
}
