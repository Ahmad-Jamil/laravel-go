// Package reviewreports is the admin's queue of reviews that vendors reported.
package reviewreports

import (
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/admin"
	"app/models"
)

// Item is one open report with the review it is about.
type Item struct {
	ID         int64     `json:"id"`
	Reason     string    `json:"reason"`
	Details    *string   `json:"details"`
	Vendor     string    `json:"vendor"`
	Author     string    `json:"author"`
	Verified   bool      `json:"verified"`
	Rating     int       `json:"rating"`
	Body       *string   `json:"body"`
	Reply      *string   `json:"reply"`
	ReportedAt time.Time `json:"reported_at"`
}

// GET /admin/review-reports
func Index(r *web.Request) *web.Response {
	reports, err := model.Query[models.ReviewReport]().
		WhereEq("status", models.ReportOpen).
		With("review").
		OrderBy("created_at").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	items := make([]Item, 0, len(reports))
	for _, report := range reports {
		review, err := model.Query[models.Review]().WhereEq("id", report.ReviewID).With("user", "vendor").First(r)
		if err != nil {
			return web.Fail(err)
		}

		item := Item{
			ID: report.ID, Reason: report.Reason, Details: report.Details, Vendor: review.Vendor.Name, Verified: review.Verified(),
			Rating: review.Rating, Body: review.Body, Reply: review.Reply, ReportedAt: report.CreatedAt.UTC(),
		}
		if review.User != nil {
			item.Author = review.User.Name
		}
		items = append(items, item)
	}

	return inertia.Render("admin/ReviewReports", inertia.Props{"reports": items})
}

// Form is the admin's decision: hide the review, with a reason that is kept, or keep it.
type Form struct {
	Decision string `json:"decision"`
	Reason   string `json:"reason"`
}

const (
	Hide = "hide"
	Keep = "keep"
)

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Decision, rule.Required, rule.In(Hide, Keep)),
		rule.Field(&f.Reason, rule.Max(500)),
	)
}

// PUT /admin/review-reports/{id}
func Update(r *web.Request) *web.Response {
	report, err := model.Query[models.ReviewReport]().
		WhereEq("id", r.PathValue("id")).
		WhereEq("status", models.ReportOpen).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Decision == Hide && form.Reason == "" {
		return web.Invalid("reason", lang.Get(r, "Say why the review is hidden."))
	}

	review, err := model.Query[models.Review]().WhereEq("id", report.ReviewID).First(r)
	if err != nil {
		return web.Fail(err)
	}

	err = actions.DecideReport(r, &report, &review, form.Decision == Hide, form.Reason, admin.Actor(r))
	if err != nil {
		return web.Fail(err)
	}

	message := "Review kept."
	if form.Decision == Hide {
		message = "Review hidden."
	}

	return web.RedirectRoute("admin.review-reports.index").With("status", lang.Get(r, message))
}
