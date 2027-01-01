package auth

import (
	laravelauth "go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// Forgot password form data
type ForgotPasswordForm struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *ForgotPasswordForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
	)
}

// GET /forgot-password
func ShowForgotPassword(r *web.Request) *web.Response {
	return inertia.Render("auth/ForgotPassword", inertia.Props{})
}

// POST /forgot-password
func SendResetLink(r *web.Request) *web.Response {
	form, err := r.Validate[ForgotPasswordForm]()
	if err != nil {
		return web.Fail(err)
	}

	// Send a reset link if this email belongs to a user.
	// No error is returned when the email is not registered.
	if err := laravelauth.SendResetLink[models.User](r, form.Email); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(
		r,
		"status",
		lang.Get(r, "If that email has an account, we've sent it a password reset link."),
	)

	return web.Back()
}

// Reset password form data
type NewPasswordForm struct {
	Token    string `json:"token"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *NewPasswordForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Token, rule.Required),
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(
			&f.Password,
			rule.Required,
			rule.Password,
			hash.Password,
			rule.Confirmed,
		),
	)
}

// GET /reset-password/{token}
func ShowResetPassword(r *web.Request) *web.Response {
	token := r.PathValue("token")
	email := r.URL.Query().Get("email")

	// Check the reset link before showing the form.
	user, err := laravelauth.ValidateResetToken[models.User](r, email, token)
	if err != nil {
		return web.Fail(err)
	}

	if user == nil {
		return inertia.Render("auth/ResetLinkExpired", inertia.Props{})
	}

	return inertia.Render("auth/ResetPassword", inertia.Props{
		"token": token,
		"email": email,
	})
}

// POST /reset-password
func ResetPassword(r *web.Request) *web.Response {
	form, err := r.Validate[NewPasswordForm]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := laravelauth.ResetPassword[models.User](
		r,
		form.Email,
		form.Token,
		form.Password,
	)
	if err != nil {
		return web.Fail(err)
	}

	// A new password does not lift a block or a suspension.
	if refusal := user.LoginRefusal(); refusal != "" {
		return web.RedirectRoute("login").With("status", lang.Get(r, refusal))
	}

	if err := laravelauth.Login(r, user, false); err != nil {
		return web.Fail(err)
	}

	recordLogin(r, user.ID)

	return laravelauth.RedirectIntendedRoute("home")
}
