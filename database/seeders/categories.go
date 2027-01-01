package seeders

import (
	"context"

	"go.laravel.com/db"
)

// categoriesSeeder is safe to re-run: existing names are left untouched.
func categoriesSeeder(ctx context.Context) error {
	_, err := db.Exec(ctx,
		"insert ignore into categories (name, enabled, created_at, updated_at) values "+
			"('Plumbing', true, now(), now()), ('Barber', true, now(), now()), ('Electrician', true, now(), now())")
	return err
}
