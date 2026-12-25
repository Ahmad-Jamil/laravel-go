package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCountriesTable(ctx context.Context) error {
	return schema.Create(ctx, "countries", func(table *schema.Blueprint) {
		table.ID()
		table.String("country_name")
		table.Char("country_code").Length(2).Unique()
		table.String("phone_extension")
		table.Timestamps()
	})
}
