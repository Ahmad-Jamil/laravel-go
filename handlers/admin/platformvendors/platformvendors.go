package platformvendors

import (
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Item is one vendor in the list, with who disabled it and why.
type Item struct {
	ID             int64            `json:"id"`
	Name           string           `json:"name"`
	Email          string           `json:"email"`
	Status         string           `json:"status"`
	Category       *models.Category `json:"category,omitzero"`
	DisabledAt     *time.Time       `json:"disabled_at"`
	DisabledBy     *string          `json:"disabled_by"`
	DisabledReason *string          `json:"disabled_reason"`
}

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

	var ids []int64
	for _, vendor := range vendors.Items() {
		if vendor.DisabledBy != nil {
			ids = append(ids, *vendor.DisabledBy)
		}
	}

	names := map[int64]string{}
	if len(ids) > 0 {
		admins, err := model.Query[models.Admin]().WhereIn("id", ids).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		for _, admin := range admins {
			names[admin.ID] = admin.Name
		}
	}

	items := vendors.Map(func(vendor models.Vendor) Item {
		item := Item{
			ID: vendor.ID, Name: vendor.Name, Email: vendor.Email, Status: vendor.Status, Category: vendor.Category,
			DisabledAt: vendor.DisabledAt, DisabledReason: vendor.DisabledReason,
		}
		if vendor.DisabledBy != nil {
			if name, ok := names[*vendor.DisabledBy]; ok {
				item.DisabledBy = &name
			}
		}

		return item
	})

	return inertia.Render("admin/Vendors", inertia.Props{"vendors": items})
}
