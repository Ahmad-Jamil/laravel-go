package users

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/admin"
	"app/models"
)

const perPage = 25

// GET /admin/users
//
// One country's users, narrowed by the filters. Without a supported country the page renders only the
// picker and the problem, never every user.
func Index(r *web.Request) *web.Response {
	filter, err := r.Query[models.DirectoryFilter]()
	if err != nil {
		return web.Fail(err)
	}

	countries, err := models.SupportedCountries(r)
	if err != nil {
		return web.Fail(err)
	}

	problems := map[string]string{}
	rows := []models.UserRow{}

	var users any
	if err := filter.Validate(r); err != nil {
		var problem models.FilterProblem
		if !errors.As(err, &problem) {
			return web.Fail(err)
		}
		for field, messages := range problem.Errors.All() {
			problems[field] = messages[0]
		}
	} else {
		paginator, err := models.SearchUsers(r, filter, admin.Zone(r), r.Page(perPage))
		if err != nil {
			return web.Fail(err)
		}
		users = paginator.WithQueryString()
	}

	if users == nil {
		users = rows
	}

	return inertia.Render("admin/users/Index", inertia.Props{
		"users":     users,
		"filters":   filter,
		"countries": countries,
		"zone":      admin.Zone(r).String(),
		"errors":    problems,
	})
}

// GET /admin/users/{user}
//
// One user's data. An admin who may view contact details sees them in full, and each such page load is audited.
// The page names the user "person": "admin" is the logged-in admin shared by the layout.
func Show(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	actor := admin.Actor(r)
	reveal := r.User[models.Admin]().Permissions.Has(models.UsersViewContact) && user.DeletedAt == nil

	person, err := models.LoadUserDetail(r, user.ID, reveal)
	if err != nil {
		return web.Fail(err)
	}

	person.Notes, err = models.StaffNotesFor(r, models.NoteOnUser, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	if person.Revealed {
		err := actor.Audit(r, models.AuditEntry{Action: "user.contact_viewed", SubjectType: "user", SubjectID: &user.ID})
		if err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("admin/users/Show", inertia.Props{"person": person})
}
