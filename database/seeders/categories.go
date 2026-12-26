package seeders

import (
	"context"

	"go.laravel.com/db"
)

// categoriesSeeder is safe to re-run: existing names are left untouched.
func categoriesSeeder(ctx context.Context) error {
	_, err := db.Exec(ctx,
		"insert ignore into categories (name, created_at, updated_at) values "+
			"('Plumbing', now(), now()), ('Barber', now(), now()), ('Electrician', now(), now())")
	return err
}
