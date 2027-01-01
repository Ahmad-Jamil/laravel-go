package actions

import (
	"context"
	"errors"

	laravelauth "go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// ErrResetTooSoon means the user was sent a reset link less than a minute ago, so none was sent.
var ErrResetTooSoon = errors.New("a reset link was sent less than a minute ago")

// SendUserPasswordReset sends the user the same reset email "Forgot password" sends. The admin never sees the
// link or the password. It takes the request because the framework builds the link from it.
func SendUserPasswordReset(r *web.Request, user *models.User, by models.AdminActor) error {
	stored, err := model.Find[models.User](r, user.ID)
	if err != nil {
		return err
	}
	if stored.DeletedAt != nil {
		return ErrUserDeleted
	}

	sent := false
	err = laravelauth.SendResetLinkWith(r, stored.Email, func(ctx context.Context, found *models.User, link string) error {
		return db.Transaction(ctx, func(ctx context.Context) error {
			err := by.Audit(ctx, models.AuditEntry{
				Action: "user.password_reset_sent", SubjectType: "user", SubjectID: &found.ID, CountryID: found.CountryID,
			})
			if err != nil {
				return err
			}
			sent = true

			return mail.To(found).Queue(ctx, laravelauth.ResetPasswordEmail{URL: link})
		})
	})
	if err != nil {
		return err
	}
	if !sent {
		return ErrResetTooSoon
	}

	return nil
}

// EndUserSessions logs the user out on every device: their remember token is forgotten, so no "remember me"
// cookie works, and their rows in the session store are deleted.
func EndUserSessions(ctx context.Context, user *models.User, by models.AdminActor) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := lockedUser(ctx, user.ID); err != nil {
			return err
		}

		if err := ForgetRememberToken(ctx, user.ID); err != nil {
			return err
		}
		if _, err := db.Table("sessions").WhereEq("user_id", user.ID).Delete(ctx); err != nil {
			return err
		}

		return by.Audit(ctx, models.AuditEntry{Action: "user.sessions_ended", SubjectType: "user", SubjectID: &user.ID, CountryID: user.CountryID})
	})
}
