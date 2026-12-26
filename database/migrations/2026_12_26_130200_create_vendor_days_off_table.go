package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createVendorDaysOffTable(ctx context.Context) error {
	return schema.Create(ctx, "vendor_days_off", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("vendor_id").Constrained().CascadeOnDelete()
		table.String("date").Length(10) // local date, YYYY-MM-DD
		table.String("reason").Nullable()
		table.Timestamps()

		table.Unique("vendor_id", "date")
	})
}
