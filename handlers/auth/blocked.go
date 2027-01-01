package auth

import (
	"context"

	laravelauth "go.laravel.com/auth"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// RejectBlocked logs out a blocked, suspended or deleted user who still has a session (or a "remember me" cookie),
// and sends them to the login page.
func RejectBlocked(r *web.Request, next web.Next) *web.Response {
	user := r.User[models.User]()
	if user == nil || (user.LoginRefusal() == "" && user.DeletedAt == nil) {
		return next(r)
	}

	if err := laravelauth.Logout(r); err != nil {
		return web.Fail(err)
	}
	if user.DeletedAt != nil {
		return web.RedirectRoute("login")
	}

	return web.RedirectRoute("login").With("status", lang.Get(r, user.LoginRefusal()))
}

// NotSuspendedEmail answers the suspended message for the email of a suspended account, so registering
// again neither touches that account nor reads as if the address were merely taken.
var NotSuspendedEmail = rule.Func(func(ctx context.Context, field validation.Field) error {
	suspended, err := model.Query[models.User]().
		WhereEq("email", field.String()).
		WhereNotNull("suspended_at").
		Exists(ctx)
	if err != nil {
		return err
	}
	if suspended {
		return field.Fail(models.SuspendedMessage)
	}

	return nil
})
