package categories

import (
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
	categories, err := model.Query[models.Category]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/Categories", inertia.Props{"categories": categories})
}

// CategoryForm is the add and rename form.
type CategoryForm struct {
	Name string `json:"name"`
}

func (f *CategoryForm) Rules(r *web.Request) (validation.Rules, error) {
	unique := model.Unique[models.Category]()

	if r.PathValue("category") != "" {
		category, err := model.FromRoute[models.Category](r)
		if err != nil {
			return validation.Rules{}, err
		}

		unique = unique.Ignore(category)
	}

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255), unique),
	), nil
}

// POST /admin/categories
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[CategoryForm]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := actions.CreateCategory(r, form.Name, admin.Actor(r)); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.categories.index").With("status", lang.Get(r, "Category added."))
}

// PUT /admin/categories/{category}
func Update(r *web.Request) *web.Response {
	category, err := model.FromRoute[models.Category](r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[CategoryForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.RenameCategory(r, &category, form.Name, admin.Actor(r)); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.categories.index").With("status", lang.Get(r, "Category renamed."))
}

// DELETE /admin/categories/{category}
func Destroy(r *web.Request) *web.Response {
	category, err := model.FromRoute[models.Category](r)
	if err != nil {
		return web.Fail(err)
	}

	inUse, err := model.Query[models.Vendor]().WhereEq("category_id", category.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if inUse {
		return web.Invalid("category", lang.Get(r, "Vendors still use this category."))
	}

	if err := actions.DeleteCategory(r, &category, admin.Actor(r)); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.categories.index").With("status", lang.Get(r, "Category deleted."))
}
