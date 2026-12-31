package admin

import (
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/lang"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// ConfirmForm is what a critical action posts: why, and a fresh emailed code unless one was just confirmed.
type ConfirmForm struct {
	Reason string `json:"reason"`
	Code   string `json:"code"`
}

func (f *ConfirmForm) Rules(r *web.Request) (validation.Rules, error) {
	code := []validation.Rule{rule.Max(32)}
	if !Confirmed(r) {
		code = append(code, rule.Required)
	}

	return validation.For(f,
		rule.Field(&f.Reason, rule.Required, rule.Min(10), rule.Max(1000)),
		rule.Field(&f.Code, code...),
	), nil
}

// Confirm reads "reason" and "code" from the request body for a critical action and returns the reason.
// The code is the one last emailed to the admin (POST /admin/confirmation-code), and it is used up. A good code is
// remembered for ConfirmationWindow. A problem comes back as a validation error on "reason" or "code".
func Confirm(r *web.Request) (string, error) {
	form, err := r.Validate[ConfirmForm]()
	if err != nil {
		return "", err
	}

	if !Confirmed(r) {
		if err := checkCode(r, form.Code); err != nil {
			return "", err
		}
	}

	return form.Reason, nil
}

func checkCode(r *web.Request, code string) error {
	current := *r.User[models.Admin]()
	actor := Actor(r)
	subject := models.AuditEntry{SubjectType: "admin", SubjectID: &current.ID, CountryID: &current.CountryID}

	err := actions.CheckAdminCode(r, &current, code)
	switch {
	case err == nil:
		r.Session().Put(confirmedAt, date.Now(r).Unix())

		subject.Action = "admin.reauthenticated"

		return actor.Audit(r, subject)
	case errors.Is(err, actions.ErrAdminCode):
		subject.Action = "admin.two_factor_failed"
		if err := actor.Audit(r, subject); err != nil {
			return err
		}

		return invalidCode(lang.Get(r, "The code is not valid."))
	}

	if locked, ok := errors.AsType[actions.ErrAdminLocked](err); ok {
		return invalidCode(lang.Get(r, locked.Error(), "minutes", locked.Minutes(date.Now(r))))
	}

	return err
}

func invalidCode(message string) error {
	var invalid validation.Errors
	invalid.Add("code", message)

	return &web.InputError{Fields: invalid}
}
