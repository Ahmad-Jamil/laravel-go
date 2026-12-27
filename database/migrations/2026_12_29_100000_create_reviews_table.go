package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createReviewsTable adds customers' reviews of vendors. A review of an appointment is a verified
// one; the vendor's rating is kept on the vendor, so lists never aggregate on every request.
func createReviewsTable(ctx context.Context) error {
	err := schema.Create(ctx, "reviews", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("vendor_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete() // kept as "Former customer" when the user leaves
		table.ForeignID("appointment_id").Nullable().Unique().Constrained().NullOnDelete()
		table.Integer("rating")
		table.Text("body").Nullable()
		table.Text("private_note").Nullable() // for the vendor only, to improve the service
		table.Enum("status", "published", "hidden").Default("published")
		table.Timestamps()

		table.Index("vendor_id", "status", "created_at")
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "vendors", func(table *schema.Blueprint) {
		table.Integer("review_count").Default(0) // published verified reviews
		table.Integer("review_sum").Default(0)   // the sum of their ratings
	})
}
