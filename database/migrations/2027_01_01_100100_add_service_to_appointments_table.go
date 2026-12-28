package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addServiceToAppointmentsTable records which service an appointment is for. The name and price are copied, so
// changing or deleting the service later does not rewrite what the customer booked.
func addServiceToAppointmentsTable(ctx context.Context) error {
	return schema.Alter(ctx, "appointments", func(table *schema.Blueprint) {
		table.ForeignID("service_id").Nullable().References("vendor_services").NullOnDelete()
		table.String("service_name").Nullable()
		table.Integer("price_cents").Nullable()
	})
}
