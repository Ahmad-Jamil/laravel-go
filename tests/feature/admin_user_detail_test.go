package feature_test

import (
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func userPage(id int64) string { return fmt.Sprintf("/admin/users/%d", id) }

func withPhone(t *testing.T, client *laraveltest.Client, user models.User, phone string) {
	t.Helper()

	profile := models.Profile{UserID: user.ID, Phone: &phone}
	if err := model.Create(client.Context(), &profile); err != nil {
		t.Fatal(err)
	}
}

func TestUserPageShowsTheUsersData(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.UsersView)
	country := client.Create(factories.Country)
	user := directoryUser(t, client, country.ID, func(u *models.User) { u.BlockedAt = new(client.Now()) })
	vendor := availableVendor(t, client)
	db.Table("vendors").WhereEq("id", vendor.ID).Update(client.Context(), db.Values{"user_id": user.ID})
	bookedFor(t, client, vendor, user, "2027-03-08T07:00:00Z")
	bookedFor(t, client, vendor, user, "2027-03-08T09:00:00Z")
	review := models.Review{VendorID: vendor.ID, UserID: &user.ID, Rating: 5, Status: "published"}
	if err := model.Create(client.Context(), &review); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.UserLastLogin{UserID: user.ID, LastLoginAt: client.Now(), LoginPlatform: "web"}); err != nil {
		t.Fatal(err)
	}

	actingAdmin(client, &staff).Get(userPage(user.ID)).AssertOK().
		AssertInertia("admin/users/Show").
		AssertProp("person.id", user.ID).
		AssertProp("person.name", user.Name).
		AssertProp("person.country", country.CountryName).
		AssertProp("person.appointments.booked", 2).
		AssertProp("person.reviews", 1).
		AssertProp("person.vendor_id", vendor.ID).
		AssertProp("person.no_show_limit", models.NoShowLimit).
		AssertProp("person.no_shows", 0).
		AssertPropMissing("person.password")
}

func TestUserPageMasksContactWithoutThePermission(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.UsersView)
	user := directoryUser(t, client, client.Create(factories.Country).ID, func(u *models.User) { u.Email = "jane@example.com" })
	withPhone(t, client, user, "+35799123456")

	page := actingAdmin(client, &staff).Get(userPage(user.ID)).AssertOK().
		AssertProp("person.email", "j***@example.com").
		AssertProp("person.revealed", false)
	if body := page.Body; containsAny(body, "jane@example.com", "99123456") {
		t.Fatalf("the response leaks contact data: %s", body)
	}
	client.AssertDatabaseMissing("audit_logs", db.Values{"action": "user.contact_viewed"})
}

func TestUserPageRevealsContactAndAuditsIt(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.UsersView, models.UsersViewContact)
	user := directoryUser(t, client, client.Create(factories.Country).ID, func(u *models.User) { u.Email = "jane@example.com" })
	withPhone(t, client, user, "+35799123456")

	actingAdmin(client, &staff).Get(userPage(user.ID)).AssertOK().
		AssertProp("person.email", "jane@example.com").
		AssertProp("person.phone", "+35799123456").
		AssertProp("person.revealed", true)

	client.AssertDatabaseHas("audit_logs", db.Values{
		"action": "user.contact_viewed", "actor_type": "admin", "actor_id": staff.ID,
		"subject_type": "user", "subject_id": user.ID,
	})
}

func TestUserPageForADeletedUser(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.UsersView, models.UsersViewContact)
	user := directoryUser(t, client, client.Create(factories.Country).ID, func(u *models.User) {
		u.Email = "deleted-1@deleted.invalid"
		u.DeletedAt = new(client.Now())
	})

	actingAdmin(client, &staff).Get(userPage(user.ID)).AssertOK().
		AssertProp("person.id", user.ID).
		AssertProp("person.phone", nil).
		AssertProp("person.email", "d***@deleted.invalid")
	client.AssertDatabaseMissing("audit_logs", db.Values{"action": "user.contact_viewed"})
}

func TestUserPageForAUserWithNothing(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.UsersView, models.UsersViewContact)
	user := client.Create(factories.User, func(u *models.User) { u.EmailVerifiedAt = nil })

	actingAdmin(client, &staff).Get(userPage(user.ID)).AssertOK().
		AssertProp("person.country", "").
		AssertProp("person.email_verified_at", nil).
		AssertProp("person.last_login_at", nil).
		AssertProp("person.vendor_id", nil).
		AssertProp("person.reviews", 0).
		AssertPropCount("person.appointments", 0)
}

func TestUnknownUserIsNotFound(t *testing.T) {
	client := tests.New(t)
	staff := roleAdmin(client, models.UsersView)

	actingAdmin(client, &staff).Get(userPage(999999)).AssertNotFound()
}

func containsAny(body string, needles ...string) bool {
	for _, needle := range needles {
		if strings.Contains(body, needle) {
			return true
		}
	}

	return false
}
