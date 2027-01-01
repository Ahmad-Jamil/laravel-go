package vendors

import (
	"context"
	"errors"
	"slices"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/appointments"
	"app/handlers/vendors/verification"
	"app/models"
)

const upcomingShown = 5

const (
	logoDisk = "public"
	logoDir  = "vendor-logos"
)

// GET /vendor
func Show(r *web.Request) *web.Response {
	vendor, err := models.VendorWithRelations(r, r.User[models.User]().ID)
	if err != nil {
		return web.Fail(err)
	}

	logoURL, err := logoURL(r, vendor)
	if err != nil {
		return web.Fail(err)
	}

	upcoming, err := upcomingBookings(r, vendor)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("vendor/Show", inertia.Props{
		"vendor":         vendor,
		"logo_url":       logoURL,
		"upcoming":       upcoming[:min(len(upcoming), upcomingShown)],
		"upcoming_total": len(upcoming),
	})
}

// upcomingBookings lists what customers have booked with an active vendor, soonest first.
func upcomingBookings(r *web.Request, vendor *models.Vendor) ([]appointments.Item, error) {
	if vendor == nil || vendor.Status != models.VendorStatusActive {
		return []appointments.Item{}, nil
	}

	upcoming, _, err := appointments.Lists(r,
		func() *model.Builder[models.Appointment] {
			return model.Query[models.Appointment]().WhereEq("vendor_id", vendor.ID)
		},
		func(a models.Appointment) string { return a.CustomerName() },
	)
	if upcoming == nil {
		upcoming = []appointments.Item{}
	}

	return upcoming, err
}

// GET /vendor/create
func Create(r *web.Request) *web.Response {
	vendor, err := models.VendorWithRelations(r, r.User[models.User]().ID)
	if err != nil {
		return web.Fail(err)
	}
	if vendor != nil {
		return web.RedirectRoute("vendor.show")
	}

	return renderForm(r, "vendor/Create", nil)
}

// GET /vendor/edit
func Edit(r *web.Request) *web.Response {
	vendor, err := models.VendorWithRelations(r, r.User[models.User]().ID)
	if err != nil {
		return web.Fail(err)
	}
	if vendor == nil {
		return web.RedirectRoute("vendor.create")
	}

	return renderForm(r, "vendor/Edit", vendor)
}

func renderForm(r *web.Request, component string, vendor *models.Vendor) *web.Response {
	categories, err := models.EnabledCategories(r)
	if err != nil {
		return web.Fail(err)
	}

	var current *int64
	if vendor != nil {
		current = &vendor.CountryID

		// A vendor keeps the category it has even if that one was disabled since.
		if !slices.ContainsFunc(categories, func(c models.Category) bool { return c.ID == vendor.CategoryID }) {
			own, err := model.Query[models.Category]().Find(r, vendor.CategoryID)
			if err != nil {
				return web.Fail(err)
			}
			categories = append(categories, own)
		}
	}
	countries, err := models.SelectableCountries(r, current)
	if err != nil {
		return web.Fail(err)
	}

	languages, err := model.Query[models.Language]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	logoURL, err := logoURL(r, vendor)
	if err != nil {
		return web.Fail(err)
	}

	props := inertia.Props{
		"vendor":     vendor,
		"logo_url":   logoURL,
		"categories": categories,
		"countries":  countries,
		"languages":  languages,
	}
	if vendor != nil {
		props["sin_masked"] = vendor.MaskedSIN()
	}

	return inertia.Render(component, props)
}

// VendorForm is the register and update form. Status and owner are never
// taken from the request.
type VendorForm struct {
	Name        string      `json:"name"`
	Type        string      `json:"type"`
	CategoryID  int64       `json:"category_id"`
	CountryID   int64       `json:"country_id"`
	Email       string      `json:"email" transform:"lowercase"`
	Phone       string      `json:"phone"`
	Street      *string     `json:"street"`
	Area        *string     `json:"area"`
	City        *string     `json:"city"`
	PostalCode  *string     `json:"postal_code"`
	SIN         *string     `json:"sin"`
	ClearSIN    bool        `json:"clear_sin"`
	LanguageIDs []int64     `json:"language_ids"`
	Description *string     `json:"description"`
	Services    []string    `json:"services"`
	Logo        *web.Upload `json:"logo"`
}

