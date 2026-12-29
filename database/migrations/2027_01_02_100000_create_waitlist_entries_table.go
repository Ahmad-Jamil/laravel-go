package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createWaitlistEntriesTable holds the customers who asked to be told when a time frees up on a full day.
func createWaitlistEntriesTable(ctx context.Context) error {
	return schema.Create(ctx, "waitlist_entries", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("vendor_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("service_id").Nullable().References("vendor_services").NullOnDelete()
		table.String("date").Length(10) // the vendor's local date, YYYY-MM-DD
		table.Timestamp("notified_at").Nullable()
		table.Timestamps()

		table.Unique("vendor_id", "user_id", "date")
		table.Index("vendor_id", "date")
	})
}
