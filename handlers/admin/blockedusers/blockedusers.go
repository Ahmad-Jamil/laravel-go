// Package blockedusers keeps the old blocked-users address working: the users list's blocked filter replaced the page.
package blockedusers

import (
	"fmt"
	"net/url"

	"go.laravel.com/web"

	"app/models"
)

// GET /admin/blocked-users
func Index(r *web.Request) *web.Response {
	query := url.Values{"status": {models.UserStatusBlocked}, "country": {fmt.Sprint(r.User[models.Admin]().CountryID)}}

	return web.Redirect("/admin/users?" + query.Encode())
}
