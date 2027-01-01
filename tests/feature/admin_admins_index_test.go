package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func namedAdmin(client *laraveltest.Client, boss models.Admin, name string, change ...func(*models.Admin)) models.Admin {
	return client.Create(factories.Admin, func(a *models.Admin) {
		a.CountryID = boss.CountryID
		a.Name = name
		for _, apply := range change {
			apply(a)
		}
	})
}

func TestTheAdminListIsPaginatedAndCapped(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	for i := range 29 {
		namedAdmin(client, boss, fmt.Sprintf("Colleague %02d", i))
	}
	browser := actingAdmin(client, &boss)

	browser.Get("/admin/admins").AssertOK().AssertPropCount("admins", 25).
		AssertProp("page.current_page", float64(1)).
		AssertProp("page.last_page", float64(2)).
		AssertProp("page.total", float64(30))

	// A client cannot ask for every admin at once.
	browser.Get("/admin/admins?per_page=1000&limit=1000&page_size=1000").AssertOK().AssertPropCount("admins", 25)

	browser.Get("/admin/admins?page=2").AssertOK().AssertPropCount("admins", 5)
}

func TestTheAdminListSearchTakesWildcardsLiterally(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	namedAdmin(client, boss, "Ada Lovelace")
	namedAdmin(client, boss, "Grace Hopper")
	namedAdmin(client, boss, "100% Admin")
	browser := actingAdmin(client, &boss)

	browser.Get("/admin/admins?q=lovelace").AssertOK().AssertPropCount("admins", 1).AssertProp("filters.q", "lovelace")
	browser.Get("/admin/admins?q=%25").AssertOK().AssertPropCount("admins", 1)
	browser.Get("/admin/admins?q=_").AssertOK().AssertPropCount("admins", 0)
	browser.Get("/admin/admins?q=Grace%25").AssertOK().AssertPropCount("admins", 0)
	browser.Get("/admin/admins?q=nobody").AssertOK().AssertPropCount("admins", 0)
}

func TestTheAdminListFiltersByStatusAndRole(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	now := client.Now()
	namedAdmin(client, boss, "Invited Ivy", func(a *models.Admin) { a.Password = nil })
	namedAdmin(client, boss, "Locked Leo", func(a *models.Admin) { a.LockedUntil = new(now.Add(time.Hour)) })
	namedAdmin(client, boss, "Gone Gus", func(a *models.Admin) { a.DeactivatedAt = &now })
	reviewer := namedAdmin(client, boss, "Reviewer Rae")
	roleID := giveRole(client, reviewer.ID, nil, models.ReviewsView)
	browser := actingAdmin(client, &boss)

	browser.Get("/admin/admins?status=invited").AssertOK().AssertPropCount("admins", 1)
	browser.Get("/admin/admins?status=locked").AssertOK().AssertPropCount("admins", 1)
	browser.Get("/admin/admins?status=deactivated").AssertOK().AssertPropCount("admins", 1)
	browser.Get("/admin/admins?status=active").AssertOK().AssertPropCount("admins", 2)
	browser.Get("/admin/admins?status=nonsense").AssertOK().AssertPropCount("admins", 5).AssertProp("filters.status", "")

	roleName, err := db.Table("roles").WhereEq("id", roleID).Pluck[string](client.Context(), "name")
	if err != nil || len(roleName) != 1 {
		t.Fatalf("role lookup: %v", err)
	}
	role := roleName[0]
	browser.Get("/admin/admins?role="+url.QueryEscape(role)).AssertOK().AssertPropCount("admins", 1)
}

func TestTheAdminListStillNeedsThePermission(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.VendorsView)

	actingAdmin(client, &staff).Get("/admin/admins?q=a").AssertForbidden()
}
