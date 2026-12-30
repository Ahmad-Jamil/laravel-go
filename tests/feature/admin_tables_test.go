package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestTheSuperAdminRoleExistsAfterMigrating(t *testing.T) {
	client := tests.New(t)
	client.AssertDatabaseHas("roles", db.Values{"name": "Super admin", "is_super_admin": true})
}

func TestOnlyOneRoleCanBeTheSuperAdminRole(t *testing.T) {
	client := tests.New(t)

	err := db.Table("roles").Insert(client.Context(), db.Values{"name": "Second", "is_super_admin": true})
	if err == nil {
		t.Fatal("a second super admin role was accepted")
	}

	err = db.Table("roles").Insert(client.Context(), db.Values{"name": "Analyst", "is_super_admin": nil})
	if err != nil {
		t.Fatalf("an ordinary role was refused: %v", err)
	}
}

func TestAnAssignedRoleCannotBeDeleted(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	country := client.Create(factories.Country)

	adminID, err := db.Table("admins").InsertGetID(ctx, db.Values{"name": "Ada", "email": "ada@example.test", "country_id": country.ID})
	if err != nil {
		t.Fatal(err)
	}
	roleID, err := db.Table("roles").InsertGetID(ctx, db.Values{"name": "Analyst"})
	if err != nil {
		t.Fatal(err)
	}
	err = db.Table("admin_roles").Insert(ctx, db.Values{"admin_id": adminID, "role_id": roleID, "assigned_at": client.Now()})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := db.Table("roles").WhereEq("id", roleID).Delete(ctx); err == nil {
		t.Fatal("a role that is still assigned was deleted")
	}
}

func TestAdminEmailsAreUnique(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	country := client.Create(factories.Country)

	err := db.Table("admins").Insert(ctx, db.Values{"name": "Ada", "email": "ada@example.test", "country_id": country.ID})
	if err != nil {
		t.Fatal(err)
	}
	err = db.Table("admins").Insert(ctx, db.Values{"name": "Ada 2", "email": "ada@example.test", "country_id": country.ID})
	if err == nil {
		t.Fatal("a second admin with the same email was accepted")
	}
}
