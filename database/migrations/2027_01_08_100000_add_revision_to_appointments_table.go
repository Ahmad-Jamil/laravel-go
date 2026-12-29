package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addRevisionToAppointmentsTable counts how many times an appointment was moved. Calendars read it as the
// SEQUENCE of the event, so they replace the old time with the new one instead of keeping it.
func addRevisionToAppointmentsTable(ctx context.Context) error {
	return schema.Alter(ctx, "appointments", func(table *schema.Blueprint) {
		table.Integer("revision").Default(0)
	})
}
