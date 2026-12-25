package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProfilesTable(ctx context.Context) error {
	return schema.Create(ctx, "profiles", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Unique().Constrained().CascadeOnDelete()
		table.String("phone").Length(30).Nullable() // without the country prefix
		table.String("street").Nullable()
		table.String("area").Nullable()
		table.String("city").Nullable()
		table.String("postal_code").Length(20).Nullable()
		table.ForeignID("language_id").Nullable().References("languages").NullOnDelete()
		table.String("picture_path").Nullable()
		table.Timestamps()
	})
}
