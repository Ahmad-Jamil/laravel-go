package feature_test

import (
	"errors"
	"regexp"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/web"

	"app/actions"
	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

var setupLinkPattern = regexp.MustCompile(`https?://\S+(/admin/invitations/[^\s"<>]+)`)

// newRole is a role nobody holds yet.
func newRole(client *laraveltest.Client, permissions ...models.Permission) int64 {
	country := client.Create(factories.Country)
	holder := client.Create(factories.Admin, func(a *models.Admin) { a.CountryID = country.ID })
	roleID := giveRole(client, holder.ID, nil, permissions...)
	if _, err := db.Table("admin_roles").WhereEq("role_id", roleID).Delete(client.Context()); err != nil {
		panic(err)
	}

	return roleID
}

func lastSetupPath(t *testing.T, emails *mailtest.Fake) string {
	t.Helper()

	queued := emails.QueuedEmails()
	if len(queued) == 0 {
		t.Fatal("no email was queued")
	}
	found := setupLinkPattern.FindStringSubmatch(queued[len(queued)-1].Text)
	if found == nil {
		t.Fatalf("no setup link in %q", queued[len(queued)-1].Text)
	}

	return found[1]
}

func actorFor(a models.Admin) models.AdminActor { return models.AdminActor{AdminID: a.ID} }

func TestInvitingAnAdminSendsTheSetupEmail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	boss := admin(client)
	role := newRole(client, models.AnalyticsView)
	client.Create(factories.User, func(u *models.User) { u.Email = "ada@example.com" })

	invited, err := actions.InviteAdminByEmail(client.Context(), actions.InviteAdmin{
		Name: "Ada", Email: "Ada@Example.com", Phone: "+30 690 000 0001", CountryID: boss.CountryID, RoleIDs: []int64{role},
	}, boss, actorFor(boss), fraudReason)
	if err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("admins", db.Values{"id": invited.ID, "email": "ada@example.com", "invited_by": boss.ID})
	client.AssertDatabaseHas("admin_roles", db.Values{"admin_id": invited.ID, "role_id": role, "assigned_by": boss.ID})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "admin.invited", "subject_id": invited.ID, "actor_id": boss.ID})
	emails.AssertQueued(func(m mails.AdminInvitation, email mail.QueuedEmail) bool {
		return email.HasTo("ada@example.com") && m.Subject != ""
	})
	client.Get(lastSetupPath(t, emails)).AssertOK().AssertInertia("admin/auth/Invitation")
}

