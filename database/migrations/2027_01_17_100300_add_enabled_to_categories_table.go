package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// addEnabledToCategoriesTable makes new categories start disabled until a super admin enables them. The
// categories that exist now stay enabled so the platform keeps working.
func addEnabledToCategoriesTable(ctx context.Context) error {
	err := schema.Alter(ctx, "categories", func(table *schema.Blueprint) {
		table.Boolean("enabled").Default(false)
	})
	if err != nil {
		return err
	}

	_, err = db.Exec(ctx, "update categories set enabled = true")
	return err
}
