package feature_test

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func categoryEnabledPath(id int64) string { return fmt.Sprintf("/admin/categories/%d/enabled", id) }

func enabledBody(enabled bool) map[string]any {
	return map[string]any{"enabled": enabled, "reason": "Requested by the partnerships team"}
}

func TestANewCategoryStartsDisabledAndNeedsAReason(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)

	actingAdmin(client, &boss).Post("/admin/categories", url.Values{"name": {"Roofing"}}).AssertInvalid("reason")
	client.AssertDatabaseMissing("categories", db.Values{"name": "Roofing"})

	actingAdmin(client, &boss).Post("/admin/categories", url.Values{"name": {"Roofing"}, "reason": {"Asked for by vendors"}}).
		AssertRedirect("/admin/categories")
	client.AssertDatabaseHas("categories", db.Values{"name": "Roofing", "enabled": false})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "category.created", "actor_id": boss.ID, "reason": "Asked for by vendors"})
}

func TestCategoryNamesAreValidated(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	enabled := client.Create(factories.Category)
	disabled := client.Create(factories.Category, func(c *models.Category) { c.Enabled = false })
	reason := "Asked for by vendors"

	post := func(name string) url.Values { return url.Values{"name": {name}, "reason": {reason}} }

	actingAdmin(client, &boss).Post("/admin/categories", post("")).AssertInvalid("name")
	actingAdmin(client, &boss).Post("/admin/categories", post(enabled.Name)).AssertInvalid("name")
	actingAdmin(client, &boss).Post("/admin/categories", post(disabled.Name)).AssertInvalid("name")
	actingAdmin(client, &boss).Post("/admin/categories", post(string(make([]byte, 256)))).AssertInvalid("name")
}

func TestTheCategoriesPageListsEveryCategoryWithItsVendors(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	staff := roleAdmin(client, models.CategoriesView)
	vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusActive)
	client.Create(factories.Category, func(c *models.Category) { c.Name = "zzz"; c.Enabled = false })

	actingAdmin(client, &boss).Get("/admin/categories").AssertOK().
		AssertPropCount("categories", 2).
		AssertProp("categories.0.vendors_count", 1).
		AssertProp("categories.1.enabled", false).
		AssertProp("can_enable", true)
	actingAdmin(client, &staff).Get("/admin/categories").AssertOK().AssertProp("can_enable", false)
}

func TestOnlyASuperAdminEnablesACategory(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	staff := roleAdmin(client, models.CategoriesView, models.CategoriesManage)
	category := client.Create(factories.Category, func(c *models.Category) { c.Enabled = false })
	path := categoryEnabledPath(category.ID)

	actingAdmin(client, &staff).PutJSON(path, enabledBody(true)).AssertForbidden()
	client.AssertDatabaseHas("categories", db.Values{"id": category.ID, "enabled": false})
	client.AssertDatabaseMissing("audit_logs", db.Values{"action": "category.enabled"})

	actingAdmin(client, &boss).PutJSON(path, map[string]any{"enabled": true}).AssertInvalid("reason")
	client.AssertDatabaseHas("categories", db.Values{"id": category.ID, "enabled": false})

	actingAdmin(client, &boss).PutJSON(path, enabledBody(true)).AssertRedirect("/admin/categories")
	client.AssertDatabaseHas("categories", db.Values{"id": category.ID, "enabled": true})
	client.AssertDatabaseHas("audit_logs", db.Values{
		"action": "category.enabled", "actor_id": boss.ID, "subject_id": category.ID, "reason": "Requested by the partnerships team",
	})
}

func TestACategoryWithoutVendorsCanBeDisabledByAnyoneWhoManagesCategories(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.CategoriesView, models.CategoriesManage)
	category := client.Create(factories.Category)
	path := categoryEnabledPath(category.ID)

	actingAdmin(client, &staff).PutJSON(path, map[string]any{"enabled": false}).AssertInvalid("reason")
	client.AssertDatabaseHas("categories", db.Values{"id": category.ID, "enabled": true})

	actingAdmin(client, &staff).PutJSON(path, enabledBody(false)).AssertRedirect("/admin/categories")
	client.AssertDatabaseHas("categories", db.Values{"id": category.ID, "enabled": false})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "category.disabled", "actor_id": staff.ID, "reason": "Requested by the partnerships team"})
}