func TestNobodyGivesARoleTheyCouldNotBuild(t *testing.T) {
	client := tests.New(t)
	actor := roleAdmin(client, models.AdminsInvite, models.VendorsView)
	disable := newRole(client, models.VendorsDisable)
	view := newRole(client, models.VendorsView)
	super, err := models.SuperAdminRole(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	for name, roleID := range map[string]int64{"vendors.disable": disable, "super admin": super.ID} {
		_, err := actions.InviteAdminByEmail(client.Context(), actions.InviteAdmin{
			Name: "Eve", Email: name + "@example.com", Phone: "+306900000002", CountryID: actor.CountryID, RoleIDs: []int64{roleID},
		}, actor, actorFor(actor), fraudReason)
		var refused actions.ErrCannotGrant
		if !errors.As(err, &refused) {
			t.Fatalf("%s: err = %v, want ErrCannotGrant", name, err)
		}
		if name == "super admin" && !refused.SuperAdminOnly {
			t.Fatal("the Super admin role was not refused as super admin only")
		}
	}
	client.AssertDatabaseMissing("admins", db.Values{"email": "vendors.disable@example.com"})

	if _, err := actions.InviteAdminByEmail(client.Context(), actions.InviteAdmin{
		Name: "Fay", Email: "fay@example.com", Phone: "+306900000003", CountryID: actor.CountryID, RoleIDs: []int64{view},
	}, actor, actorFor(actor), fraudReason); err != nil {
		t.Fatal(err)
	}
}

func TestTheLastSuperAdminStays(t *testing.T) {
	client := tests.New(t)
	last := admin(client)
	manager := roleAdmin(client, models.AdminsDeactivate, models.AdminsEdit)
	superRole, _ := models.SuperAdminRole(client.Context())
	reason := "Checking the rule"

	if err := actions.DeactivateAdmin(client.Context(), &last, actorFor(manager), reason); !errors.Is(err, actions.ErrLastSuperAdmin) {
		t.Fatalf("deactivate: err = %v", err)
	}
	err := actions.UpdateAdmin(client.Context(), &last, actions.AdminChanges{CountryID: last.CountryID}, manager, actorFor(manager), reason)
	if !errors.Is(err, actions.ErrLastSuperAdmin) {
		t.Fatalf("update: err = %v", err)
	}
	client.AssertDatabaseHas("admin_roles", db.Values{"admin_id": last.ID, "role_id": superRole.ID})
	client.AssertDatabaseHas("admins", db.Values{"id": last.ID, "deactivated_at": nil})

	// With a second super admin, one of them can go, and then the other is the last.
	second := readyAdmin(t, client)
	if err := actions.DeactivateAdmin(client.Context(), &last, actorFor(manager), reason); err != nil {
		t.Fatal(err)
	}
	if err := actions.DeactivateAdmin(client.Context(), &second, actorFor(manager), reason); !errors.Is(err, actions.ErrLastSuperAdmin) {
		t.Fatalf("second: err = %v", err)
	}
}

func TestTwoSuperAdminsCannotRemoveEachOthersRole(t *testing.T) {
	client := tests.New(t)
	first := admin(client)
	second := readyAdmin(t, client)
	superRole, _ := models.SuperAdminRole(client.Context())

	// The first removal leaves one super admin. The second then comes from an admin who is no longer one.
	err := actions.UpdateAdmin(client.Context(), &second, actions.AdminChanges{CountryID: second.CountryID}, first, actorFor(first), "Taking the role away")
	if err != nil {
		t.Fatal(err)
	}
	err = actions.UpdateAdmin(client.Context(), &first, actions.AdminChanges{CountryID: first.CountryID}, second, actorFor(second), "Taking the role back")
	if err == nil {
		t.Fatal("the last super admin lost the role")
	}
	client.AssertDatabaseHas("admin_roles", db.Values{"admin_id": first.ID, "role_id": superRole.ID})
}

func TestDeactivationLogsOutAndReactivationNeedsANewLogin(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	target := readyAdmin(t, client)
	browser := client.NewBrowser()

	adminLogin(t, browser, target)
	browser.WithoutRedirects().Get("/admin").AssertRedirect("/admin/overview")

	if err := actions.DeactivateAdmin(client.Context(), &target, actorFor(boss), "Left the company"); err != nil {
		t.Fatal(err)
	}
	browser.WithoutRedirects().Get("/admin").AssertRedirect("/admin/login")
	client.NewBrowser().Post("/admin/login", map[string][]string{"email": {target.Email}, "password": {"password"}}).
		AssertInvalidMessage("email", "These credentials do not match our records.")
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "admin.deactivated", "subject_id": target.ID, "actor_id": boss.ID})

	client.Travel(2 * time.Second)
	if err := actions.ReactivateAdmin(client.Context(), &target, actorFor(boss), "Back from leave"); err != nil {
		t.Fatal(err)
	}
	client.Travel(2 * time.Second)

	fresh := client.NewBrowser()
	adminLogin(t, fresh, target)
	fresh.WithoutRedirects().Get("/admin").AssertRedirect("/admin/overview")
	browser.WithoutRedirects().Get("/admin").AssertRedirect("/admin/login")
}

func TestResendIsRefusedAfterSetup(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	boss := admin(client)
	done := readyAdmin(t, client)

	if err := actions.ResendInvitation(client.Context(), &done, actorFor(boss), fraudReason); !errors.Is(err, actions.ErrAlreadySetUp) {
		t.Fatalf("err = %v, want ErrAlreadySetUp", err)
	}
	client.AssertDatabaseHas("admins", db.Values{"id": done.ID, "invitation_token_hash": nil})
	emails.AssertNothingSent()

	invited, oldToken := invitedAdmin(t, client)
	if err := actions.ResendInvitation(client.Context(), &invited, actorFor(boss), fraudReason); err != nil {
		t.Fatal(err)
	}
	client.Get("/admin/invitations/" + oldToken).AssertStatus(404).AssertInertia("admin/auth/InvitationExpired")
	client.Get(lastSetupPath(t, emails)).AssertOK().AssertInertia("admin/auth/Invitation")
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "admin.invitation_resent", "subject_id": invited.ID})
}

