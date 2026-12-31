package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAnAdminWithoutTwoFactorCannotLogIn(t *testing.T) {
	now := time.Now()
	admin := models.Admin{Password: new("hash")}
	if admin.CanLogIn(now) {
		t.Fatal("an admin without 2FA could log in")
	}
	admin.TwoFactorConfirmedAt = &now
	if !admin.CanLogIn(now) {
		t.Fatal("a ready admin could not log in")
	}
	admin.DeactivatedAt = &now
	if admin.CanLogIn(now) {
		t.Fatal("a deactivated admin could log in")
	}
}

func TestTheTwoFactorSecretIsStoredEncrypted(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	country := client.Create(factories.Country)
	admin := client.Create(factories.Admin, func(a *models.Admin) { a.CountryID = country.ID })

	raw, err := db.Table("admins").WhereEq("id", admin.ID).Value[string](ctx, "two_factor_secret")
	if err != nil {
		t.Fatal(err)
	}
	if raw == factories.AdminTOTPSecret {
		t.Fatal("the two-factor secret was stored in plain text")
	}

	found, err := model.Find[models.Admin](ctx, admin.ID)
	if err != nil {
		t.Fatal(err)
	}
	if found.TwoFactorSecret == nil || found.TwoFactorSecret.Value != factories.AdminTOTPSecret {
		t.Fatalf("the secret did not decrypt: %+v", found.TwoFactorSecret)
	}
}

func TestAuditWritesARow(t *testing.T) {
	client := tests.New(t)
	id := int64(7)

	err := models.Audit(client.Context(), models.AuditEntry{
		ActorType: models.AuditActorCLI, Action: "admin.created_by_cli",
		SubjectType: "admin", SubjectID: &id, Changes: map[string]any{"role": "Super admin"},
	})
	if err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("audit_logs", db.Values{"action": "admin.created_by_cli", "subject_type": "admin", "subject_id": id, "actor_type": "cli"})
}

func TestTheDemoSeedCreatesALoginReadyAdmin(t *testing.T) {
	client := tests.New(t)
	client.Seed("countries", "languages", "categories", "demo")

	boss, err := model.Query[models.Admin]().WhereEq("email", "admin@example.test").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if boss.TwoFactorConfirmedAt == nil || !boss.CanLogIn(client.Now()) {
		t.Errorf("admin = %+v, want two-factor confirmed and able to log in", boss)
	}
	client.AssertDatabaseHas("countries", db.Values{"id": boss.CountryID, "country_code": "CY", "supported": true, "timezone": "Asia/Nicosia"})
}
