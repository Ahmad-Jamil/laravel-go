package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addListingAndPauseToVendorsTable lets a vendor hide itself from search, and pause: hidden and closed to booking.
func addListingAndPauseToVendorsTable(ctx context.Context) error {
	return schema.Alter(ctx, "vendors", func(table *schema.Blueprint) {
		table.Boolean("listed").Default(true)
		table.Timestamp("paused_at").Nullable()
	})
}
