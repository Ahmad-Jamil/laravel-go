package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addApprovalAndLimitsToVendorsTable lets a vendor accept each booking before it counts, and cap how many
// bookings a day, and how many upcoming ones a customer, they take. A null limit is no limit.
func addApprovalAndLimitsToVendorsTable(ctx context.Context) error {
	return schema.Alter(ctx, "vendors", func(table *schema.Blueprint) {
		table.Boolean("requires_approval").Default(false)
		table.SmallInteger("max_per_day").Unsigned().Nullable()
		table.SmallInteger("max_active_per_customer").Unsigned().Nullable()
	})
}
