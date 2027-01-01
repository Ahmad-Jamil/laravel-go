package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheAdminPropListsPermissionsAndTimeZone(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.VendorsView)

	actingAdmin(client, &staff).Get("/admin/vendors").AssertOK().
		AssertProp("admin.timezone", "Asia/Nicosia").
		AssertProp("admin.permissions", []any{"vendors.view"}).
		AssertProp("admin.picture", nil).
		AssertPropCount("admin.roles", 1).
		AssertProp("admin.idle_seconds", float64(1800)).
		AssertPropMissing("admin.confirmed")
}

func TestAdminHomeOpensTheFirstAllowedPage(t *testing.T) {
	client := tests.New(t)
	reviewer := roleAdmin(client, models.ReviewsView)
	actingAdmin(client, &reviewer).WithoutRedirects().Get("/admin").AssertRedirect("/admin/review-reports")

	country := client.Create(factories.Country)
	idle := client.Create(factories.Admin, func(a *models.Admin) { a.CountryID = country.ID })
	browser := actingAdmin(client, &idle)
	browser.Get("/admin").AssertOK().AssertInertia("admin/NoAccess")
	browser.Post("/admin/logout", nil).AssertRedirect("/admin/login")
}

func TestAdminsWithoutRolesLandOnNoAccessAfterLogin(t *testing.T) {
	client := tests.New(t)
	country := client.Create(factories.Country)
	idle := client.Create(factories.Admin, func(a *models.Admin) { a.CountryID = country.ID })

	adminLogin(t, client, idle).AssertRedirect("/admin")
}

func TestCustomerPropsStayOutOfAdminPages(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	boss := admin(client)

	browser := actingAdmin(client, &boss)
	browser.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}})
	browser.Get("/admin/vendors").AssertOK().AssertProp("admin.email", boss.Email)
}
