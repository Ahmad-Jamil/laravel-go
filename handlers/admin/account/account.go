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

// NewCodesKey holds the recovery codes just made, for the next page view only.
const NewCodesKey = "admin.new_recovery_codes"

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

	left := 0
	if current.TwoFactorRecoveryCodes != nil {
		left = len(current.TwoFactorRecoveryCodes.Value)
	}
	var newCodes any
	if codes, ok := r.Session().Pull[[]string](NewCodesKey); ok {
		newCodes = codes
	}

	return inertia.Render("admin/account/Show", inertia.Props{
		"account": map[string]any{
			"name":                current.Name,
			"email":               current.Email,
			"country":             country.CountryName,
			"timezone":            admin.Zone(r).String(),
			"roles":               roles,
			"recovery_codes_left": left,
			"last_login_at":       current.LastLoginAt,
		},
		"new_recovery_codes": newCodes,
	})
}
