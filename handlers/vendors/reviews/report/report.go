package report

import (
	"errors"
	"net/http"

	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/reviews"
	vendorreviews "app/handlers/vendors/reviews"
	"app/models"
)

// Form is why the vendor reports a review.
type Form struct {
	Reason  string  `json:"reason"`
	Details *string `json:"details"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reason, rule.Required, rule.In(models.ReportAbusive, models.ReportNotAboutThem, models.ReportFake, models.ReportOther)),
		rule.Field(&f.Details, rule.Max(1000)),
	)
}

// POST /vendor/reviews/{id}/report sends a review to an admin, who may hide it. The vendor cannot take it down.
func Store(r *web.Request) *web.Response {
	vendor, err := vendorreviews.Own(r)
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

	err = actions.ReportReview(r, *r.User[models.User](), review, form.Reason, reviews.BlankToNil(form.Details))
	if errors.Is(err, actions.ErrAlreadyReported) {
		return web.Invalid("reason", lang.Get(r, "You have already reported this review."))
	}
	if errors.Is(err, actions.ErrNotYours) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("vendor.reviews.index").With("status", lang.Get(r, "Thank you. An admin will look at this review."))
}
