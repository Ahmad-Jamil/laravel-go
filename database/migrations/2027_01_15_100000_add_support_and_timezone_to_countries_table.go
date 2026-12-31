package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addSupportAndTimezoneToCountriesTable marks the countries the platform operates in, and the time zone of the admins who have one.
func addSupportAndTimezoneToCountriesTable(ctx context.Context) error {
	return schema.Alter(ctx, "countries", func(table *schema.Blueprint) {
		table.Boolean("supported").Default(false)
		table.String("timezone").Length(64).Nullable()

		table.Index("supported")
	})
}
