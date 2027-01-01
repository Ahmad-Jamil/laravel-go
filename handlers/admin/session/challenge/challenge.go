package challenge

import (
	"errors"
	"net/url"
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

// CodeForm is the second step of the admin login: the code texted after the password step.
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
	id, ok := admin.PendingLogin(r)
	if !ok {
		admin.ForgetPendingLogin(r)

		return web.RedirectRoute("admin.login")
	}

	pending, err := model.Query[models.Admin]().Find(r, id)
	if err != nil {
		return Restart(r)
	}

	return inertia.Render("admin/auth/Code", inertia.Props{
		"minutes":    int(actions.AdminCodeWindow.Minutes()),
		"phone_tail": phoneTail(pending),
	})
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

	return Finish(r, &pending, "admin.login", true)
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

// Finish logs the admin in: it records the login, opens the session, audits it under action, and opens the page
// the admin first asked for. With trust it also remembers this browser for 90 days.
func Finish(r *web.Request, found *models.Admin, action string, trust bool) *web.Response {
	if err := actions.RecordAdminLogin(r, found, r.IP()); err != nil {
		return web.Fail(err)
	}
	intended, _ := r.Session().Pull[string](admin.IntendedKey)
	admin.ForgetPendingLogin(r)
	admin.Login(r, found)

	var deviceToken string
	if trust {
		var err error
		if previous := admin.DeviceToken(r); previous != "" {
			if err := actions.ForgetAdminDevice(r, found, previous); err != nil {
				return web.Fail(err)
			}
		}
		deviceToken, err = actions.TrustDevice(r, found, r.IP(), r.Header.Get("User-Agent"))
		if err != nil {
			return web.Fail(err)
		}
	}

	if err := admin.Audit(r, entry(found, action, &found.ID)); err != nil {
		return web.Fail(err)
	}

	response, err := landing(r, found, intended)
	if err != nil {
		return web.Fail(err)
	}
	if deviceToken != "" {
		response = response.WithCookie(admin.TrustedDeviceCookie(r, deviceToken))
	}

	return response
}

func landing(r *web.Request, found *models.Admin, intended string) (*web.Response, error) {
	if isAdminPath(intended) {
		return web.Redirect(intended), nil
	}

	permissions, err := models.LoadPermissions(r, found.ID)
	if err != nil {
		return nil, err
	}
	if route := home.Route(permissions); route != "" {
		return web.RedirectRoute(route), nil
	}

	return web.RedirectRoute("admin.home"), nil
}

// isAdminPath accepts only a same-site path under /admin/, so a remembered address can never send the admin elsewhere.
func isAdminPath(target string) bool {
	if !strings.HasPrefix(target, "/admin/") || strings.ContainsAny(target, "\\\r\n\t") || strings.HasPrefix(target, "/admin//") {
		return false
	}
	parsed, err := url.Parse(target)

	return err == nil && parsed.Scheme == "" && parsed.Host == "" && strings.HasPrefix(parsed.Path, "/admin/")
}

// phoneTail is the last two digits of the admin's phone, for the code page. It is empty without a phone.
func phoneTail(pending models.Admin) string {
	if pending.Phone == nil || len(*pending.Phone) < 2 {
		return ""
	}

	return (*pending.Phone)[len(*pending.Phone)-2:]
}
