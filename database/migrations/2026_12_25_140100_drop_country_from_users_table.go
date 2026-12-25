package migrations

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func dropCountryFromUsersTable(ctx context.Context) error {
	// Refuse to drop the column while it still holds data the backfill could not map.
	unmapped, err := db.SelectOne[int64](ctx,
		"select count(*) from users where country_id is null and country is not null and country <> ''")
	if err != nil {
		return err
	}
	if unmapped > 0 {
		return fmt.Errorf("%d users have a country that matches no row in countries; fix them before dropping users.country", unmapped)
	}

	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.DropColumn("country")
	})
}
