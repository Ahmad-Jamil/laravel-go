package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLanguagesTable(ctx context.Context) error {
	return schema.Create(ctx, "languages", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("code").Length(5).Unique() // el, en, ar
		table.Timestamps()
	})
}
