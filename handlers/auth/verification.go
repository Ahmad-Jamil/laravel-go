package auth

import (
	laravelauth "go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

func Notice(r *web.Request) *web.Response {
	user := r.User[models.User]()

	if user.EmailVerifiedAt != nil {
		return laravelauth.RedirectIntended("home")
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

	return laravelauth.RedirectIntended("home")
}

// POST /email/verification-notification
func ResendVerification(r *web.Request) *web.Response {
	user := r.User[models.User]()

	if user.EmailVerifiedAt != nil {
		return laravelauth.RedirectIntended("home")
	}

	if err := laravelauth.SendVerificationLink(r, user); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "We've sent you a new activation link.")

	return web.Back()
}
