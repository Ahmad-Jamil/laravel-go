package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAppointmentsTable(ctx context.Context) error {
	return schema.Create(ctx, "appointments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("vendor_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Timestamp("starts_at")
		table.Timestamp("ends_at")
		table.Enum("status", "booked", "cancelled").Default("booked")
		table.Enum("cancelled_by", "user", "vendor").Nullable()
		table.Text("note").Nullable()
		table.Timestamp("booked_starts_at").Nullable() // null once cancelled, so the slot can be booked again
		table.Timestamps()

		table.Unique("vendor_id", "booked_starts_at")
		table.Index("user_id", "starts_at")
	})
}