func TestTheCountryMustBeSupported(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	target := readyAdmin(t, client)
	unsupported := client.Create(factories.Country)

	err := actions.UpdateAdmin(client.Context(), &target, actions.AdminChanges{CountryID: unsupported.ID}, boss, actorFor(boss), "Moving them")
	var invalid *web.InputError
	if !errors.As(err, &invalid) {
		t.Fatalf("err = %v, want a validation error", err)
	}
	client.AssertDatabaseHas("admins", db.Values{"id": target.ID, "country_id": target.CountryID})
}

func TestChangingRolesAndCountryIsAudited(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	target := readyAdmin(t, client)
	superRole, _ := models.SuperAdminRole(client.Context())
	analytics := newRole(client, models.AnalyticsView)
	other := client.Create(factories.Country, func(c *models.Country) { c.Supported = true })

	err := actions.UpdateAdmin(client.Context(), &target, actions.AdminChanges{CountryID: other.ID, RoleIDs: []int64{analytics}}, boss, actorFor(boss), "Moving them to analytics")
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("admin_roles", db.Values{"admin_id": target.ID, "role_id": analytics})
	client.AssertDatabaseMissing("admin_roles", db.Values{"admin_id": target.ID, "role_id": superRole.ID})
	for _, action := range []string{"admin.role_assigned", "admin.role_removed", "admin.country_changed"} {
		client.AssertDatabaseHas("audit_logs", db.Values{"action": action, "subject_id": target.ID, "actor_id": boss.ID})
	}
}

func TestOnlyASuperAdminCanChangeASuperAdminsPhone(t *testing.T) {
	const newPhone = "+306999999999"

	client := tests.New(t)
	target := readyAdmin(t, client, func(a *models.Admin) { a.Phone = new("+306911111111") })
	editor := roleAdmin(client, models.AdminsView, models.AdminsEdit)
	boss := readyAdmin(t, client)
	superRole, _ := models.SuperAdminRole(client.Context())
	keep := []int64{superRole.ID}

	err := actions.UpdateAdmin(client.Context(), &target, actions.AdminChanges{CountryID: target.CountryID, Phone: newPhone, RoleIDs: keep}, editor, actorFor(editor), "Taking over the login")
	if !errors.Is(err, actions.ErrSuperAdminTarget) {
		t.Fatalf("err = %v, want ErrSuperAdminTarget", err)
	}
	client.AssertDatabaseHas("admins", db.Values{"id": target.ID, "phone": "+306911111111"})
	client.AssertDatabaseMissing("audit_logs", db.Values{"action": "admin.phone_changed"})

	other := client.Create(factories.Country, func(c *models.Country) { c.Supported = true })
	err = actions.UpdateAdmin(client.Context(), &target, actions.AdminChanges{CountryID: other.ID, RoleIDs: keep}, editor, actorFor(editor), "Moving them")
	if !errors.Is(err, actions.ErrSuperAdminTarget) {
		t.Fatalf("country err = %v, want ErrSuperAdminTarget", err)
	}
	client.AssertDatabaseHas("admins", db.Values{"id": target.ID, "country_id": target.CountryID})

	err = actions.UpdateAdmin(client.Context(), &target, actions.AdminChanges{CountryID: target.CountryID, Phone: newPhone, RoleIDs: keep}, boss, actorFor(boss), "Their phone was lost")
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("admins", db.Values{"id": target.ID, "phone": newPhone})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "admin.phone_changed", "subject_id": target.ID, "actor_id": boss.ID})
}

func TestChangingAnAdminsPhoneEndsTheirSessions(t *testing.T) {
	client := tests.New(t)
	country := client.Create(factories.Country)
	target := client.Create(factories.Admin, func(a *models.Admin) {
		a.CountryID = country.ID
		a.Phone = new("+306911111111")
	})
	boss := readyAdmin(t, client)

	err := actions.UpdateAdmin(client.Context(), &target, actions.AdminChanges{CountryID: target.CountryID, Phone: "+306999999999"}, boss, actorFor(boss), "Their phone was lost")
	if err != nil {
		t.Fatal(err)
	}
	if stored := client.Find[models.Admin](target.ID); stored.SessionsRevokedAt == nil {
		t.Fatal("sessions_revoked_at was not set")
	}
}
