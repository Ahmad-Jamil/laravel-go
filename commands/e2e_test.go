package commands

import "testing"

func TestE2ESeedRunsOnlyInTheTestsOrOnAnE2EDatabase(t *testing.T) {
	cases := []struct {
		env, database string
		want          bool
	}{
		{"testing", "dalil_test_1", true},
		{"local", "dalil_e2e", true},
		{"local", "dalil", false},
		{"local", "dalil_e2e_backup", false},
		{"", "dalil_e2e", false},
		{"staging", "dalil_e2e", false},
		{"production", "dalil_e2e", false},
	}

	for _, c := range cases {
		if got := e2eAllowed(c.env, c.database); got != c.want {
			t.Errorf("e2eAllowed(%q, %q) = %v, want %v", c.env, c.database, got, c.want)
		}
	}
}

func TestDatabaseNameComesFromTheURL(t *testing.T) {
	cases := map[string]string{
		"mysql://root@127.0.0.1:3306/dalil_e2e": "dalil_e2e",
		"mysql://root:pw@db/dalil?charset=utf8": "dalil",
		"sqlite:storage/app/dev.sqlite":         "dev.sqlite",
		"":                                      "",
	}

	for url, want := range cases {
		if got := databaseName(url); got != want {
			t.Errorf("databaseName(%q) = %q, want %q", url, got, want)
		}
	}
}
