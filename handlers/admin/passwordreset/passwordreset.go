package passwordreset

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/admin"
)

// EmailForm asks for a reset link.
type EmailForm struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *EmailForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)))
}

// ResetForm sets the new password, with a code from the authenticator app or a recovery code.
type ResetForm struct {
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
	Code                 string `json:"code"`
}

func (f *ResetForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Password, rule.Required, rule.Password.Min(12).Letters().MixedCase().Numbers(), rule.Max(1024), hash.Password, rule.Confirmed),
		rule.Field(&f.Code, rule.Required, rule.Max(32)),
	)
}

// GET /admin/forgot-password
func Create(r *web.Request) *web.Response {
	return inertia.Render("admin/auth/ForgotPassword", inertia.Props{})
}

// POST /admin/forgot-password
//
// The answer is the same for every email.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[EmailForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.SendAdminPasswordReset(r, form.Email); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.password.request").
		With("status", lang.Get(r, "If this email belongs to an admin, we sent a link to reset the password."))
}

// GET /admin/reset-password/{token}
func Edit(r *web.Request) *web.Response {
	if _, err := actions.FindPasswordReset(r, r.PathValue("token")); err != nil {
		return refused(err)
	}

	return inertia.Render("admin/auth/ResetPassword", inertia.Props{})
}

// PUT /admin/reset-password/{token}
func Update(r *web.Request) *web.Response {
	found, err := actions.FindPasswordReset(r, r.PathValue("token"))
	if err != nil {
		return refused(err)
	}

	form, err := r.Validate[ResetForm]()
	if err != nil {
		return web.Fail(err)
	}

	err = actions.ResetAdminPassword(r, &found, form.Password, form.Code, r.IP())
	if db.IsNotFound(err) {
		return expired()
	}
	if err != nil {
		return admin.Refuse(r, err)
	}

	return web.RedirectRoute("admin.login").
		With("status", lang.Get(r, "Your password was changed. Log in with your new password."))
}

func refused(err error) *web.Response {
	if db.IsNotFound(err) {
		return expired()
	}

	return web.Fail(err)
}

func expired() *web.Response {
	return inertia.Render("admin/auth/ResetExpired", inertia.Props{}).WithStatus(http.StatusNotFound)
}
