package password

import (
	"go.laravel.com/hash"
	"go.laravel.com/lang"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/admin"
	"app/models"
)

// PasswordForm changes the admin's own password.
type PasswordForm struct {
	CurrentPassword      string `json:"current_password"`
	Code                 string `json:"code"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

func (f *PasswordForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Required, rule.Max(1024)),
		rule.Field(&f.Code, rule.Required, rule.Max(32)),
		rule.Field(&f.Password, rule.Required, rule.Password.Min(12).Letters().MixedCase().Numbers(), rule.Max(1024), hash.Password, rule.Confirmed),
	)
}

// PUT /admin/account/password
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[PasswordForm]()
	if err != nil {
		return web.Fail(err)
	}

	// The action reloads the admin, so it gets a copy.
	current := *r.User[models.Admin]()
	if err := actions.ChangeAdminPassword(r, &current, form.CurrentPassword, form.Code, form.Password, admin.Actor(r)); err != nil {
		return admin.Refuse(r, err)
	}

	// This session logged in before the other sessions ended, so it logs in again from then on.
	admin.KeepSession(r, *current.SessionsRevokedAt)

	return web.RedirectRoute("admin.account.show").With("status", lang.Get(r, "Your password was changed."))
}
