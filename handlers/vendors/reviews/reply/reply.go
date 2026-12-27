package reply

import (
	"errors"
	"net/http"

	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/vendors/reviews"
	"app/models"
)

// Form is the vendor's answer to a review.
type Form struct {
	Reply string `json:"reply"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reply, rule.Required, rule.Max(1000)))
}

// PUT /vendor/reviews/{id}/reply answers a review once. A vendor can neither edit nor delete a review or its reply.
func Update(r *web.Request) *web.Response {
	vendor, err := reviews.Own(r)
	if err != nil {
		return web.Fail(err)
	}

	review, err := model.Query[models.Review]().
		WhereEq("id", r.PathValue("id")).
		WhereEq("vendor_id", vendor.ID).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	err = actions.ReplyToReview(r, &review, form.Reply)
	if errors.Is(err, actions.ErrAlreadyAnswered) {
		return web.Invalid("reply", lang.Get(r, "You have already replied to this review."))
	}
	if errors.Is(err, actions.ErrNotYours) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("vendor.reviews.index").With("status", lang.Get(r, "Reply sent."))
}
