package profile

import (
	"context"
	"log/slog"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/locales"
	"app/mails"
	"app/models"
)

const (
	pictureDisk = "public"
	pictureDir  = "profile-pictures"
)

// GET /profile
func Edit(r *web.Request) *web.Response {
	user := r.User[models.User]()

	profile, err := findProfile(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	countries, err := models.SelectableCountries(r, user.CountryID)
	if err != nil {
		return web.Fail(err)
	}

	languages, err := model.Query[models.Language]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	pictureURL, err := pictureURL(r, profile)
	if err != nil {
		return web.Fail(err)
	}

	// The newest request that can still be downloaded, is on its way, or failed and can be asked for again.
	var dataExport *models.DataExport
	latest, err := model.Query[models.DataExport]().
		WhereEq("user_id", user.ID).
		WhereIn("status", []string{models.ExportPending, models.ExportReady, models.ExportFailed}).
		WhereGt("updated_at", date.Now(r).Add(-models.ExportLifetime)).
		OrderByDesc("id").
		First(r)
	switch {
	case err == nil:
		dataExport = &latest
	case !db.IsNotFound(err):
		return web.Fail(err)
	}

	return inertia.Render("profile/Edit", inertia.Props{
		"data_export": dataExport,
		"user":        user,
		"profile":     profile,
		"picture_url": pictureURL,
		"countries":   countries,
		"languages":   languages,
	})
}

// UpdateProfile is the profile form. Optional fields are pointers so an empty
// input clears the stored value.
type UpdateProfile struct {
	Name       string      `json:"name"`
	Email      string      `json:"email" transform:"lowercase"`
	CountryID  int64       `json:"country_id"`
	Phone      *string     `json:"phone"`
	Street     *string     `json:"street"`
	Area       *string     `json:"area"`
	City       *string     `json:"city"`
	PostalCode *string     `json:"postal_code"`
	LanguageID *int64      `json:"language_id"`
	Picture    *web.Upload `json:"picture"`
	// CurrentPassword is asked only when the email changes, so a stolen session cannot take the account over.
	CurrentPassword string `json:"current_password"`
}

func (f *UpdateProfile) Rules(r *web.Request) (validation.Rules, error) {
	user := r.User[models.User]()

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email,
			rule.Required,
			rule.Email,
			rule.Max(255),
			model.Unique[models.User]().Ignore(user),
		),
		rule.Field(&f.CountryID, rule.Required, models.SelectableCountry{Current: user.CountryID}),
		// The country prefix is not typed by the user, so only digits are accepted.
		rule.Field(&f.Phone, rule.Regex(`^[0-9]{4,15}$`), rule.Func(func(ctx context.Context, field validation.Field) error {
			return notABlockedPhone(ctx, field, user.ID, f.CountryID)
		})),
		rule.Field(&f.Street, rule.Max(255)),
		rule.Field(&f.Area, rule.Max(255)),
		rule.Field(&f.City, rule.Max(255)),
		rule.Field(&f.PostalCode, rule.Max(20)),
		rule.Field(&f.LanguageID, model.Exists[models.Language]()),
		rule.Field(&f.Picture, rule.Image, rule.Max(2048)),
		rule.Field(&f.CurrentPassword, rule.When(f.Email != user.Email, rule.Required, auth.CurrentPassword)),
	), nil
}

// notABlockedPhone refuses a phone that a blocked account holds in the same country, so a blocked
// customer cannot start over under another account with the same number.
func notABlockedPhone(ctx context.Context, field validation.Field, userID, countryID int64) error {
	blocked, err := model.Query[models.User]().
		WhereNotNull("blocked_at").
		WhereEq("country_id", countryID).
		WhereNe("id", userID).
		WhereIn("id", db.Table("profiles").Select("user_id").WhereEq("phone", field.String())).
		Exists(ctx)
	if err != nil {
		return err
	}
	if blocked {
		return field.Fail(models.BlockedMessage)
	}

	return nil
}

// POST /profile
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateProfile]()
	if err != nil {
		return web.Fail(err)
	}

	user := r.User[models.User]()

	profile, err := findProfile(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	values := db.Values{
		"phone":       form.Phone,
		"street":      form.Street,
		"area":        form.Area,
		"city":        form.City,
		"postal_code": form.PostalCode,
		"language_id": form.LanguageID,
	}

	var oldPicture *string
	if form.Picture != nil {
		path, err := form.Picture.Store(r, storage.Use(pictureDisk), pictureDir)
		if err != nil {
			return web.Fail(err)
		}

		values["picture_path"] = path
		if profile != nil {
			oldPicture = profile.PicturePath
		}
	}

	// A new email must be verified again.
	emailChanged := form.Email != user.Email
	oldEmail := user.Email

	account := db.Values{
		"name":       form.Name,
		"email":      form.Email,
		"country_id": form.CountryID,
	}
	if emailChanged {
		account["email_verified_at"] = nil
	}

	if err := model.Update(r, user, account); err != nil {
		return web.Fail(err)
	}

	_, _, err = model.UpdateOrCreate[models.Profile](r, db.Values{"user_id": user.ID}, values)
	if err != nil {
		return web.Fail(err)
	}

	// The new picture is saved, so an old file left behind is only an orphan.
	if oldPicture != nil {
		if err := storage.Use(pictureDisk).Delete(r, *oldPicture); err != nil {
			slog.ErrorContext(r, "old profile picture not removed", "path", *oldPicture, "error", err)
		}
	}

	if emailChanged {
		if err := auth.SendVerificationLink(r, user); err != nil {
			return web.Fail(err)
		}
		if err := notifyEmailChanged(r, user, oldEmail, form.Email); err != nil {
			return web.Fail(err)
		}

		return web.RedirectRoute("verification.notice").
			With("status", lang.Get(r, "Your email changed. We've sent a verification link to the new address."))
	}

	// The page that follows is already in the language that was just chosen...
	chosen, err := locales.Preferred(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("profile.edit").With("status", lang.Get(lang.WithLocale(r, chosen), "Profile updated."))
}

// findProfile returns nil when the user has not saved a profile yet.
func findProfile(r *web.Request, userID int64) (*models.Profile, error) {
	profile, err := model.Query[models.Profile]().WhereEq("user_id", userID).First(r)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &profile, nil
}

func pictureURL(r *web.Request, profile *models.Profile) (*string, error) {
	if profile == nil || profile.PicturePath == nil {
		return nil, nil
	}

	url, err := storage.Use(pictureDisk).URL(r, *profile.PicturePath)
	if err != nil {
		return nil, err
	}

	return &url, nil
}

// notifyEmailChanged warns the old address, which still reaches the owner if somebody else changed it.
func notifyEmailChanged(r *web.Request, user *models.User, oldEmail, newEmail string) error {
	return mail.To(mail.Address{Name: user.Name, Email: oldEmail}).Queue(r, mails.EmailChanged{
		Subject:  lang.Get(r, "Your email address was changed"),
		Heading:  lang.Get(r, "Your email address was changed"),
		Line:     lang.Get(r, "The email of your account was changed to :email. If this was not you, contact us right away.", "email", newEmail),
		NewEmail: newEmail,
	})
}
