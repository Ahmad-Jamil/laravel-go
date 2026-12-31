package confirmationcode

import (
	"errors"

	"go.laravel.com/lang"
	"go.laravel.com/rate"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// POST /admin/confirmation-code
//
// Emails the code that a critical action or a password change asks for. The code is never in the response.
func Store(r *web.Request) *web.Response {
	current := *r.User[models.Admin]()

	err := actions.SendAdminCode(r, &current, actions.AdminCodeConfirm)
	if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
		return web.Fail(tooMany.On("code", lang.Get(r, "Wait :seconds seconds before asking for a new code.")))
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"message": lang.Get(r, "We emailed you a code. It works for :minutes minutes.", "minutes", int(actions.AdminCodeWindow.Minutes()))})
}
