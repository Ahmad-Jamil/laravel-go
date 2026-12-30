package account

import (
	"errors"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// DeleteAccount asks for the current password so a stolen session can't erase the account.
type DeleteAccount struct {
	Password string `json:"password"`
}

func (f *DeleteAccount) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Password, rule.Required, auth.CurrentPassword),
	)
}

// DELETE /account
func Destroy(r *web.Request) *web.Response {
	if _, err := r.Validate[DeleteAccount](); err != nil {
		return web.Fail(err)
	}

	user := r.User[models.User]()
	if user.BlockedAt != nil {
		return web.Abort(http.StatusForbidden)
	}

	err := actions.DeleteAccount(r, user)
	if errors.Is(err, actions.ErrAccountBlocked) {
		return web.Abort(http.StatusForbidden)
	}
	if err != nil {
		return web.Fail(err)
	}

	// Only now, so a deletion that fails leaves the user signed in to try again. The logout gives the account
	// a new remember token, which has to be cleared again.
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	if err := actions.ForgetRememberToken(r, user.ID); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.RedirectRoute("home")
}
