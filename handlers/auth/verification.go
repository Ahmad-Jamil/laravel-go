package auth

import (
	laravelauth "go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/web"

	"app/models"
)

func Notice(r *web.Request) *web.Response {
	user := r.User[models.User]()

	if user.EmailVerifiedAt != nil {
		return laravelauth.RedirectIntendedRoute("home")
	}

	return inertia.Render(
		"auth/VerifyEmail",
		inertia.Props{"email": user.Email},
	)
}

func Verify(r *web.Request) *web.Response {
	if _, err := laravelauth.VerifyEmail[models.User](r); err != nil {
		return web.Fail(err)
	}

	return laravelauth.RedirectIntendedRoute("home")
}

// POST /email/verification-notification
func ResendVerification(r *web.Request) *web.Response {
	user := r.User[models.User]()

	if user.EmailVerifiedAt != nil {
		return laravelauth.RedirectIntendedRoute("home")
	}

	if err := laravelauth.SendVerificationLink(r, user); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("status", lang.Get(r, "We've sent you a new verification link."))
}
