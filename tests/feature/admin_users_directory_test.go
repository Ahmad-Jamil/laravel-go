package feature_test

import (
	"errors"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/pagination"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func directoryUser(t *testing.T, client *laraveltest.Client, country int64, edit ...func(*models.User)) models.User {
	t.Helper()

	user := client.Create(factories.User, edit...)
	countryOf(t, client, user, country)

	return user
}

func searchUsers(t *testing.T, client *laraveltest.Client, f models.DirectoryFilter) []models.UserRow {
	t.Helper()

	users, err := models.SearchUsers(client.Context(), f, time.UTC, pagination.Page{Number: 1, Size: 25})
	if err != nil {
		t.Fatal(err)
	}

	return users.Items()
}

func userIDs(rows []models.UserRow) []int64 {
	ids := []int64{}
	for _, row := range rows {
		ids = append(ids, row.ID)
	}

	return ids
}

func TestUsersAreListedForOneCountryOnly(t *testing.T) {
	client := tests.New(t)
	supportAllCountries(t, client)
	here, there := client.Create(factories.Country), client.Create(factories.Country)
	supportAllCountries(t, client)
	mine := directoryUser(t, client, here.ID)
	directoryUser(t, client, there.ID)

	rows := searchUsers(t, client, models.DirectoryFilter{Country: here.ID})
	if ids := userIDs(rows); len(ids) != 1 || ids[0] != mine.ID {
		t.Fatalf("ids = %v, want only %d", ids, mine.ID)
	}
}

func TestActivatedAndNotActivatedFilters(t *testing.T) {
	client := tests.New(t)
	country := client.Create(factories.Country)
	active := directoryUser(t, client, country.ID)
	waiting := directoryUser(t, client, country.ID, func(u *models.User) { u.EmailVerifiedAt = nil })

	if ids := userIDs(searchUsers(t, client, models.DirectoryFilter{Country: country.ID, Activated: "yes"})); len(ids) != 1 || ids[0] != active.ID {
		t.Fatalf("activated = %v", ids)
	}
	if ids := userIDs(searchUsers(t, client, models.DirectoryFilter{Country: country.ID, Activated: "no"})); len(ids) != 1 || ids[0] != waiting.ID {
		t.Fatalf("not activated = %v", ids)
	}
	if rows := searchUsers(t, client, models.DirectoryFilter{Country: country.ID}); len(rows) != 2 {
		t.Fatalf("both = %d", len(rows))
	}
}

func TestBlockedFilter(t *testing.T) {
	client := tests.New(t)
	country := client.Create(factories.Country)
	blocked := directoryUser(t, client, country.ID, func(u *models.User) { u.BlockedAt = new(client.Now()) })
	directoryUser(t, client, country.ID)

	if ids := userIDs(searchUsers(t, client, models.DirectoryFilter{Country: country.ID, Blocked: "yes"})); len(ids) != 1 || ids[0] != blocked.ID {
		t.Fatalf("blocked = %v", ids)
	}
	if rows := searchUsers(t, client, models.DirectoryFilter{Country: country.ID, Blocked: "no"}); len(rows) != 1 || rows[0].ID == blocked.ID {
		t.Fatalf("not blocked = %v", userIDs(rows))
	}
}

func TestCreatedBeforeUsesTheAdminsDay(t *testing.T) {
	client := tests.New(t)
	country := client.Create(factories.Country)
	zone, err := time.LoadLocation("Asia/Nicosia")
	if err != nil {
		t.Fatal(err)
	}
	before := directoryUser(t, client, country.ID)
	after := directoryUser(t, client, country.ID)
	for id, at := range map[int64]time.Time{
		before.ID: time.Date(2027, 2, 28, 21, 59, 0, 0, time.UTC),
		after.ID:  time.Date(2027, 2, 28, 22, 0, 0, 0, time.UTC),
	} {
		if _, err := db.Table("users").WhereEq("id", id).Update(client.Context(), db.Values{"created_at": at}); err != nil {
			t.Fatal(err)
		}
	}

	users, err := models.SearchUsers(client.Context(), models.DirectoryFilter{Country: country.ID, CreatedBefore: "2027-03-01"}, zone, pagination.Page{Number: 1, Size: 25})
	if err != nil {
		t.Fatal(err)
	}
	if ids := userIDs(users.Items()); len(ids) != 1 || ids[0] != before.ID {
		t.Fatalf("ids = %v, want only %d: 22:00 UTC is already 2027-03-01 in Nicosia", ids, before.ID)
	}
}

