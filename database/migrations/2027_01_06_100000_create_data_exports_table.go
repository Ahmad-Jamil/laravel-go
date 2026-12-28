package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createDataExportsTable records each request for a copy of a user's own data. The file itself is kept
// on the private disk until it expires.
func createDataExportsTable(ctx context.Context) error {
	return schema.Create(ctx, "data_exports", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Enum("status", "pending", "ready", "failed").Default("pending")
		table.Timestamps()

		table.Index("user_id")
	})
}
