package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheAdminsPages(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	viewer := roleAdmin(client, models.AdminsView)
	other := admin(client)
	browser := actingAdmin(client, &viewer)
	show := fmt.Sprintf("/admin/admins/%d", other.ID)

	browser.Get("/admin/admins").AssertOK().AssertInertia("admin/admins/Index").AssertPropCount("admins", 2).
		AssertProp("can_invite", false)
	browser.Get(show).AssertOK().AssertInertia("admin/admins/Show").
		AssertProp("can.edit", false).AssertProp("can.invite", false).AssertProp("can.deactivate", false).
		AssertProp("is_self", false)
	browser.Get("/admin/admins/create").AssertForbidden()
	browser.Post("/admin/admins", url.Values{"name": {"Eve"}}).AssertForbidden()
	browser.Get(show + "/edit").AssertForbidden()
	browser.Put(show, withReason()).AssertForbidden()

	inviter := roleAdmin(client, models.AdminsView, models.AdminsInvite, models.VendorsView)
	role := newRole(client, models.VendorsView)
	invites := actingAdmin(client, &inviter)
	invites.PostJSON("/admin/admins", map[string]any{
		"name": "Ada Analyst", "email": "Ada@Example.com", "phone": "690 000 0001", "country_id": inviter.CountryID,
		"role_ids": []int64{role}, "reason": fraudReason,
	}).AssertRedirectContains("/admin/admins/")

	client.AssertDatabaseHas("admins", db.Values{"email": "ada@example.com", "invited_by": inviter.ID})
	if got := len(emails.QueuedEmails()); got != 1 {
		t.Fatalf("queued emails = %d, want 1", got)
	}

	invites.PostJSON("/admin/admins", map[string]any{
		"name": "Ada Again", "email": "ada@example.com", "phone": "690 000 0002", "country_id": inviter.CountryID,
		"role_ids": []int64{}, "reason": fraudReason,
	}).AssertInvalid("email")
}

func TestNoAdminActionWorksOnYourself(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	browser := actingAdmin(client, &boss)
	base := fmt.Sprintf("/admin/admins/%d", boss.ID)

	cases := []struct{ method, path string }{
		{"GET", base + "/edit"},
		{"PUT", base},
		{"POST", base + "/invitation"},
		{"POST", base + "/deactivation"},
		{"DELETE", base + "/deactivation"},
		{"DELETE", base + "/sessions"},
	}
	for _, c := range cases {
		switch c.method {
		case "GET":
			browser.Get(c.path).AssertForbidden()
		case "PUT":
			browser.Put(c.path, withReason()).AssertForbidden()
		case "POST":
			browser.Post(c.path, withReason()).AssertForbidden()
		case "DELETE":
			browser.Delete(c.path).AssertForbidden()
		}
	}
	client.AssertDatabaseHas("admins", db.Values{"id": boss.ID, "deactivated_at": nil})
}

func TestTheFormOffersOnlyGrantableRolesAndSupportedCountries(t *testing.T) {
	client := tests.New(t)
	actor := roleAdmin(client, models.AdminsInvite, models.AdminsEdit, models.VendorsView)
	client.Create(factories.Country) // not supported
	viewRole := newRole(client, models.VendorsView)
	disableRole := newRole(client, models.VendorsDisable)
	browser := actingAdmin(client, &actor)

	page := browser.Get("/admin/admins/create").AssertOK().AssertInertia("admin/admins/Form")
	page.AssertPropCount("countries", 1) // only the actor's own, supported country
	roles := page.Prop[[]map[string]any]("roles")
	byID := map[float64]map[string]any{}
	for _, role := range roles {
		if role["name"] == "Super admin" {
			t.Fatal("a non-super admin was offered the Super admin role")
		}
		byID[role["id"].(float64)] = role
	}
	if len(roles) != 3 { // the actor's own role, and the two built here
		t.Fatalf("roles = %v, want 3", roles)
	}
	if byID[float64(viewRole)]["grantable"] != true || byID[float64(disableRole)]["grantable"] != false {
		t.Fatalf("wrong grantable flags in %v", roles)
	}

	boss := admin(client)
	super := actingAdmin(client, &boss).Get("/admin/admins/create").AssertOK().Prop[[]map[string]any]("roles")
	if len(super) != 4 {
		t.Fatalf("a super admin sees %d roles, want 4", len(super))
	}
	for _, role := range super {
		if role["grantable"] != true {
			t.Fatalf("a super admin cannot give %v", role)
		}
	}
}

func TestAnEditorMayNotStripARoleTheyCouldNotGive(t *testing.T) {
	client := tests.New(t)
	editor := roleAdmin(client, models.AdminsView, models.AdminsEdit)
	admin(client)
	target := readyAdmin(t, client) // a second super admin, so the last-super-admin rule is not the one that answers
	browser := actingAdmin(client, &editor)

	browser.PutJSON(fmt.Sprintf("/admin/admins/%d", target.ID), map[string]any{
		"country_id": target.CountryID, "role_ids": []int64{}, "reason": fraudReason,
	}).AssertInvalid("role_ids")
}

func TestTheActionPagesActOnAnotherAdmin(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	target := readyAdmin(t, client)
	browser := actingAdmin(client, &boss)
	base := fmt.Sprintf("/admin/admins/%d", target.ID)
	body := func() map[string]any {
		return map[string]any{"reason": fraudReason}
	}

	browser.Get(base).AssertOK().AssertInertia("admin/admins/Show").AssertProp("can.deactivate", true).AssertProp("is_self", false)
	browser.PostJSON(base+"/deactivation", map[string]any{"reason": "short"}).AssertInvalid("reason")
	client.AssertDatabaseHas("admins", db.Values{"id": target.ID, "deactivated_at": nil})
	browser.PostJSON(base+"/deactivation", body()).AssertRedirect(base)
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "admin.deactivated", "subject_id": target.ID, "reason": fraudReason})
	browser.DeleteJSON(base+"/deactivation", body()).AssertRedirect(base)
	client.AssertDatabaseHas("admins", db.Values{"id": target.ID, "deactivated_at": nil})
	browser.DeleteJSON(base+"/sessions", body()).AssertRedirect(base)
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "admin.sessions_ended", "subject_id": target.ID, "reason": fraudReason})
	browser.PostJSON(base+"/invitation", map[string]any{"reason": "short"}).AssertInvalid("reason")
	browser.PostJSON(base+"/invitation", body()).AssertInvalid("admin") // already set up
	browser.PostJSON(base+"/deactivation", body()).AssertRedirect(base)
}
