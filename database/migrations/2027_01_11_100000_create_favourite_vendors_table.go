package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createFavouriteVendorsTable holds the vendors a user keeps to come back to.
func createFavouriteVendorsTable(ctx context.Context) error {
	return schema.Create(ctx, "favourite_vendors", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("vendor_id").Constrained().CascadeOnDelete()
		table.Timestamp("created_at")

		table.Unique("user_id", "vendor_id")
	})
}
