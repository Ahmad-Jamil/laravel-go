package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addOutcomesToAppointmentsTable(ctx context.Context) error {
	err := schema.Alter(ctx, "appointments", func(table *schema.Blueprint) {
		table.Enum("status", "booked", "cancelled", "completed", "no_show").Default("booked").Change()
		table.Timestamp("closed_at").Nullable() // when the vendor recorded the outcome
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "notifications", func(table *schema.Blueprint) {
		table.Enum("type", "appointment.booked", "appointment.rescheduled", "appointment.cancelled", "appointment.completed", "appointment.no_show").Change()
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Timestamp("blocked_at").Nullable() // set after repeated no-shows; a blocked user cannot log in
	})
}
