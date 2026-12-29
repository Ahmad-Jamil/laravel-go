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

// RejectBlocked logs out a blocked or deleted user who still has a session, and sends them to the login page.
func RejectBlocked(r *web.Request, next web.Next) *web.Response {
	user := r.User[models.User]()
	if user == nil || (user.BlockedAt == nil && user.DeletedAt == nil) {
		return next(r)
	}

	if err := laravelauth.Logout(r); err != nil {
		return web.Fail(err)
	}
	if user.DeletedAt != nil {
		return web.RedirectRoute("login")
	}

	return web.RedirectRoute("login").With("status", lang.Get(r, models.BlockedMessage))
}

// NotBlockedEmail answers the blocked message for the email of a blocked account, which stays taken, so the
// person learns why instead of reading that the address is in use.
var NotBlockedEmail = rule.Func(func(ctx context.Context, field validation.Field) error {
	blocked, err := model.Query[models.User]().
		WhereEq("email", field.String()).
		WhereNotNull("blocked_at").
		Exists(ctx)
	if err != nil {
		return err
	}
	if blocked {
		return field.Fail(models.BlockedMessage)
	}

	return nil
})
