package invitation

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
)

// InvitationForm is the account setup form.
type InvitationForm struct {
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

func (f *InvitationForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Password, rule.Required, rule.Password.Min(12).Letters().MixedCase().Numbers(), rule.Max(1024), hash.Password, rule.Confirmed),
	)
}

// GET /admin/invitations/{token}
func Edit(r *web.Request) *web.Response {
	admin, err := actions.FindInvitation(r, r.PathValue("token"))
	if db.IsNotFound(err) {
		return expired()
	}
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/auth/Invitation", inertia.Props{
		"name":  admin.Name,
		"email": admin.Email,
	})
}

// PUT /admin/invitations/{token}
func Update(r *web.Request) *web.Response {
	admin, err := actions.FindInvitation(r, r.PathValue("token"))
	if db.IsNotFound(err) {
		return expired()
	}
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[InvitationForm]()
	if err != nil {
		return web.Fail(err)
	}

	err = actions.AcceptInvitation(r, &admin, form.Password)
	if db.IsNotFound(err) {
		return expired()
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.login").
		With("status", lang.Get(r, "Your account is ready. Log in with your email and new password."))
}

func expired() *web.Response {
	return inertia.Render("admin/auth/InvitationExpired", inertia.Props{}).WithStatus(http.StatusNotFound)
}
