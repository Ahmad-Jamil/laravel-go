package feature_test

import (
	"errors"
	"slices"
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

func TestStatusFiltersNeverOverlap(t *testing.T) {
	client := tests.New(t)
	country := client.Create(factories.Country)
	active := directoryUser(t, client, country.ID)
	waiting := directoryUser(t, client, country.ID, func(u *models.User) { u.EmailVerifiedAt = nil })
	blockedVerified := directoryUser(t, client, country.ID, func(u *models.User) { u.BlockedAt = new(client.Now()) })
	blockedWaiting := directoryUser(t, client, country.ID, func(u *models.User) {
		u.EmailVerifiedAt = nil
		u.BlockedAt = new(client.Now())
	})

	want := map[string][]int64{
		models.UserStatusActivated:    {active.ID},
		models.UserStatusNotActivated: {waiting.ID},
		models.UserStatusBlocked:      {blockedWaiting.ID, blockedVerified.ID},
		"":                            {blockedWaiting.ID, blockedVerified.ID, waiting.ID, active.ID},
	}
	for status, ids := range want {
		rows := searchUsers(t, client, models.DirectoryFilter{Country: country.ID, Status: status})
		if got := userIDs(rows); !slices.Equal(got, ids) {
			t.Fatalf("status %q = %v, want %v", status, got, ids)
		}
		for _, row := range rows {
			if status != "" && row.Status != status {
				t.Fatalf("row %d has status %q under the %q filter", row.ID, row.Status, status)
			}
		}
	}

	for _, row := range searchUsers(t, client, models.DirectoryFilter{Country: country.ID}) {
		if row.ID == blockedVerified.ID && row.Status != models.UserStatusBlocked {
			t.Fatalf("a blocked, verified user shows as %q", row.Status)
		}
	}
}

func TestASuspendedUserIsOnlySuspended(t *testing.T) {
	client := tests.New(t)
	country := client.Create(factories.Country)
	active := directoryUser(t, client, country.ID)
	suspended := directoryUser(t, client, country.ID, func(u *models.User) { u.SuspendedAt = new(client.Now()) })
	both := directoryUser(t, client, country.ID, func(u *models.User) {
		u.SuspendedAt = new(client.Now())
		u.BlockedAt = new(client.Now())
	})
	waiting := directoryUser(t, client, country.ID, func(u *models.User) {
		u.EmailVerifiedAt = nil
		u.SuspendedAt = new(client.Now())
	})
	blocked := directoryUser(t, client, country.ID, func(u *models.User) { u.BlockedAt = new(client.Now()) })

	want := map[string][]int64{
		models.UserStatusSuspended: {waiting.ID, both.ID, suspended.ID},
		models.UserStatusActivated: {active.ID},
		models.UserStatusBlocked:   {blocked.ID},
	}
	for status, ids := range want {
		rows := searchUsers(t, client, models.DirectoryFilter{Country: country.ID, Status: status})
		if got := userIDs(rows); !slices.Equal(got, ids) {
			t.Fatalf("status %q = %v, want %v", status, got, ids)
		}
		for _, row := range rows {
			if row.Status != status {
				t.Fatalf("row %d has status %q under the %q filter", row.ID, row.Status, status)
			}
		}
	}

	if got := len(searchUsers(t, client, models.DirectoryFilter{Country: country.ID, Status: models.UserStatusNotActivated})); got != 0 {
		t.Fatalf("a suspended user is listed as not activated: %d rows", got)
	}
	for _, row := range searchUsers(t, client, models.DirectoryFilter{Country: country.ID}) {
		suspendedRow := row.ID == suspended.ID || row.ID == both.ID || row.ID == waiting.ID
		if suspendedRow != (row.Status == models.UserStatusSuspended) {
			t.Fatalf("row %d has status %q", row.ID, row.Status)
		}
	}
	if got := models.UserStatus(true, true, true); got != models.UserStatusSuspended {
		t.Fatalf("suspended and blocked = %q, want suspended", got)
	}
}

func TestSuspendingAndReactivatingMovesTheUserBetweenStatuses(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	country := client.Create(factories.Country)
	user := directoryUser(t, client, country.ID)
	filter := func(status string) []int64 {
		return userIDs(searchUsers(t, client, models.DirectoryFilter{Country: country.ID, Status: status}))
	}

	if got := filter(models.UserStatusActivated); !slices.Equal(got, []int64{user.ID}) {
		t.Fatalf("activated = %v before suspending", got)
	}

	suspend(t, client, boss, user)
	if got := filter(models.UserStatusSuspended); !slices.Equal(got, []int64{user.ID}) {
		t.Fatalf("suspended = %v after suspending", got)
	}
	if got := filter(models.UserStatusActivated); len(got) != 0 {
		t.Fatalf("activated = %v after suspending", got)
	}

	reactivate(t, client, boss, user)
	if got := filter(models.UserStatusActivated); !slices.Equal(got, []int64{user.ID}) {
		t.Fatalf("activated = %v after reactivating", got)
	}
	if got := filter(models.UserStatusSuspended); len(got) != 0 {
		t.Fatalf("suspended = %v after reactivating", got)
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

	users, err := models.SearchUsers(client.Context(), models.DirectoryFilter{Country: country.ID, CreatedBefore: "2027-02-28"}, zone, pagination.Page{Number: 1, Size: 25})
	if err != nil {
		t.Fatal(err)
	}
	if ids := userIDs(users.Items()); len(ids) != 1 || ids[0] != before.ID {
		t.Fatalf("ids = %v, want only %d: 22:00 UTC is already the next day in Nicosia", ids, before.ID)
	}
}

func TestCreatedBeforeIncludesTheWholeChosenDayInTheCountryZone(t *testing.T) {
	zone, err := time.LoadLocation("Asia/Nicosia")
	if err != nil {
		t.Fatal(err)
	}

	for day, want := range map[string]time.Time{
		"2027-03-01": time.Date(2027, 3, 1, 22, 0, 0, 0, time.UTC),
		"2027-04-01": time.Date(2027, 4, 1, 21, 0, 0, 0, time.UTC),
		// Clocks go forward on 2027-03-28: that day is 23 hours long, so the next one starts at 21:00 UTC.
		"2027-03-28": time.Date(2027, 3, 28, 21, 0, 0, 0, time.UTC),
		"2027-03-27": time.Date(2027, 3, 27, 22, 0, 0, 0, time.UTC),
		// Clocks go back on 2027-10-31: 25 hours long.
		"2027-10-31": time.Date(2027, 10, 31, 22, 0, 0, 0, time.UTC),
	} {
		got, err := models.DirectoryFilter{CreatedBefore: day}.CreatedBeforeUTC(zone)
		if err != nil || !got.Equal(want) {
			t.Fatalf("%s = %v, %v, want %v", day, got, err, want)
		}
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
		"status":      {Country: supported.ID, Status: "maybe"},
		"old status":  {Country: supported.ID, Status: "yes"},
		"date":        {Country: supported.ID, CreatedBefore: "yesterday"},
	}
	for name, filter := range cases {
		var problem models.FilterProblem
		if err := filter.Validate(client.Context()); !errors.As(err, &problem) {
			t.Fatalf("%s: err = %v, want a filter problem", name, err)
		}
	}
	if err := (models.DirectoryFilter{Country: supported.ID, Status: models.UserStatusBlocked, CreatedBefore: "2027-03-01"}).Validate(client.Context()); err != nil {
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

func setZone(t *testing.T, client *laraveltest.Client, country int64, zone string) {
	t.Helper()

	if _, err := db.Table("countries").WhereEq("id", country).Update(client.Context(), db.Values{"timezone": zone}); err != nil {
		t.Fatal(err)
	}
}
