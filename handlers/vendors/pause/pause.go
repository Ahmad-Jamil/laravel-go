package pause

import (
	"go.laravel.com/lang"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// POST /vendor/pause
func Store(r *web.Request) *web.Response {
	problem, err := actions.PauseVendor(r, models.CurrentVendor(r))
	if err != nil {
		return web.Fail(err)
	}
	if problem != "" {
		return web.Invalid("pause", problem)
	}

	return web.RedirectRoute("vendor.settings.edit").With("status", lang.Get(r, "Your business is paused. Customers cannot find or book it."))
}

// DELETE /vendor/pause
func Destroy(r *web.Request) *web.Response {
	if err := actions.ResumeVendor(r, models.CurrentVendor(r)); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("vendor.settings.edit").With("status", lang.Get(r, "Your business is open again."))
}
