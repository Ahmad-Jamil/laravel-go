package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/tests"
)

func deleteAccountForm(password string) map[string]string {
	return map[string]string{"password": password}
}

func TestGuestsCannotDeleteAnAccount(t *testing.T) {
	client := tests.New(t)

	client.DeleteJSON("/account", deleteAccountForm("password")).AssertUnauthorized()
}

func TestUsersCanDeleteTheirAccount(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)

	client.ActingAs(&user).DeleteJSON("/account", deleteAccountForm("password")).
		AssertRedirect("/").
		AssertGuest()

	client.AssertDatabaseMissing("users", db.Values{"id": user.ID})
	client.AssertDatabaseHas("users", db.Values{"id": other.ID})
}

func TestDeletingAnAccountRequiresTheCurrentPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).DeleteJSON("/account", deleteAccountForm("wrong")).
		AssertInvalid("password")

	client.AssertDatabaseHas("users", db.Values{"id": user.ID})
}

func TestUnverifiedUsersCanDeleteTheirAccount(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).DeleteJSON("/account", deleteAccountForm("password")).AssertGuest()

	client.AssertDatabaseMissing("users", db.Values{"id": user.ID})
}

func TestDeletingAnAccountRemovesItsDataAndFiles(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	user := client.Create(factories.User)
	country := client.Create(factories.Country)
	fx := newVendorFixtures(client)

	client.ActingAs(&user).
		Upload("/profile", profileForm(user, country.ID), webtest.FakeImage("picture", "me.png", 64, 64))
	client.ActingAs(&user).
		Upload("/vendor", fx.form("biz@example.com"), webtest.FakeImage("logo", "logo.png", 64, 64))
	picture := storedPicture(t, client, user.ID)
	vendor := findVendor(t, client, user.ID)

	client.ActingAs(&user).DeleteJSON("/account", deleteAccountForm("password")).AssertGuest()

	client.AssertDatabaseMissing("profiles", db.Values{"user_id": user.ID})
	client.AssertDatabaseMissing("vendors", db.Values{"id": vendor.ID})
	client.AssertDatabaseMissing("vendor_language", db.Values{"vendor_id": vendor.ID})
	client.AssertDatabaseMissing("user_last_login", db.Values{"user_id": user.ID})
	client.Disk("public").AssertMissing(picture)
	client.Disk("public").AssertMissing(*vendor.LogoPath)
}
