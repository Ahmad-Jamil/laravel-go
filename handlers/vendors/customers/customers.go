package customers

import (
	"log/slog"

	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Search is how a vendor looks for the person who phoned: a phone with its country, or a name.
// A name only finds the vendor's own customers.
type Search struct {
	CountryID int64  `json:"country_id"`
	Phone     string `json:"phone"`
	Name      string `json:"name"`
}

func (s *Search) Rules() validation.Rules {
	return validation.For(s,
		rule.Field(&s.CountryID, model.Exists[models.Country]()),
		rule.Field(&s.Phone, rule.Regex(`^[0-9]{4,15}$`)),
		rule.Field(&s.Name, rule.Max(100)),
	)
}

// GET /vendor/customers/lookup
func Lookup(r *web.Request) *web.Response {
	vendor, err := models.VendorFor(r, r.User[models.User]().ID)
	if err != nil {
		return web.Fail(err)
	}

	search, err := r.Query[Search]()
	if err != nil {
		return web.Fail(err)
	}

	if search.Phone != "" && search.CountryID == 0 {
		return web.Invalid("country_id", lang.Get(r, "Choose the country of the phone."))
	}

	candidates, err := actions.FindCandidates(r, *vendor, search.CountryID, search.Phone, search.Name)
	if err != nil {
		return web.Fail(err)
	}

	// The phone and name are not logged, only that a vendor looked and what they found.
	slog.InfoContext(r, "customer lookup", "vendor", vendor.ID, "by_phone", search.Phone != "", "found", len(candidates))

	if candidates == nil {
		candidates = []actions.Candidate{}
	}

	return web.JSON(map[string]any{"candidates": candidates})
}
