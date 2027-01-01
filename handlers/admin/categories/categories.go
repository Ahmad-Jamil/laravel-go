package categories

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/admin"
	"app/models"
)

// GET /admin/categories
func Index(r *web.Request) *web.Response {
	categories, err := model.Query[models.Category]().WithCount("vendors").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/Categories", inertia.Props{
		"categories": categories,
		"can_enable": r.User[models.Admin]().Permissions.IsSuperAdmin(),
	})
}

// CategoryForm is the add form.
type CategoryForm struct {
	Name   string `json:"name"`
	Reason string `json:"reason"`
}

func (f *CategoryForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255), freeName{}),
		rule.Field(&f.Reason, rule.Required, rule.Min(10), rule.Max(1000)),
	)
}

// freeName refuses a name a category already has, and says so when that category is only disabled.
type freeName struct{}

func (freeName) Validate(ctx context.Context, field validation.Field) error {
	existing, err := model.Query[models.Category]().WhereEq("name", strings.TrimSpace(field.String())).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil
		}
		return err
	}

	if !existing.Enabled {
		return field.Fail(lang.Get(ctx, "A category with this name exists but is disabled. A super admin can enable it."))
	}

	return field.Fail(lang.Get(ctx, "A category with this name already exists."))
}

// POST /admin/categories
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[CategoryForm]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := actions.CreateCategory(r, strings.TrimSpace(form.Name), strings.TrimSpace(form.Reason), admin.Actor(r)); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.categories.index").
		With("status", lang.Get(r, "Category added. It stays disabled until a super admin enables it."))
}
