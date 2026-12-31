package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addCountryIndexesToUsersAndVendors lets the admin lists page through one country's newest accounts without a sort.
func addCountryIndexesToUsersAndVendors(ctx context.Context) error {
	for _, name := range []string{"users", "vendors"} {
		has, err := schema.HasIndex(ctx, name, "country_id", "created_at")
		if err != nil {
			return err
		}
		if has {
			continue
		}

		err = schema.Alter(ctx, name, func(table *schema.Blueprint) {
			table.Index("country_id", "created_at")
		})
		if err != nil {
			return err
		}
	}

	return nil
}
