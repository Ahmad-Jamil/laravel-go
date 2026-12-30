package publicvendors

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Filters are the search box and its options. Empty ones are not applied.
type Filters struct {
	Q        *string `json:"q"`
	Category *int64  `json:"category"`
	Type     *string `json:"type"`
	Area     *string `json:"area"`
	// Sort is "name" (the default) or "rating".
	Sort *string `json:"sort"`
	// Available is "today" or "week": only vendors with a free time that soon, as of their last refresh.
	Available *string `json:"available"`
	// MinRating is the lowest average rating, from 1 to 5, counting published reviews only.
	MinRating *int `json:"min_rating"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Q, rule.Max(100)),
		rule.Field(&f.Category, model.Exists[models.Category]()),
		rule.Field(&f.Type, rule.In(models.VendorTypeIndividual, models.VendorTypeCompany)),
		rule.Field(&f.Area, rule.Max(100)),
		rule.Field(&f.Sort, rule.In(SortName, SortRating)),
		rule.Field(&f.Available, rule.In(AvailableToday, AvailableWeek)),
		rule.Field(&f.MinRating, rule.Between(1, 5)),
	)
}

const (
	AvailableToday = "today"
	AvailableWeek  = "week"

	SortName   = "name"
	SortRating = "rating"

	// A vendor's score in the rating order is its average pulled toward 4 stars as if it had five more reviews of 4, so a
	// single 5-star review does not beat a hundred at 4.8.
	smoothedScore = "(review_sum + 20) / (review_count + 5) desc"
)

// GET /vendors
func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	query, err := search(r, r.User[models.User](), filters)
	if err != nil {
		return web.Fail(err)
	}
	query = query.With("category")
	if filters.Sort != nil && *filters.Sort == SortRating {
		query = query.OrderByRaw(smoothedScore)
	}

	vendors, err := query.
		OrderBy("name").
		OrderBy("id").
		Paginate(r, r.Page(12))
	if err != nil {
		return web.Fail(err)
	}

	categories, err := model.Query[models.Category]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	myArea, err := myArea(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("vendors/Index", inertia.Props{
		"vendors":    vendors.WithQueryString().Map(func(vendor models.Vendor) Card { return CardOf(r, vendor) }),
		"filters":    filters,
		"categories": categories,
		"my_area":    myArea,
	})
}

func search(ctx context.Context, viewer *models.User, filters Filters) (*model.Builder[models.Vendor], error) {
	query := models.ListedVendors(viewer)

	if filters.Q != nil {
		query = query.WhereLike("name", "%"+models.EscapeLike(*filters.Q)+"%", false)
	}
	if filters.Category != nil {
		query = query.WhereEq("category_id", *filters.Category)
	}
	if filters.Type != nil {
		query = query.WhereEq("type", *filters.Type)
	}
	if filters.Area != nil {
		like := "%" + models.EscapeLike(*filters.Area) + "%"
		query = query.WhereGroup(func(q *model.Builder[models.Vendor]) *model.Builder[models.Vendor] {
			return q.WhereLike("area", like, false).OrWhereLike("city", like, false)
		})
	}

	// A value that is not one of the choices is left out, as an unknown sort order is.
	if filters.MinRating != nil && *filters.MinRating >= 1 && *filters.MinRating <= 5 {
		// The average of the published reviews is at least the minimum, and a vendor without reviews has none.
		query = query.WhereRaw("review_count > 0 and review_sum >= ? * review_count", *filters.MinRating)
	}

	if filters.Available != nil && (*filters.Available == AvailableToday || *filters.Available == AvailableWeek) {
		var err error
		if query, err = freeSoon(ctx, query, *filters.Available); err != nil {
			return nil, err
		}
	}

	return query, nil
}

// freeSoon keeps the vendors whose next free time falls today or within the week in their own timezone,
// as stored by the last refresh. A date is compared per timezone, so a vendor in Tokyo and one in
// New York are each judged by their own calendar.
func freeSoon(ctx context.Context, query *model.Builder[models.Vendor], within string) (*model.Builder[models.Vendor], error) {
	zones, err := models.ListedVendors(nil).WhereNotNull("timezone").Distinct().Pluck[string](ctx, "timezone")
	if err != nil {
		return nil, err
	}

	days := 0
	if within == AvailableWeek {
		days = 6
	}

	now := date.Now(ctx)

	return query.WhereEq("booking_enabled", true).WhereNotNull("next_free_on").WhereGroup(func(q *model.Builder[models.Vendor]) *model.Builder[models.Vendor] {
		// A vendor in a zone nobody is in matches nothing, which is what an empty group must do.
		q = q.WhereRaw("1 = 0")
		for _, zone := range zones {
			loc, err := time.LoadLocation(zone)
			if err != nil {
				continue
			}
			last := now.In(loc).AddDate(0, 0, days).Format(time.DateOnly)
			q = q.OrWhereRaw("(timezone = ? and next_free_on <= ?)", zone, last)
		}

		return q
	}), nil
}

func myArea(r *web.Request) (*string, error) {
	user := r.User[models.User]()
	if user == nil {
		return nil, nil
	}

	return models.AreaOf(r, user.ID)
}

// Contact is shown only to signed-in users, and only for a vendor that chose to share it.
type Contact struct {
	Email       string `json:"email"`
	PhonePrefix string `json:"phone_prefix"`
	Phone       string `json:"phone"`
}

// BookableService is a service a customer can choose when booking.
type BookableService struct {
	ID              int64   `json:"id"`
	Name            string  `json:"name"`
	DurationMinutes int     `json:"duration_minutes"`
	PriceCents      *int    `json:"price_cents"`
	Description     *string `json:"description"`
}

// Page is a vendor's public page. The street, postal code, SIN and owner stay private.
type Page struct {
	Card

	Country     string   `json:"country"`
	Description *string  `json:"description"`
	Languages   []string `json:"languages"`
	Services    []string `json:"services"`
	// BookableServices are the active services with their length and price, in the order the vendor added them.
	BookableServices []BookableService `json:"bookable_services"`
	BookingEnabled   bool              `json:"booking_enabled"`
	Paused           bool              `json:"paused"`
	Timezone         *string           `json:"timezone"`
	IsOwn            bool              `json:"is_own"`
	IsFavourite      bool              `json:"is_favourite"`
	Contact          *Contact          `json:"contact"`
	// HasContact tells a guest that signing in would reveal contact details.
	HasContact bool `json:"has_contact"`
	// Reviews are the latest published verified ones, and Breakdown counts their ratings from 1 to 5 star.
	// Community reviews, from people with no appointment, are listed apart and not counted in the rating.
	Reviews          []ReviewItem `json:"reviews"`
	Breakdown        [5]int       `json:"breakdown"`
	CommunityReviews []ReviewItem `json:"community_reviews"`
	// Mine are the signed-in user's own reviews of this vendor, which they may still edit or delete.
	Mine []MineItem `json:"mine"`
	// CanReview says the signed-in user may write a community review; otherwise ReviewRefusal says why, when it can be said.
	CanReview     bool   `json:"can_review"`
	ReviewRefusal string `json:"review_refusal"`
}

// ReviewItem is a published review as the vendor's page shows it. The author is shown as a first name and an initial.
type ReviewItem struct {
	ID        int64      `json:"id"`
	Author    string     `json:"author"` // empty for a customer who has left
	Rating    int        `json:"rating"`
	Body      *string    `json:"body"`
	Reply     *string    `json:"reply"`
	RepliedAt *time.Time `json:"replied_at"`
	CreatedAt time.Time  `json:"created_at"`
}

// MineItem is a review its author may still change. A pending one is not yet shown to anyone else.
type MineItem struct {
	ID          int64   `json:"id"`
	Rating      int     `json:"rating"`
	Body        *string `json:"body"`
	PrivateNote *string `json:"private_note"`
	Verified    bool    `json:"verified"`
	Pending     bool    `json:"pending"`
	Editable    bool    `json:"editable"`
}

const reviewsShown = 20

func itemsOf(found []models.Review) []ReviewItem {
	items := make([]ReviewItem, len(found))
	for i, review := range found {
		items[i] = ReviewItem{ID: review.ID, Rating: review.Rating, Body: review.Body, Reply: review.Reply, RepliedAt: review.RepliedAt, CreatedAt: review.CreatedAt.UTC()}
		if review.User != nil {
			items[i].Author = actions.MaskName(review.User.Name)
		}
	}

	return items
}

func published(vendor models.Vendor) *model.Builder[models.Review] {
	return model.Query[models.Review]().
		WhereEq("vendor_id", vendor.ID).
		WhereEq("status", models.ReviewPublished).
		With("user").
		OrderByDesc("created_at").
		OrderByDesc("id").
		Limit(reviewsShown)
}

func addReviews(r *web.Request, page *Page, vendor models.Vendor) error {
	counts, err := db.Select[struct {
		Rating int `db:"rating"`
		Total  int `db:"total"`
	}](r, "select rating, count(*) as total from reviews where vendor_id = ? and status = ? and appointment_id is not null group by rating", vendor.ID, models.ReviewPublished)
	if err != nil {
		return err
	}
	for _, row := range counts {
		if row.Rating >= 1 && row.Rating <= 5 {
			page.Breakdown[row.Rating-1] = row.Total
		}
	}

	verified, err := published(vendor).WhereNotNull("appointment_id").Get(r)
	if err != nil {
		return err
	}
	community, err := published(vendor).WhereNull("appointment_id").Get(r)
	if err != nil {
		return err
	}
	page.Reviews, page.CommunityReviews, page.Mine = itemsOf(verified), itemsOf(community), []MineItem{}

	user := r.User[models.User]()
	if user == nil || page.IsOwn {
		return nil
	}

	mine, err := model.Query[models.Review]().
		WhereEq("vendor_id", vendor.ID).
		WhereEq("user_id", user.ID).
		WhereNe("status", models.ReviewHidden).
		OrderBy("id").
		Get(r)
	if err != nil {
		return err
	}
	for _, review := range mine {
		page.Mine = append(page.Mine, MineItem{
			ID: review.ID, Rating: review.Rating, Body: review.Body, PrivateNote: review.PrivateNote, Verified: review.Verified(),
			Pending: review.Status == models.ReviewPending, Editable: actions.CanEditReview(r, *user, review),
		})
	}

	switch err := actions.CanReviewVendor(r, *user, vendor); {
	case err == nil:
		page.CanReview = true
	default:
		var refused actions.Refused
		if errors.As(err, &refused) {
			page.ReviewRefusal = lang.Get(r, string(refused))
		} else {
			return err
		}
	}

	return nil
}

// GET /vendors/{vendor}
func Show(r *web.Request) *web.Response {
	vendor, err := models.VisibleVendors(r.User[models.User]()).
		With("category", "country", "languages", "services").
		WhereEq("id", r.PathValue("id")).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	page := pageOf(r, vendor)

	if user := r.User[models.User](); user != nil {
		page.IsFavourite, err = models.IsFavourite(r, user.ID, vendor.ID)
		if err != nil {
			return web.Fail(err)
		}
	}

	if err := addReviews(r, &page, vendor); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("vendors/Show", inertia.Props{"vendor": page})
}

func pageOf(r *web.Request, vendor models.Vendor) Page {
	page := Page{
		Card:           CardOf(r, vendor),
		Description:    vendor.Description,
		BookingEnabled: vendor.BookingEnabled,
		Paused:         vendor.Paused(),
		Timezone:       vendor.Timezone,
		IsOwn:          isOwn(r, vendor),
		HasContact:     vendor.ShowContact,
		Languages:      []string{},
		Services:       []string{},

		BookableServices: []BookableService{},
	}

	if vendor.Country != nil {
		page.Country = vendor.Country.CountryName
	}
	for _, language := range vendor.Languages {
		page.Languages = append(page.Languages, language.Name)
	}
	for _, service := range vendor.Services {
		if !service.Active {
			continue
		}

		page.Services = append(page.Services, service.Name)
		page.BookableServices = append(page.BookableServices, BookableService{
			ID: service.ID, Name: service.Name, DurationMinutes: service.DurationMinutes,
			PriceCents: service.PriceCents, Description: service.Description,
		})
	}

	if vendor.ShowContact && r.User[models.User]() != nil {
		page.Contact = &Contact{Email: vendor.Email, Phone: vendor.Phone}
		if vendor.Country != nil {
			page.Contact.PhonePrefix = vendor.Country.PhoneExtension
		}
	}

	return page
}

func isOwn(r *web.Request, vendor models.Vendor) bool {
	user := r.User[models.User]()

	return user != nil && user.ID == vendor.UserID
}
