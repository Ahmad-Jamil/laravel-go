package recoverycodes

import (
	"go.laravel.com/lang"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/admin"
	"app/handlers/admin/account"
	"app/models"
)

// CodeForm asks for a code before the old recovery codes are replaced.
type CodeForm struct {
	Code string `json:"code"`
}

func (f *CodeForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Code, rule.Required, rule.Max(32)))
}

// POST /admin/account/recovery-codes
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[CodeForm]()
	if err != nil {
		return web.Fail(err)
	}

	current := *r.User[models.Admin]()
	codes, err := actions.RegenerateRecoveryCodes(r, &current, form.Code, admin.Actor(r))
	if err != nil {
		return admin.Refuse(r, err)
	}

	r.Session().Flash(account.NewCodesKey, codes)

	return web.RedirectRoute("admin.account.show").With("status", lang.Get(r, "New recovery codes were made. The old ones no longer work."))
}
