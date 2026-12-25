package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createVendorLanguageTable(ctx context.Context) error {
	return schema.Create(ctx, "vendor_language", func(table *schema.Blueprint) {
		table.ForeignID("vendor_id").Constrained().CascadeOnDelete()
		table.ForeignID("language_id").Constrained().CascadeOnDelete()

		table.Primary("vendor_id", "language_id")
	})
}
