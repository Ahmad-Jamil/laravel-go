package admin

import (
	"errors"
	"net/http"
	"strconv"

	"go.laravel.com/lang"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// NotSelf answers 403 when the {admin} in the path is the logged-in admin: nobody manages their own account here.
func NotSelf(r *web.Request, next web.Next) *web.Response {
	if r.PathValue("admin") == strconv.FormatInt(r.User[models.Admin]().ID, 10) {
		return web.Abortf(http.StatusForbidden, "%s", lang.Get(r, "You cannot do this to your own account."))
	}

	return next(r)
}

// Refuse turns a rule of the admin account actions into a message the page shows, and any other error into a
// failure.
func Refuse(r *web.Request, err error) *web.Response {
	if grant, ok := errors.AsType[actions.ErrCannotGrant](err); ok {
		if grant.SuperAdminOnly {
			return web.Invalid("role_ids", lang.Get(r, "Only a super admin can give or remove the Super admin role."))
		}

		return web.Invalid("role_ids", lang.Get(r, "You cannot give or remove a role that holds a permission you do not have: :permission.", "permission", string(grant.Permission)))
	}
	if errors.Is(err, actions.ErrAdminCredentials) {
		return web.Fail(ErrLoginRequired)
	}
	if errors.Is(err, actions.ErrSuperAdminTarget) {
		return web.Invalid("admin", lang.Get(r, err.Error()))
	}
	if errors.Is(err, actions.ErrLastSuperAdmin) || errors.Is(err, actions.ErrAlreadySetUp) {
		return web.Invalid("admin", lang.Get(r, err.Error()))
	}

	return web.Fail(err)
}
