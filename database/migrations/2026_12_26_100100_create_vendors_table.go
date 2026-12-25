package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createVendorsTable(ctx context.Context) error {
	return schema.Create(ctx, "vendors", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Unique().Constrained().CascadeOnDelete()
		table.ForeignID("category_id").References("categories").RestrictOnDelete()
		table.ForeignID("country_id").References("countries").RestrictOnDelete() // working country
		table.String("name")
		table.Enum("type", "individual", "company")
		table.String("email").Unique()
		table.Timestamp("email_verified_at").Nullable()
		table.Enum("status", "pending", "active", "disabled").Default("pending")
		table.String("phone").Length(30) // without the country prefix
		table.String("street").Nullable()
		table.String("area").Nullable()
		table.String("city").Nullable()
		table.String("postal_code").Length(20).Nullable()
		table.Text("sin").Nullable() // encrypted
		table.String("logo_path").Nullable()
		table.Timestamps()

		table.Index("category_id", "status")
	})
}
