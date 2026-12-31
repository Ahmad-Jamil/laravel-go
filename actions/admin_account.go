package actions

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/lang"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/mails"
	"app/models"
)

// PasswordResetWindow is how long a forgot-password link works.
const PasswordResetWindow = 60 * time.Minute

// dummyPassword gives the forgot-password form for an unknown email the same work as one for a real admin.
const dummyPassword = "not-a-real-password"

// ChangeAdminPassword sets a new password for an admin who gives the current password and a code, and ends their
// other sessions. It leaves a validation error on "current_password" or "code" when one is wrong. On success
// admin.SessionsRevokedAt is the moment the other sessions ended, and the caller keeps its own session alive by
// logging it in at that moment.
func ChangeAdminPassword(ctx context.Context, admin *models.Admin, current, code, next string, by models.AdminActor) error {
	if !hash.Check(current, admin.AuthPassword()) {
		if err := RecordAdminFailure(ctx, admin); err != nil {
			return err
		}

		return fieldError(ctx, "current_password", "The password is not correct.")
	}
	if err := checkOwnCode(ctx, admin, code, by); err != nil {
		return err
	}

	hashed, err := hash.Make(ctx, next)
	if err != nil {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := model.Query[models.Admin]().WhereEq("id", admin.ID).Update(ctx, db.Values{"password": hashed}); err != nil {
			return err
		}
		admin.Password = &hashed

		if err := RevokeAdminSessions(ctx, admin, sessionsEnd(ctx)); err != nil {
			return err
		}

		return auditAdmin(ctx, by, admin, "admin.password_changed", "")
	})
}

// RegenerateRecoveryCodes replaces every recovery code and returns the new ones in plain text.
func RegenerateRecoveryCodes(ctx context.Context, admin *models.Admin, code string, by models.AdminActor) ([]string, error) {
	if err := checkOwnCode(ctx, admin, code, by); err != nil {
		return nil, err
	}

	plain, hashed, err := NewRecoveryCodes()
	if err != nil {
		return nil, err
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		_, err := model.Query[models.Admin]().WhereEq("id", admin.ID).
			Update(ctx, db.Values{"two_factor_recovery_codes": crypt.NewEncrypted(hashed)})
		if err != nil {
			return err
		}
		admin.TwoFactorRecoveryCodes = new(crypt.NewEncrypted(hashed))

		return auditAdmin(ctx, by, admin, "admin.recovery_codes_regenerated", "")
	})
	if err != nil {
		return nil, err
	}

	return plain, nil
}

// EndOtherAdminSessions logs the admin out on every device that logged in before now. On success
// admin.SessionsRevokedAt is that moment.
func EndOtherAdminSessions(ctx context.Context, admin *models.Admin, by models.AdminActor) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := RevokeAdminSessions(ctx, admin, sessionsEnd(ctx)); err != nil {
			return err
		}

		return by.Audit(ctx, models.AuditEntry{
			Action: "admin.sessions_ended", SubjectType: "admin", SubjectID: &admin.ID, CountryID: &admin.CountryID,
			Changes: map[string]any{"own": true},
		})
	})
}

// checkOwnCode checks a TOTP or recovery code. A wrong or locked code comes back as a validation error on "code".
func checkOwnCode(ctx context.Context, admin *models.Admin, code string, by models.AdminActor) error {
	err := CheckAdminCode(ctx, admin, code)

	if errors.Is(err, ErrAdminCode) {
		if err := auditAdmin(ctx, by, admin, "admin.two_factor_failed", ""); err != nil {
			return err
		}

		return fieldError(ctx, "code", ErrAdminCode.Error())
	}
	if locked, ok := errors.AsType[ErrAdminLocked](err); ok {
		var invalid validation.Errors
		invalid.Add("code", lang.Get(ctx, locked.Error(), "minutes", locked.Minutes(date.Now(ctx))))

		return &web.InputError{Fields: invalid}
	}

	return err
}

// SendAdminPasswordReset emails a reset link to an admin who can log in. Anyone else gets nothing and no error,
// and takes as long, so the answer does not tell which emails belong to admins.
func SendAdminPasswordReset(ctx context.Context, email string) error {
	admin, err := model.Query[models.Admin]().WhereEq("email", strings.ToLower(strings.TrimSpace(email))).First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return err
	}

	if db.IsNotFound(err) || !admin.CanLogIn(date.Now(ctx)) {
		_, err := hash.Make(ctx, dummyPassword)

		return err
	}

	token, err := issueToken(ctx, &admin, PasswordResetWindow, db.Values{})
	if err != nil {
		return err
	}
	link, err := urls.Route(ctx, "admin.password.reset", "token", token)
	if err != nil {
		return err
	}

	app := config.From(ctx).App.Name

	return mail.To(admin).Queue(ctx, mails.AdminPasswordReset{
		Subject:  lang.Get(ctx, "Reset your :app admin password", "app", app),
		Heading:  lang.Get(ctx, "Reset your password"),
		Greeting: lang.Get(ctx, "Hello :name,", "name", admin.Name),
		Intro:    lang.Get(ctx, "Someone asked to reset the password of your :app admin account. If it was you, choose a new password. You will need a code from your authenticator app.", "app", app),
		Button:   lang.Get(ctx, "Reset my password"),
		URL:      link,
		Expiry:   lang.Get(ctx, "The link works for :minutes minutes. If you did not ask for it, ignore this email.", "minutes", int(PasswordResetWindow.Minutes())),
		Fallback: lang.Get(ctx, "If the button does not work, copy this address into your browser:"),
	})
}

