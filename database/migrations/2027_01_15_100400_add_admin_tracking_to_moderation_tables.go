package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addAdminTrackingToModerationTables records which admin disabled a vendor, handled a report or hid a review.
func addAdminTrackingToModerationTables(ctx context.Context) error {
	err := schema.Alter(ctx, "vendors", func(table *schema.Blueprint) {
		table.Timestamp("disabled_at").Nullable()
		table.ForeignID("disabled_by").Nullable().References("admins").NullOnDelete()
		table.Text("disabled_reason").Nullable()
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "review_reports", func(table *schema.Blueprint) {
		table.ForeignID("handled_by").Nullable().References("admins").NullOnDelete()
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "reviews", func(table *schema.Blueprint) {
		table.Timestamp("hidden_at").Nullable()
		table.ForeignID("hidden_by").Nullable().References("admins").NullOnDelete()
	})
}
