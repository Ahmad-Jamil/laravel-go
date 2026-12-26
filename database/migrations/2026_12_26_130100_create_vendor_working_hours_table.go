package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createVendorWorkingHoursTable(ctx context.Context) error {
	return schema.Create(ctx, "vendor_working_hours", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("vendor_id").Constrained().CascadeOnDelete()
		table.Integer("weekday") // 0 is Sunday
		table.String("opens_at").Length(5)
		table.String("closes_at").Length(5)
		table.Timestamps()

		table.Unique("vendor_id", "weekday")
	})
}
