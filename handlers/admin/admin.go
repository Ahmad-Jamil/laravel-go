package admin

import (
	"net/http"

	"go.laravel.com/web"

	"app/models"
)

// Only keeps a route for platform admins. Everyone else gets a 404, so the area
// doesn't reveal that it exists.
func Only(r *web.Request, next web.Next) *web.Response {
	if user := r.User[models.User](); user == nil || !user.IsAdmin {
		return web.Abort(http.StatusNotFound)
	}

	return next(r)
}
