package home

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	user := r.User[models.User]()

	if user != nil && user.EmailVerifiedAt == nil {
		return web.RedirectRoute("verification.notice")
	}

	return inertia.Render("Home", inertia.Props{
		"user": user,
	})
}
