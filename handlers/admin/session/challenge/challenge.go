package challenge

import (
	"errors"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/admin"
	"app/handlers/admin/home"
	"app/models"
)

// CodeForm is the second step of the admin login: the code emailed after the password step.
type CodeForm struct {
	Code string `json:"code"`
}

func (f *CodeForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Max(32)),
	)
}

// GET /admin/login/code
func Create(r *web.Request) *web.Response {
	if _, ok := admin.PendingLogin(r); !ok {
		admin.ForgetPendingLogin(r)

		return web.RedirectRoute("admin.login")
	}

	return inertia.Render("admin/auth/Code", inertia.Props{"minutes": int(actions.AdminCodeWindow.Minutes())})
}

// POST /admin/login/code
func Store(r *web.Request) *web.Response {
	id, ok := admin.PendingLogin(r)
	if !ok {
		return Restart(r)
	}

	form, err := r.Validate[CodeForm]()
	if err != nil {
		return web.Fail(err)
	}

	pending, err := model.Query[models.Admin]().Find(r, id)
	if db.IsNotFound(err) {
		return Restart(r)
	}
	if err != nil {
		return web.Fail(err)
	}

	err = actions.CheckAdminCode(r, &pending, form.Code)
	if errors.Is(err, actions.ErrAdminCode) {
		if err := admin.Audit(r, entry(&pending, "admin.two_factor_failed", nil)); err != nil {
			return web.Fail(err)
		}
		if pending.LockedAt(date.Now(r)) {
			err = actions.ErrAdminLocked{Until: *pending.LockedUntil}
		} else {
			return web.Invalid("code", lang.Get(r, "The code is not valid."))
		}
	}
	if locked, ok := errors.AsType[actions.ErrAdminLocked](err); ok {
		admin.ForgetPendingLogin(r)

		return web.RedirectRoute("admin.login").
			With("status", lang.Get(r, locked.Error(), "minutes", locked.Minutes(date.Now(r))))
	}
	if errors.Is(err, actions.ErrAdminCredentials) {
		return Restart(r)
	}
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.RecordAdminLogin(r, &pending, r.IP()); err != nil {
		return web.Fail(err)
	}
	intended, _ := r.Session().Pull[string](admin.IntendedKey)
	admin.ForgetPendingLogin(r)
	admin.Login(r, &pending)
	if err := admin.Audit(r, entry(&pending, "admin.login", &pending.ID)); err != nil {
		return web.Fail(err)
	}

	if !strings.HasPrefix(intended, "/admin/") {
		permissions, err := models.LoadPermissions(r, pending.ID)
		if err != nil {
			return web.Fail(err)
		}
		if route := home.Route(permissions); route != "" {
			return web.RedirectRoute(route)
		}

		return web.RedirectRoute("admin.home")
	}

	return web.Redirect(intended)
}

// Restart sends the browser back to the password step.
func Restart(r *web.Request) *web.Response {
	admin.ForgetPendingLogin(r)

	return web.RedirectRoute("admin.login")
}

func entry(pending *models.Admin, action string, actor *int64) models.AuditEntry {
	return models.AuditEntry{
		ActorType:   models.AuditActorAdmin,
		ActorID:     actor,
		Action:      action,
		SubjectType: "admin",
		SubjectID:   &pending.ID,
		CountryID:   &pending.CountryID,
	}
}
