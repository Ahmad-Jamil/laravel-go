// Package home sends an admin to the first page they may open.
package home

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

// pages are the admin's landing pages in order of preference. Later plans append theirs.
var pages = []struct {
	permission models.Permission
	route      string
}{
	{models.AnalyticsView, "admin.overview.index"},
	{models.VendorsView, "admin.vendors.index"},
	{models.UsersView, "admin.blocked-users.index"},
	{models.ReviewsView, "admin.review-reports.index"},
	{models.CategoriesView, "admin.categories.index"},
	{models.CountriesManage, "admin.countries.index"},
	{models.RolesView, "admin.roles.index"},
	{models.AdminsView, "admin.admins.index"},
}

// Route is the name of the first page the permissions allow, or "" when none.
func Route(permissions models.PermissionSet) string {
	for _, page := range pages {
		if permissions.Has(page.permission) {
			return page.route
		}
	}

	return ""
}

// GET /admin
func Show(r *web.Request) *web.Response {
	if route := Route(r.User[models.Admin]().Permissions); route != "" {
		return web.RedirectRoute(route)
	}

	return inertia.Render("admin/NoAccess")
}
