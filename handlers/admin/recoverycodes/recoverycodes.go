package recoverycodes

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

// GET /admin/recovery-codes
//
// The codes are flashed by the setup form, so a reload sends the admin to the login instead of showing them twice.
func Show(r *web.Request) *web.Response {
	codes, ok := r.Session().Pull[[]string]("admin.recovery_codes")
	if !ok {
		return web.Redirect("/admin/login")
	}

	return inertia.Render("admin/auth/RecoveryCodes", inertia.Props{"codes": codes})
}
