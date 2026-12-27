// Package reviews holds what a customer does with their own review once it is written: change it, or take it back.
package reviews

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Form is what the customer writes: stars, and optionally text for everyone and a private note for the vendor.
type Form struct {
	Rating      int     `json:"rating"`
	Body        *string `json:"body"`
	PrivateNote *string `json:"private_note"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Rating, rule.Required, rule.Between(1, 5)),
		rule.Field(&f.Body, rule.Max(1000)),
		rule.Field(&f.PrivateNote, rule.Max(1000)),
	)
}

// Input is the form as the actions take it, with blank text left out.
func (f Form) Input() actions.ReviewInput {
	return actions.ReviewInput{Rating: f.Rating, Body: BlankToNil(f.Body), PrivateNote: BlankToNil(f.PrivateNote)}
}

// BlankToNil turns text of only spaces into nothing.
func BlankToNil(text *string) *string {
	if text == nil || strings.TrimSpace(*text) == "" {
		return nil
	}

	return text
}

// VendorPage is where a customer's review shows.
func VendorPage(vendorID int64) string { return fmt.Sprintf("/vendors/%d", vendorID) }

// own is the signed-in user's review. Anyone else's is not found.
func own(r *web.Request) (models.Review, error) {
	return model.Query[models.Review]().
		WhereEq("id", r.PathValue("id")).
		WhereEq("user_id", r.User[models.User]().ID).
		First(r)
}

// PUT /reviews/{id}
func Update(r *web.Request) *web.Response {
	review, err := own(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	err = actions.EditReview(r, *r.User[models.User](), &review, form.Input())
	if errors.Is(err, actions.ErrNotYours) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(VendorPage(review.VendorID)).With("status", lang.Get(r, "Review updated."))
}

// DELETE /reviews/{id}
func Destroy(r *web.Request) *web.Response {
	review, err := own(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.DeleteReview(r, *r.User[models.User](), review); err != nil {
		return web.Fail(err)
	}

	return web.Redirect(VendorPage(review.VendorID)).With("status", lang.Get(r, "Review deleted."))
}
