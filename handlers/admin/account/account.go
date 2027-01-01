package account

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/admin"
	"app/models"
)

// GET /admin/account
func Show(r *web.Request) *web.Response {
	current := r.User[models.Admin]()

	country, err := model.Find[models.Country](r, current.CountryID)
	if err != nil {
		return web.Fail(err)
	}
	roles, err := db.Table("admin_roles").
		Join("roles", "roles.id", "=", "admin_roles.role_id").
		WhereEq("admin_roles.admin_id", current.ID).
		WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereNull("admin_roles.expires_at").OrWhereGt("admin_roles.expires_at", date.Now(r))
		}).
		OrderBy("roles.name").
		Pluck[string](r, "roles.name")
	if err != nil {
		return web.Fail(err)
	}

	picture, err := admin.PictureURL(r, current.Picture)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/account/Show", inertia.Props{
		"account": map[string]any{
			"name":          current.Name,
			"email":         current.Email,
			"phone":         current.Phone,
			"picture":       picture,
			"country":       country.CountryName,
			"timezone":      admin.Zone(r).String(),
			"roles":         roles,
			"last_login_at": current.LastLoginAt,
		},
	})
}
