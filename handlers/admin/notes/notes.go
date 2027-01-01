// Package notes adds staff notes to users and vendors. There is no update or destroy: notes are append-only.
package notes

import (
	"errors"

	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/admin"
	"app/models"
)

type NoteForm struct {
	Body string `json:"body"`
}

func (f *NoteForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Body, rule.Required, rule.Max(models.MaxNoteLength)))
}

// POST /admin/users/{user}/notes and POST /admin/vendors/{vendor}/notes
func Store(r *web.Request) *web.Response {
	subjectType, subjectID, page, err := subject(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[NoteForm]()
	if err != nil {
		return web.Fail(err)
	}

	err = actions.AddStaffNote(r, subjectType, subjectID, form.Body, admin.Actor(r))
	if errors.Is(err, actions.ErrNoteLength) {
		return web.Invalid("body", lang.Get(r, "Write a note of at most :max characters.", "max", models.MaxNoteLength))
	}
	if err != nil {
		return web.Fail(err)
	}

	return page.With("status", lang.Get(r, "Note added."))
}

// subject is the user or vendor the route names, and its page.
func subject(r *web.Request) (string, int64, *web.Response, error) {
	if r.PathValue("user") != "" {
		user, err := model.FromRoute[models.User](r)

		return models.NoteOnUser, user.ID, web.RedirectRoute("admin.users.show", "user", user.ID), err
	}

	vendor, err := model.FromRoute[models.Vendor](r)

	return models.NoteOnVendor, vendor.ID, web.RedirectRoute("admin.vendors.show", "vendor", vendor.ID), err
}
