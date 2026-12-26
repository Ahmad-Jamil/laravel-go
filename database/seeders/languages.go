package seeders

import (
	"context"

	"go.laravel.com/db"
)

// The codes name the files in lang/, so adding a language here means adding its translations there.
func languagesSeeder(ctx context.Context) error {
	_, err := db.Exec(ctx,
		"insert ignore into languages (name, code, created_at, updated_at) values "+
			"('Greek', 'el', now(), now()), ('English', 'en', now(), now()), ('Arabic', 'ar', now(), now())")
	return err
}
