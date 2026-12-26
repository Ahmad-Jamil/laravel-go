package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addProfileAndSettingsToVendorsTable(ctx context.Context) error {
	return schema.Alter(ctx, "vendors", func(table *schema.Blueprint) {
		table.Text("description").Nullable()
		table.Boolean("show_contact").Default(false) // business email and phone are public
		table.Boolean("booking_enabled").Default(false)
	})
}
