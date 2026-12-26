package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createVendorServicesTable(ctx context.Context) error {
	return schema.Create(ctx, "vendor_services", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("vendor_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.Timestamps()
	})
}
