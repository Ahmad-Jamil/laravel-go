package auth

import (
	"errors"
	"net/http"

	laravelauth "go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/urls"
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
	// The framework checks the link before the user's state, so an old link would otherwise show an
	// already verified user the recovery page.
	if user := r.User[models.User](); user != nil && user.EmailVerifiedAt != nil {
		return laravelauth.RedirectIntendedRoute("home")
	}

	_, err := laravelauth.VerifyEmail[models.User](r)
	if errors.Is(err, urls.ErrExpired) || errors.Is(err, urls.ErrInvalidSignature) || errors.Is(err, laravelauth.ErrInvalidVerificationLink) {
		return inertia.Render(
			"auth/VerificationLinkInvalid",
			inertia.Props{"email": r.User[models.User]().Email},
		).WithStatus(http.StatusForbidden)
	}
	if err != nil {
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

	return web.RedirectRoute("verification.notice").With("status", lang.Get(r, "We've sent you a new verification link."))
}
