package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addNextFreeSlotToVendorsTable keeps each vendor's next free time, so a search for vendors who are free today
// reads a column and does not work out the slots of every vendor.
func addNextFreeSlotToVendorsTable(ctx context.Context) error {
	return schema.Alter(ctx, "vendors", func(table *schema.Blueprint) {
		table.Timestamp("next_free_at").Nullable()
		table.String("next_free_on").Length(10).Nullable() // the vendor's local date of next_free_at
		table.Timestamp("availability_checked_at").Nullable()

		table.Index("next_free_on")
	})
}
