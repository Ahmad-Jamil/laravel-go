package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createVendorTimeOffTable holds the part-day blocks a vendor cannot be booked, such as a morning
// at the bank. A whole day off stays in vendor_days_off.
func createVendorTimeOffTable(ctx context.Context) error {
	return schema.Create(ctx, "vendor_time_off", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("vendor_id").Constrained().CascadeOnDelete()
		table.String("date").Length(10)      // local date, YYYY-MM-DD
		table.String("from_time").Length(5)  // local wall-clock time, HH:MM
		table.String("until_time").Length(5) // local wall-clock time, HH:MM
		table.String("reason").Nullable()
		table.Timestamps()

		table.Index("vendor_id", "date")
	})
}
