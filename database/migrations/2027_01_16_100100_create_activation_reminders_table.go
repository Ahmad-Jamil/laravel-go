package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createActivationRemindersTable records every reminder an admin sent, so the number of reminders is the number of rows.
func createActivationRemindersTable(ctx context.Context) error {
	return schema.Create(ctx, "activation_reminders", func(table *schema.Blueprint) {
		table.ID()
		table.String("subject_type").Length(16)   // user or vendor
		table.BigInteger("subject_id").Unsigned() // a user or a vendor, so no foreign key
		table.ForeignID("admin_id").References("admins").RestrictOnDelete()
		table.Timestamp("created_at")

		table.Index("subject_type", "subject_id", "created_at")
	})
}
