package seeders

import (
	"testing"
	"time"
)

func TestEveryCountryHasACapitalTimeZoneThatLoads(t *testing.T) {
	if len(countries) != 249 {
		t.Fatalf("want 249 countries, got %d", len(countries))
	}

	seen := map[string]bool{}
	for _, c := range countries {
		if seen[c.code] {
			t.Errorf("%s is listed twice", c.code)
		}
		seen[c.code] = true

		if c.zone == "" || c.zone == "Local" {
			t.Errorf("%s (%s) has no time zone", c.name, c.code)
			continue
		}
		if _, err := time.LoadLocation(c.zone); err != nil {
			t.Errorf("%s (%s): %v", c.name, c.code, err)
		}
	}

	zones := CapitalTimezones()
	for code := range seen {
		if zones[code] == "" {
			t.Errorf("%s has no entry in CapitalTimezones", code)
		}
	}
}

func TestKnownCapitalTimeZones(t *testing.T) {
	zones := CapitalTimezones()
	pins := map[string]string{
		"EG": "Africa/Cairo", "AF": "Asia/Kabul", "US": "America/New_York", "BR": "America/Sao_Paulo",
		"AU": "Australia/Sydney", "RU": "Europe/Moscow", "CY": "Asia/Nicosia", "AI": "America/Anguilla",
		"AQ": "UTC", "IN": "Asia/Kolkata", "GB": "Europe/London", "SA": "Asia/Riyadh",
	}
	for code, want := range pins {
		if zones[code] != want {
			t.Errorf("%s: want %s, got %s", code, want, zones[code])
		}
	}
}
