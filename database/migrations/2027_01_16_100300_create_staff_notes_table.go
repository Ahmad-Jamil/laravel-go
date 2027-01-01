package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createStaffNotesTable keeps the admins' notes on users and vendors. Notes are append-only.
func createStaffNotesTable(ctx context.Context) error {
	return schema.Create(ctx, "staff_notes", func(table *schema.Blueprint) {
		table.ID()
		table.String("subject_type").Length(16)   // user or vendor
		table.BigInteger("subject_id").Unsigned() // a user or a vendor, so no foreign key
		table.ForeignID("admin_id").References("admins").RestrictOnDelete()
		table.Text("body")
		table.Timestamp("created_at")

		table.Index("subject_type", "subject_id", "created_at")
	})
}
