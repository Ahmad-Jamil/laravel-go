package migrations

import (
	"context"

	"go.laravel.com/db"
)

// removeUsersLogoutEverywherePermission drops the permission of the removed "Log out everywhere" user action
// from every role, so no role keeps showing it.
func removeUsersLogoutEverywherePermission(ctx context.Context) error {
	_, err := db.Table("role_permissions").WhereEq("permission", "users.logout_everywhere").Delete(ctx)
	return err
}
