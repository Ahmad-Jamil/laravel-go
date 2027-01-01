package enabled

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/admin"
	"app/models"
)

// Form is the new state of the category and why.
type Form struct {
	Enabled bool   `json:"enabled"`
	Reason  string `json:"reason"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reason, rule.Required, rule.Min(10), rule.Max(1000)),
	)
}

// PUT /admin/categories/{category}/enabled
//
// Only a super admin enables a category. Disabling is refused while vendors use it.
func Update(r *web.Request) *web.Response {
	category, err := model.FromRoute[models.Category](r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	page := web.RedirectRoute("admin.categories.index")

	err = actions.SetCategoryEnabled(r, &category, form.Enabled, strings.TrimSpace(form.Reason), r.User[models.Admin]().Permissions, admin.Actor(r))

	if errors.Is(err, actions.ErrEnableCategoryForbidden) {
		return web.Abortf(http.StatusForbidden, "%s", lang.Get(r, "Only a super admin can enable a category."))
	}
	var inUse actions.ErrCategoryInUse
	if errors.As(err, &inUse) {
		return web.Invalid("category", lang.Get(r, ":count vendors still use this category. Move them first.", "count", inUse.Vendors))
	}
	if err != nil {
		return web.Fail(err)
	}

	if form.Enabled {
		return page.With("status", lang.Get(r, "Category enabled."))
	}

	return page.With("status", lang.Get(r, "Category disabled."))
}
