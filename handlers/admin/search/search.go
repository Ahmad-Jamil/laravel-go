package search

import (
	"strings"
	"unicode/utf8"

	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/web"

	"app/models"
)

type Query struct {
	Q string `json:"q"`
}

// GET /admin/search
//
// One box for an email, a name or an appointment number, in every country. Without a query the page only shows
// the box; a query shorter than 3 characters is refused rather than matching everyone, unless it is an
// appointment number.
func Index(r *web.Request) *web.Response {
	query, err := r.Query[Query]()
	if err != nil {
		return web.Fail(err)
	}

	q := strings.TrimSpace(query.Q)
	problems := map[string]string{}
	var results *models.SearchResult

	switch length := utf8.RuneCountInString(q); {
	case query.Q == "":
	case length < models.MinSearchLength && !models.IsAppointmentNumber(q):
		problems["q"] = lang.Get(r, "Type at least :min characters.", "min", models.MinSearchLength)
	case length > 100:
		problems["q"] = lang.Get(r, "Type at most 100 characters.")
	default:
		found, err := models.AdminSearch(r, q, r.User[models.Admin]().Permissions)
		if err != nil {
			return web.Fail(err)
		}
		results = &found
	}

	return inertia.Render("admin/Search", inertia.Props{"q": q, "results": results, "errors": problems})
}