func (f *VendorForm) Rules(r *web.Request) (validation.Rules, error) {
	existing, err := models.VendorWithRelations(r, r.User[models.User]().ID)
	if err != nil {
		return validation.Rules{}, err
	}

	unique := model.Unique[models.Vendor]()
	var current, currentCategory *int64
	if existing != nil {
		unique = unique.Ignore(existing)
		current = &existing.CountryID
		currentCategory = &existing.CategoryID
	}

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Type, rule.Required, rule.In(models.VendorTypeIndividual, models.VendorTypeCompany)),
		rule.Field(&f.CategoryID, rule.Required, models.EnabledCategory{Current: currentCategory}),
		rule.Field(&f.CountryID, rule.Required, models.SelectableCountry{Current: current}),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), unique),
		// The country prefix is not typed by the user, so only digits are accepted.
		rule.Field(&f.Phone, rule.Required, rule.Regex(`^[0-9]{4,15}$`)),
		rule.Field(&f.Street, rule.Max(255)),
		rule.Field(&f.Area, rule.Max(255)),
		rule.Field(&f.City, rule.Max(255)),
		rule.Field(&f.PostalCode, rule.Max(20)),
		rule.Field(&f.SIN, rule.Max(20)),
		rule.Field(&f.LanguageIDs, rule.Required, rule.Max(20), rule.Each(model.Exists[models.Language]())),
		rule.Field(&f.Description, rule.Max(2000)),
		rule.Field(&f.Services, rule.Max(20), rule.Each(rule.Required, rule.Max(100))),
		rule.Field(&f.Logo, rule.Image, rule.Max(2048)),
	), nil
}

// POST /vendor
func Store(r *web.Request) *web.Response {
	user := r.User[models.User]()

	existing, err := models.VendorWithRelations(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if existing != nil {
		return web.RedirectRoute("vendor.show")
	}

	form, err := r.Validate[VendorForm]()
	if err != nil {
		return web.Fail(err)
	}

	logoPath, err := storeLogo(r, form.Logo)
	if err != nil {
		return web.Fail(err)
	}

	vendor := models.Vendor{
		UserID:      user.ID,
		CategoryID:  form.CategoryID,
		CountryID:   form.CountryID,
		Name:        form.Name,
		Type:        form.Type,
		Email:       form.Email,
		Phone:       form.Phone,
		Street:      form.Street,
		Area:        form.Area,
		City:        form.City,
		PostalCode:  form.PostalCode,
		Description: form.Description,
		LogoPath:    logoPath,
	}
	if form.SIN != nil && !form.ClearSIN {
		vendor.SIN = new(crypt.NewEncrypted(*form.SIN))
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := lockEnabledCategory(ctx, form.CategoryID, nil); err != nil {
			return err
		}

		if err := model.Create(ctx, &vendor); err != nil {
			return err
		}

		if _, err := model.Sync(ctx, &vendor, "languages", form.LanguageIDs); err != nil {
			return err
		}

		return vendor.SetServices(ctx, form.Services)
	})
	if err != nil {
		deleteFile(r, logoPath)
		if errors.Is(err, errCategoryUnavailable) {
			return web.Invalid("category_id", lang.Get(r, models.UnavailableCategoryMessage))
		}
		return web.Fail(err)
	}

	if err := verification.Send(r, &vendor); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("vendor.show").
		With("status", lang.Get(r, "Vendor registered. Verify :email to activate it.", "email", vendor.Email))
}

