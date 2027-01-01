package migrations

import (
	"context"

	"go.laravel.com/db"

	"app/database/seeders"
)

// setCapitalTimeZonesOnCountries gives every seeded country the time zone of its capital. It is safe to re-run,
// and it leaves "supported" as the admins set it.
func setCapitalTimeZonesOnCountries(ctx context.Context) error {
	for code, zone := range seeders.CapitalTimezones() {
		if _, err := db.Table("countries").WhereEq("country_code", code).Update(ctx, db.Values{"timezone": zone}); err != nil {
			return err
		}
	}

	return nil
}