// FindPasswordReset returns the admin whose unexpired reset link matches token and who can still log in, or db
// not-found. An invitation link never matches, because an admin who is not set up cannot log in.
func FindPasswordReset(ctx context.Context, token string) (models.Admin, error) {
	admin, err := model.Query[models.Admin]().
		WhereEq("invitation_token_hash", InvitationTokenHash(token)).
		WhereGt("invitation_expires_at", date.Now(ctx)).
		First(ctx)
	if err != nil {
		return models.Admin{}, err
	}
	if !admin.CanLogIn(date.Now(ctx)) {
		return models.Admin{}, &db.NotFoundError{Table: "admins"}
	}

	return admin, nil
}

// ResetAdminPassword sets the new password when the code is right, uses up the link and ends every session.
// A wrong code counts a failure and leaves a validation error on "code". A link that stopped working gives db
// not-found.
func ResetAdminPassword(ctx context.Context, admin *models.Admin, password, code string, ip string) error {
	if admin.InvitationTokenHash == nil {
		return &db.NotFoundError{Table: "admins"}
	}
	tokenHash := *admin.InvitationTokenHash

	by := models.AdminActor{AdminID: admin.ID, IP: ip}
	if err := checkOwnCode(ctx, admin, code, by); err != nil {
		return err
	}

	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		// The conditions make the update the single use of the link, even when two requests race.
		updated, err := model.Query[models.Admin]().
			WhereEq("id", admin.ID).
			WhereEq("invitation_token_hash", tokenHash).
			WhereGt("invitation_expires_at", date.Now(ctx)).
			Update(ctx, db.Values{
				"password":              hashed,
				"invitation_token_hash": nil,
				"invitation_expires_at": nil,
				"sessions_revoked_at":   sessionsEnd(ctx),
			})
		if err != nil {
			return err
		}
		if updated == 0 {
			return &db.NotFoundError{Table: "admins"}
		}
		admin.Password = &hashed

		return auditAdmin(ctx, by, admin, "admin.password_reset", "")
	})
}

// alertSuperAdmins tells every active super admin that the admin was locked out, at most once an hour for
// each locked admin. The time is in the zone of the super admin's own country.
func alertSuperAdmins(ctx context.Context, locked models.Admin) error {
	if _, err := rate.Attempt(ctx, "admin-locked-mail:"+locked.AuthIdentifier(), rate.PerHour(1)); err != nil {
		if _, tooMany := errors.AsType[*rate.TooManyAttemptsError](err); tooMany {
			return nil
		}

		return err
	}

	ids, err := activeSuperAdmins(ctx).OrderBy("admins.id").Pluck[int64](ctx, "admins.id")
	if err != nil || len(ids) == 0 {
		return err
	}
	recipients, err := model.Query[models.Admin]().WhereIn("id", ids).OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}

	link, err := urls.Route(ctx, "admin.admins.show", "admin", locked.ID)
	if err != nil {
		return err
	}

	for _, recipient := range recipients {
		zone := time.UTC
		if country, err := model.Find[models.Country](ctx, recipient.CountryID); err == nil && country.Timezone != nil {
			if loaded, err := time.LoadLocation(*country.Timezone); err == nil {
				zone = loaded
			}
		}
		at := date.Now(ctx).In(zone)

		err := mail.To(recipient).Queue(ctx, mails.AdminLocked{
			Subject:  lang.Get(ctx, "An admin account was locked"),
			Heading:  lang.Get(ctx, "An admin account was locked"),
			Greeting: lang.Get(ctx, "Hello :name,", "name", recipient.Name),
			Intro: lang.Get(ctx, ":admin (:email) was locked out after too many failed attempts, at :time (:zone).",
				"admin", locked.Name, "email", locked.Email, "time", at.Format("2006-01-02 15:04"), "zone", at.Format("MST")),
			Button:   lang.Get(ctx, "Open the admin page"),
			URL:      link,
			Fallback: lang.Get(ctx, "If the button does not work, copy this address into your browser:"),
		})
		if err != nil {
			return err
		}
	}

	return nil
}
