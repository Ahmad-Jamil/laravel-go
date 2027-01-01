package resend

import (
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/admin"
	"app/handlers/admin/session/challenge"
	"app/models"
)

// POST /admin/login/code/resend
func Store(r *web.Request) *web.Response {
	id, ok := admin.PendingLogin(r)
	if !ok {
		return challenge.Restart(r)
	}

	pending, err := model.Query[models.Admin]().Find(r, id)
	if db.IsNotFound(err) {
		return challenge.Restart(r)
	}
	if err != nil {
		return web.Fail(err)
	}
	if now := date.Now(r); !pending.CanLogIn(now) || pending.LockedAt(now) {
		return challenge.Restart(r)
	}

	err = actions.SendAdminCode(r, &pending, r.IP())
	if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
		return web.Fail(tooMany.On("code", lang.Get(r, "Wait :seconds seconds before asking for a new code.")))
	}
	if errors.Is(err, actions.ErrAdminNoPhone) {
		return challenge.Restart(r)
	}
	if errors.Is(err, actions.ErrAdminSMSUnavailable) {
		return web.Invalid("code", lang.Get(r, "We could not text your login code. Try again later or ask a super admin."))
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.login.code").With("status", lang.Get(r, "We texted you a new code."))
}
