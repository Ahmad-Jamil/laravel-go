package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addRemindersToAppointmentsTable(ctx context.Context) error {
	return schema.Alter(ctx, "appointments", func(table *schema.Blueprint) {
		table.SmallInteger("reminder_minutes").Unsigned().Nullable() // how long before the start the customer wants an email, if at all
		table.Timestamp("reminded_at").Nullable()                    // set once the reminder is sent, or when there is nothing left to send

		table.Index("status", "reminded_at", "starts_at")
	})
}
