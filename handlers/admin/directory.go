package admin

import (
	"net/url"
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/models"
)

// DirectoryRedirect sends a directory list (users, vendors) to its canonical URL when the one asked for is not:
// the old "activated" and "blocked" parameters become "status", and a missing country becomes the admin's own
// country if it is supported, else the first supported one. Other parameters are kept. The target is always
// path, so no parameter can point the redirect elsewhere. It returns false when the URL is already canonical.
func DirectoryRedirect(r *web.Request, path string, countries []models.Country, vendors bool) (*web.Response, bool) {
	query := r.URL.Query()
	changed := false

	activated, blocked := query.Get("activated"), query.Get("blocked")
	if query.Has("activated") || query.Has("blocked") {
		changed = true
		query.Del("activated")
		query.Del("blocked")

		if query.Get("status") == "" {
			if status := legacyStatus(activated, blocked, vendors); status != "" {
				query.Set("status", status)
			}
		}
	}

	if id, err := strconv.ParseInt(query.Get("country"), 10, 64); err != nil || id <= 0 {
		if fallback := DefaultCountry(r, countries); fallback != 0 {
			query.Set("country", strconv.FormatInt(fallback, 10))
			changed = true
		}
	}

	if !changed {
		return nil, false
	}

	return web.Redirect(path + "?" + query.Encode()), true
}

func legacyStatus(activated, blocked string, vendors bool) string {
	if vendors {
		switch activated {
		case "yes":
			return models.VendorStatusActive
		case "no":
			return models.VendorStatusPending
		}

		return ""
	}

	switch {
	case blocked == "yes":
		return models.UserStatusBlocked
	case activated == "yes":
		return models.UserStatusActivated
	case activated == "no":
		return models.UserStatusNotActivated
	}

	return ""
}

func hasCountry(countries []models.Country, id int64) bool {
	for _, country := range countries {
		if country.ID == id {
			return true
		}
	}

	return false
}

// DefaultCountry is the admin's own country if it is supported, else the first supported one, else 0.
func DefaultCountry(r *web.Request, countries []models.Country) int64 {
	if len(countries) == 0 {
		return 0
	}
	if own := r.User[models.Admin]().CountryID; hasCountry(countries, own) {
		return own
	}

	return countries[0].ID
}

// CountryZone is the time zone of the supported country with this id, or UTC when it has none.
func CountryZone(countries []models.Country, id int64) *time.Location {
	for _, country := range countries {
		if country.ID == id {
			return zoneOf(country)
		}
	}

	return time.UTC
}

// Today is the current date in the zone, as YYYY-MM-DD.
func Today(r *web.Request, zone *time.Location) string {
	return date.Now(r).In(zone).Format(time.DateOnly)
}

// DirectoryQuery is the query string of a list with the filters the admin sent from, for redirecting back to it.
func DirectoryQuery(values map[string]string) string {
	query := url.Values{}
	for key, value := range values {
		if value != "" {
			query.Set(key, value)
		}
	}

	return query.Encode()
}
