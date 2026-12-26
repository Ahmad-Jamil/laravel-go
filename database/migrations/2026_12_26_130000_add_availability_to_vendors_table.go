package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addAvailabilityToVendorsTable(ctx context.Context) error {
	return schema.Alter(ctx, "vendors", func(table *schema.Blueprint) {
		table.Integer("slot_minutes").Default(30)
		table.String("timezone").Nullable() // IANA name, such as Europe/Athens
	})
}