func TestACategoryInUseCannotBeDisabled(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	vendor := vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusActive)

	actingAdmin(client, &boss).PutJSON(categoryEnabledPath(vendor.CategoryID), enabledBody(false)).AssertInvalid("category")

	client.AssertDatabaseHas("categories", db.Values{"id": vendor.CategoryID, "enabled": true})
	client.AssertDatabaseMissing("audit_logs", db.Values{"action": "category.disabled"})
}

func TestCategoriesCannotBeRenamedOrDeleted(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	category := client.Create(factories.Category)
	path := fmt.Sprintf("/admin/categories/%d", category.ID)

	for _, status := range []int{
		actingAdmin(client, &boss).WithoutRedirects().Put(path, url.Values{"name": {"Painting"}}).Status,
		actingAdmin(client, &boss).WithoutRedirects().Delete(path).Status,
	} {
		if status != http.StatusNotFound && status != http.StatusMethodNotAllowed {
			t.Errorf("status = %d, want 404 or 405", status)
		}
	}
	client.AssertDatabaseHas("categories", db.Values{"id": category.ID, "name": category.Name})
}

func TestADisabledCategoryIsNotOfferedToVendorsOrVisitors(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	fx := newSupportedVendorFixtures(client)
	hidden := client.Create(factories.Category, func(c *models.Category) { c.Enabled = false })

	client.ActingAs(&user).Get("/vendor/create").AssertOK().AssertPropCount("categories", 1)
	client.Get("/vendors").AssertOK().AssertPropCount("categories", 1)
	client.Get("/").AssertOK().AssertPropCount("category_names", 1)
	client.Get("/vendors?category="+strconv.FormatInt(hidden.ID, 10)).AssertOK().AssertProp("filters.category", nil)

	form := fx.form("new@example.com")
	form.Set("category_id", strconv.FormatInt(hidden.ID, 10))
	client.ActingAs(&user).Post("/vendor", form).AssertInvalid("category_id")
	client.AssertDatabaseMissing("vendors", db.Values{"user_id": user.ID})
}

func TestAVendorCannotMoveToADisabledCategory(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	vendor := vendorWithStatus(t, client, user, models.VendorStatusActive)
	hidden := client.Create(factories.Category, func(c *models.Category) { c.Enabled = false })
	language := client.Create(factories.Language)

	form := url.Values{
		"name": {vendor.Name}, "type": {vendor.Type}, "email": {vendor.Email}, "phone": {vendor.Phone},
		"country_id":     {strconv.FormatInt(vendor.CountryID, 10)},
		"language_ids[]": {strconv.FormatInt(language.ID, 10)},
		"category_id":    {strconv.FormatInt(hidden.ID, 10)},
	}

	client.ActingAs(&user).Post("/vendor/update", form).AssertInvalid("category_id")

	stored, err := model.Query[models.Vendor]().Find(client.Context(), vendor.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.CategoryID != vendor.CategoryID {
		t.Fatalf("category = %d, want %d", stored.CategoryID, vendor.CategoryID)
	}
}

func TestSetCategoryEnabledRefusesEnablingForAnyoneButASuperAdmin(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	staff := roleAdmin(client, models.CategoriesView, models.CategoriesManage)
	category := client.Create(factories.Category, func(c *models.Category) { c.Enabled = false })

	staffPermissions, err := models.LoadPermissions(client.Context(), staff.ID)
	if err != nil {
		t.Fatal(err)
	}
	err = actions.SetCategoryEnabled(client.Context(), &category, true, "Requested by the partnerships team", staffPermissions, actorFor(staff))
	if !errors.Is(err, actions.ErrEnableCategoryForbidden) {
		t.Fatalf("err = %v, want ErrEnableCategoryForbidden", err)
	}
	client.AssertDatabaseHas("categories", db.Values{"id": category.ID, "enabled": false})
	client.AssertDatabaseMissing("audit_logs", db.Values{"action": "category.enabled"})

	bossPermissions, err := models.LoadPermissions(client.Context(), boss.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := actions.SetCategoryEnabled(client.Context(), &category, true, "Requested by the partnerships team", bossPermissions, actorFor(boss)); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("categories", db.Values{"id": category.ID, "enabled": true})
}
