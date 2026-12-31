package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestAnAdminWithoutAPasswordCannotLogIn(t *testing.T) {
	now := time.Now()
	admin := models.Admin{}
	if admin.CanLogIn(now) {
		t.Fatal("an admin who did not set up could log in")
	}
	admin.Password = new("hash")
	if !admin.CanLogIn(now) {
		t.Fatal("a ready admin could not log in")
	}
	admin.DeactivatedAt = &now
	if admin.CanLogIn(now) {
		t.Fatal("a deactivated admin could log in")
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
	if !boss.CanLogIn(client.Now()) || !hash.Check("Passw0rd-demo", boss.AuthPassword()) {
		t.Errorf("admin = %+v, want able to log in with Passw0rd-demo", boss)
	}
	client.AssertDatabaseHas("countries", db.Values{"id": boss.CountryID, "country_code": "CY", "supported": true, "timezone": "Asia/Nicosia"})
}
