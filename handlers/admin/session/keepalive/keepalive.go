package keepalive

import (
	"go.laravel.com/web"

	"app/handlers/admin"
)

// POST /admin/session/keep-alive
//
// admin.Current has already touched the session's last-seen time by the time this runs, and never moves the
// 12 hour limit, so there is nothing to do: the answer is the page again, so its session timer resets.
func Store(r *web.Request) *web.Response {
	return admin.Back(r, "admin.home")
}
