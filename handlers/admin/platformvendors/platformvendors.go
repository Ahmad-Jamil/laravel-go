package platformvendors

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// GET /admin/vendors
func Index(r *web.Request) *web.Response {
	vendors, err := model.Query[models.Vendor]().
		WhereNull("deleted_at").
		With("category").
		OrderBy("name").
		OrderBy("id").
		Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/Vendors", inertia.Props{"vendors": vendors})
}
