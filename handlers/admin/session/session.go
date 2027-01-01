package session

import (
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/admin"
	"app/handlers/admin/session/challenge"
	"app/models"
)

// LoginForm is the password step of the admin login.
type LoginForm struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *LoginForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Password, rule.Required, rule.Max(1024)),
	)
}

// GET /admin/login
func Create(r *web.Request) *web.Response {
	return inertia.Render("admin/auth/Login", inertia.Props{})
}

// POST /admin/login
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[LoginForm]()
	if err != nil {
		return web.Fail(err)
	}

	found, err := actions.CheckAdminPassword(r, form.Email, form.Password)
	if locked, ok := errors.AsType[actions.ErrAdminLocked](err); ok {
		return failed(r, form.Email, lang.Get(r, locked.Error(), "minutes", locked.Minutes(date.Now(r))))
	}
	if errors.Is(err, actions.ErrAdminCredentials) {
		return failed(r, form.Email, lang.Get(r, err.Error()))
	}
	if err != nil {
		return web.Fail(err)
	}

	if found.Phone == nil {
		return challenge.Finish(r, found, "admin.login_without_code", false)
	}
	if actions.IsTrustedDevice(r, found, admin.DeviceToken(r)) {
		return challenge.Finish(r, found, "admin.login", false)
	}

	// Within a minute of the last code nothing new is sent, and that code keeps working.
	err = actions.SendAdminCode(r, found, r.IP())
	if errors.Is(err, actions.ErrAdminSMSUnavailable) {
		return web.Invalid("email", lang.Get(r, "We could not text your login code. Try again later or ask a super admin."))
	}
	if _, tooMany := errors.AsType[*rate.TooManyAttemptsError](err); err != nil && !tooMany {
		return web.Fail(err)
	}

	admin.RememberPendingLogin(r, found)

	return web.RedirectRoute("admin.login.code")
}

// POST /admin/logout
func Destroy(r *web.Request) *web.Response {
	current := r.User[models.Admin]()
	err := admin.Audit(r, models.AuditEntry{
		ActorType:   models.AuditActorAdmin,
		ActorID:     &current.ID,
		Action:      "admin.logout",
		SubjectType: "admin",
		SubjectID:   &current.ID,
		CountryID:   &current.CountryID,
	})
	if err != nil {
		return web.Fail(err)
	}

	admin.Logout(r)
	inertia.ClearHistory(r)

	return web.RedirectRoute("admin.login")
}

func failed(r *web.Request, email, message string) *web.Response {
	err := admin.Audit(r, models.AuditEntry{
		ActorType: models.AuditActorAdmin,
		Action:    "admin.login_failed",
		Changes:   map[string]any{"email": email},
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Invalid("email", message)
}
