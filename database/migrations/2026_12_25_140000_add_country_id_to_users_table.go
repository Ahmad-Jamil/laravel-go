package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func addCountryIDToUsersTable(ctx context.Context) error {
	err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.ForeignID("country_id").Nullable().References("countries").NullOnDelete()
	})
	if err != nil {
		return err
	}

	_, err = db.Exec(ctx, `
		update users
		set country_id = (select id from countries where countries.country_name = users.country)
		where country_id is null
	`)

	return err
}
