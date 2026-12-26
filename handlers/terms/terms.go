package terms

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

// GET /terms
func Show(r *web.Request) *web.Response {
	return inertia.Render("legal/Terms", inertia.Props{})
}