func TestCreatedBeforeIsTheStartOfTheAdminsDay(t *testing.T) {
	zone, err := time.LoadLocation("Asia/Nicosia")
	if err != nil {
		t.Fatal(err)
	}

	winter, err := models.DirectoryFilter{CreatedBefore: "2027-03-01"}.CreatedBeforeUTC(zone)
	if err != nil || !winter.Equal(time.Date(2027, 2, 28, 22, 0, 0, 0, time.UTC)) {
		t.Fatalf("winter = %v, %v", winter, err)
	}
	summer, err := models.DirectoryFilter{CreatedBefore: "2027-04-01"}.CreatedBeforeUTC(zone)
	if err != nil || !summer.Equal(time.Date(2027, 3, 31, 21, 0, 0, 0, time.UTC)) {
		t.Fatalf("summer = %v, %v", summer, err)
	}
	none, err := models.DirectoryFilter{}.CreatedBeforeUTC(zone)
	if err != nil || none != nil {
		t.Fatalf("none = %v, %v", none, err)
	}
}

func TestSearchByNameOrEmailPrefixTreatsWildcardsLiterally(t *testing.T) {
	client := tests.New(t)
	country := client.Create(factories.Country)
	jane := directoryUser(t, client, country.ID, func(u *models.User) { u.Name = "Jane Doe"; u.Email = "jane@example.com" })
	percent := directoryUser(t, client, country.ID, func(u *models.User) { u.Name = "100% Fun"; u.Email = "fun@example.com" })

	for search, want := range map[string]int64{"jane": jane.ID, "JANE@exa": jane.ID, "ane D": jane.ID, "%": percent.ID} {
		if ids := userIDs(searchUsers(t, client, models.DirectoryFilter{Country: country.ID, Search: search})); len(ids) != 1 || ids[0] != want {
			t.Fatalf("search %q = %v, want only %d", search, ids, want)
		}
	}
	if ids := userIDs(searchUsers(t, client, models.DirectoryFilter{Country: country.ID, Search: "xample"})); len(ids) != 0 {
		t.Fatalf("an email is matched by its start only, got %v", ids)
	}
	if ids := userIDs(searchUsers(t, client, models.DirectoryFilter{Country: country.ID, Search: "_"})); len(ids) != 0 {
		t.Fatalf("underscore is a wildcard: %v", ids)
	}
}

func TestDeletedUsersAndUsersWithoutCountryAreLeftOut(t *testing.T) {
	client := tests.New(t)
	country := client.Create(factories.Country)
	kept := directoryUser(t, client, country.ID)
	gone := directoryUser(t, client, country.ID, func(u *models.User) { u.Name = "Deleted account" })
	if _, err := db.Table("users").WhereEq("id", gone.ID).Update(client.Context(), db.Values{"deleted_at": client.Now()}); err != nil {
		t.Fatal(err)
	}
	client.Create(factories.User)

	filter := models.DirectoryFilter{Country: country.ID}
	if ids := userIDs(searchUsers(t, client, filter)); len(ids) != 1 || ids[0] != kept.ID {
		t.Fatalf("ids = %v", ids)
	}
	filter.Search = "Deleted"
	if ids := searchUsers(t, client, filter); len(ids) != 0 {
		t.Fatalf("a deleted user was found: %v", ids)
	}
}

func TestDirectoryFilterValidation(t *testing.T) {
	client := tests.New(t)
	supported := client.Create(factories.Country)
	unsupported := client.Create(factories.Country)
	if _, err := db.Table("countries").WhereEq("id", unsupported.ID).Update(client.Context(), db.Values{"supported": false}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Table("countries").WhereEq("id", supported.ID).Update(client.Context(), db.Values{"supported": true}); err != nil {
		t.Fatal(err)
	}

	cases := map[string]models.DirectoryFilter{
		"no country":  {},
		"unsupported": {Country: unsupported.ID},
		"activated":   {Country: supported.ID, Activated: "maybe"},
		"blocked":     {Country: supported.ID, Blocked: "x"},
		"date":        {Country: supported.ID, CreatedBefore: "yesterday"},
	}
	for name, filter := range cases {
		var problem models.FilterProblem
		if err := filter.Validate(client.Context()); !errors.As(err, &problem) {
			t.Fatalf("%s: err = %v, want a filter problem", name, err)
		}
	}
	if err := (models.DirectoryFilter{Country: supported.ID, Activated: "yes", CreatedBefore: "2027-03-01"}).Validate(client.Context()); err != nil {
		t.Fatalf("valid filter: %v", err)
	}
}

func TestMaskEmail(t *testing.T) {
	for email, want := range map[string]string{"jane@example.com": "j***@example.com", "j@example.com": "j***@example.com", "nope": "***", "": "***", "@x.com": "***"} {
		if got := models.MaskEmail(email); got != want {
			t.Errorf("MaskEmail(%q) = %q, want %q", email, got, want)
		}
	}
}

func dbUnsupport(client *laraveltest.Client, id int64) (int64, error) {
	return db.Table("countries").WhereEq("id", id).Update(client.Context(), db.Values{"supported": false})
}
