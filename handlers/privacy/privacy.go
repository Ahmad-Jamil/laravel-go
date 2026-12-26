package privacy

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

// GET /privacy
func Show(r *web.Request) *web.Response {
	return inertia.Render("legal/Privacy", inertia.Props{})
}