// POST /vendor/update
func Update(r *web.Request) *web.Response {
	vendor, err := models.VendorWithRelations(r, r.User[models.User]().ID)
	if err != nil {
		return web.Fail(err)
	}
	if vendor == nil {
		return web.RedirectRoute("vendor.create")
	}

	form, err := r.Validate[VendorForm]()
	if err != nil {
		return web.Fail(err)
	}

	values := db.Values{
		"category_id": form.CategoryID,
		"country_id":  form.CountryID,
		"name":        form.Name,
		"type":        form.Type,
		"email":       form.Email,
		"phone":       form.Phone,
		"street":      form.Street,
		"area":        form.Area,
		"city":        form.City,
		"postal_code": form.PostalCode,
		"description": form.Description,
	}

	// An empty SIN input keeps the stored value.
	switch {
	case form.ClearSIN:
		values["sin"] = nil
	case form.SIN != nil:
		values["sin"] = *form.SIN
	}

	// A new business email must be verified again, which deactivates the vendor.
	emailChanged := form.Email != vendor.Email
	if emailChanged {
		values["email_verified_at"] = nil
		if vendor.Status == models.VendorStatusActive {
			values["status"] = models.VendorStatusPending
		}
	}

	oldLogo := vendor.LogoPath
	newLogo, err := storeLogo(r, form.Logo)
	if err != nil {
		return web.Fail(err)
	}
	if newLogo != nil {
		values["logo_path"] = *newLogo
	}

	previousCategory := vendor.CategoryID

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := lockEnabledCategory(ctx, form.CategoryID, &previousCategory); err != nil {
			return err
		}

		if err := model.Update(ctx, vendor, values); err != nil {
			return err
		}

		if _, err := model.Sync(ctx, vendor, "languages", form.LanguageIDs); err != nil {
			return err
		}

		return vendor.SetServices(ctx, form.Services)
	})
	if err != nil {
		deleteFile(r, newLogo)
		if errors.Is(err, errCategoryUnavailable) {
			return web.Invalid("category_id", lang.Get(r, models.UnavailableCategoryMessage))
		}
		return web.Fail(err)
	}

	if newLogo != nil {
		deleteFile(r, oldLogo)
	}

	if emailChanged {
		if err := verification.Send(r, vendor); err != nil {
			return web.Fail(err)
		}

		return web.RedirectRoute("vendor.show").
			With("status", lang.Get(r, "Vendor updated. Verify :email to activate it again.", "email", vendor.Email))
	}

	return web.RedirectRoute("vendor.show").With("status", lang.Get(r, "Vendor updated."))
}

var errCategoryUnavailable = errors.New("the category is not enabled")

// lockEnabledCategory takes a shared lock on the category and checks it is still enabled. Disabling a category
// locks the same row before it counts vendors, so a vendor cannot join a category while it is being disabled.
// A vendor that already has the category is left alone.
func lockEnabledCategory(ctx context.Context, id int64, current *int64) error {
	if current != nil && *current == id {
		return nil
	}

	category, err := model.Query[models.Category]().SharedLock().Find(ctx, id)
	if err != nil {
		return err
	}
	if !category.Enabled {
		return errCategoryUnavailable
	}

	return nil
}

func storeLogo(r *web.Request, logo *web.Upload) (*string, error) {
	if logo == nil {
		return nil, nil
	}

	path, err := logo.Store(r, storage.Use(logoDisk), logoDir)
	if err != nil {
		return nil, err
	}

	return &path, nil
}

// deleteFile removes a stored logo. A failure only leaves an orphaned file, so
// it must not fail a request whose database changes already succeeded.
func deleteFile(ctx context.Context, path *string) {
	if path == nil {
		return
	}

	_ = storage.Use(logoDisk).Delete(ctx, *path)
}

func logoURL(r *web.Request, vendor *models.Vendor) (*string, error) {
	if vendor == nil || vendor.LogoPath == nil {
		return nil, nil
	}

	url, err := storage.Use(logoDisk).URL(r, *vendor.LogoPath)
	if err != nil {
		return nil, err
	}

	return &url, nil
}
