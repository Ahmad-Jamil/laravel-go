package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addDefaultReminderToVendorsTable adds the email reminder a vendor gives the customers they book for, who
// cannot choose one themselves. Null means no reminder.
func addDefaultReminderToVendorsTable(ctx context.Context) error {
	return schema.Alter(ctx, "vendors", func(table *schema.Blueprint) {
		table.Integer("default_reminder_minutes").Nullable()
	})
}
