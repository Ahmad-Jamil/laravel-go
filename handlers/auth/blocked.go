package auth

import (
	laravelauth "go.laravel.com/auth"
	"go.laravel.com/lang"
	"go.laravel.com/web"

	"app/models"
)

const blockedMessage = "Your account has been blocked because you did not show up to your appointments."

// RejectBlocked logs out a blocked user who still has a session, and sends them to the login page.
func RejectBlocked(r *web.Request, next web.Next) *web.Response {
	if user := r.User[models.User](); user != nil && user.BlockedAt != nil {
		if err := laravelauth.Logout(r); err != nil {
			return web.Fail(err)
		}

		return web.RedirectRoute("login").With("status", lang.Get(r, blockedMessage))
	}

	return next(r)
}
