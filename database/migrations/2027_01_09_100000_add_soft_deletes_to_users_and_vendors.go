package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addSoftDeletesToUsersAndVendors keeps a deleted account's rows, so the appointments, reviews and
// history of the people it dealt with keep their links. The personal data in them is masked instead.
func addSoftDeletesToUsersAndVendors(ctx context.Context) error {
	for _, name := range []string{"users", "vendors"} {
		err := schema.Alter(ctx, name, func(table *schema.Blueprint) {
			table.SoftDeletes()
		})
		if err != nil {
			return err
		}
	}

	return nil
}
