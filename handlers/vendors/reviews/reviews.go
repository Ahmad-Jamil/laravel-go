// Package reviews is the vendor's feedback page: what customers wrote, including the private notes meant for the vendor.
package reviews

import (
	"database/sql"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Item is one published review as its vendor reads it.
type Item struct {
	ID          int64      `json:"id"`
	Author      string     `json:"author"`
	Verified    bool       `json:"verified"`
	Rating      int        `json:"rating"`
	Body        *string    `json:"body"`
	PrivateNote *string    `json:"private_note"`
	Reply       *string    `json:"reply"`
	RepliedAt   *time.Time `json:"replied_at"`
	Reported    bool       `json:"reported"`
	CreatedAt   time.Time  `json:"created_at"`
}

// Own is the signed-in user's vendor. Only an active vendor reaches these pages.
func Own(r *web.Request) (models.Vendor, error) {
	vendor, err := models.VendorFor(r, r.User[models.User]().ID)
	if err != nil {
		return models.Vendor{}, err
	}
	if vendor == nil {
		return models.Vendor{}, sql.ErrNoRows
	}

	return *vendor, nil
}

// GET /vendor/reviews
func Index(r *web.Request) *web.Response {
	vendor, err := Own(r)
	if err != nil {
		return web.Fail(err)
	}

	found, err := model.Query[models.Review]().
		WhereEq("vendor_id", vendor.ID).
		WhereEq("status", models.ReviewPublished).
		With("user").
		OrderByDesc("created_at").
		OrderByDesc("id").
		Limit(200).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	reported := map[int64]bool{}
	if len(found) > 0 {
		ids := make([]int64, len(found))
		for i, review := range found {
			ids[i] = review.ID
		}

		reports, err := model.Query[models.ReviewReport]().WhereIn("review_id", ids).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		for _, report := range reports {
			reported[report.ReviewID] = true
		}
	}

	items := make([]Item, len(found))
	for i, review := range found {
		items[i] = Item{
			ID: review.ID, Verified: review.Verified(), Rating: review.Rating, Body: review.Body, PrivateNote: review.PrivateNote,
			Reply: review.Reply, RepliedAt: review.RepliedAt, Reported: reported[review.ID], CreatedAt: review.CreatedAt.UTC(),
		}
		if review.User != nil {
			items[i].Author = actions.MaskName(review.User.Name)
		}
	}

	return inertia.Render("vendor/Reviews", inertia.Props{
		"reviews":      items,
		"rating":       vendor.Rating(),
		"review_count": vendor.ReviewCount,
	})
}
