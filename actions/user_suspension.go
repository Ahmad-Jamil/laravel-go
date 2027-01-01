package actions

import (
	"context"
	"errors"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/locales"
	"app/mails"
	"app/models"
)

const (
	MinSuspensionReason = 3
	MaxSuspensionReason = 500
)

var (
	ErrAlreadySuspended = errors.New("the user is already suspended")
	ErrNotSuspended     = errors.New("the user is not suspended")
	ErrUserDeleted      = errors.New("the user deleted their account")
	// ErrSuspensionReason means the reason is shorter than MinSuspensionReason or longer than MaxSuspensionReason.
	ErrSuspensionReason = errors.New("the suspension reason has the wrong length")
)

// SuspendUser keeps the user out until an admin reactivates them: they cannot log in, their remember token is
// forgotten, and an open session ends on its next request (auth.RejectBlocked). The user is emailed a fixed text;
// the reason is kept for admins only. It leaves a no-show block as it is.
func SuspendUser(ctx context.Context, user *models.User, reason string, by models.AdminActor) error {
	if err := checkSuspensionReason(reason); err != nil {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		stored, err := lockedUser(ctx, user.ID)
		if err != nil {
			return err
		}
		if stored.SuspendedAt != nil {
			return ErrAlreadySuspended
		}

		now := date.Now(ctx)
		err = model.Update(ctx, user, db.Values{
			"suspended_at":     now,
			"suspended_by":     by.AdminID,
			"suspended_reason": reason,
			"remember_token":   nil,
		})
		if err != nil {
			return err
		}

		err = by.Audit(ctx, models.AuditEntry{
			Action: "user.suspended", SubjectType: "user", SubjectID: &user.ID, CountryID: user.CountryID, Reason: &reason,
		})
		if err != nil {
			return err
		}

		ctx, err = userLocale(ctx, user.ID)
		if err != nil {
			return err
		}

		return mail.To(user).Queue(ctx, mails.AccountSuspended{
			Subject: lang.Get(ctx, "Your account has been suspended"),
			Heading: lang.Get(ctx, "Your account has been suspended"),
			Line:    lang.Get(ctx, models.SuspendedMessage),
		})
	})
}

// ReactivateUser ends the suspension and emails the user. A no-show block stays: unblocking is separate.
func ReactivateUser(ctx context.Context, user *models.User, reason string, by models.AdminActor) error {
	if err := checkSuspensionReason(reason); err != nil {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		stored, err := lockedUser(ctx, user.ID)
		if err != nil {
			return err
		}
		if stored.SuspendedAt == nil {
			return ErrNotSuspended
		}

		err = model.Update(ctx, user, db.Values{"suspended_at": nil, "suspended_by": nil, "suspended_reason": nil})
		if err != nil {
			return err
		}

		err = by.Audit(ctx, models.AuditEntry{
			Action: "user.reactivated", SubjectType: "user", SubjectID: &user.ID, CountryID: user.CountryID, Reason: &reason,
		})
		if err != nil {
			return err
		}

		ctx, err = userLocale(ctx, user.ID)
		if err != nil {
			return err
		}

		return mail.To(user).Queue(ctx, mails.AccountReactivated{
			Subject: lang.Get(ctx, "Your account works again"),
			Heading: lang.Get(ctx, "Your account works again"),
			Line:    lang.Get(ctx, "Your account is no longer suspended. You can log in again."),
		})
	})
}

func checkSuspensionReason(reason string) error {
	if n := utf8.RuneCountInString(reason); n < MinSuspensionReason || n > MaxSuspensionReason {
		return ErrSuspensionReason
	}

	return nil
}

// lockedUser reads the user for update, refusing one who deleted their account.
func lockedUser(ctx context.Context, id int64) (models.User, error) {
	stored, err := model.Query[models.User]().LockForUpdate().Find(ctx, id)
	if err != nil {
		return stored, err
	}
	if stored.DeletedAt != nil {
		return stored, ErrUserDeleted
	}

	return stored, nil
}

// userLocale is ctx in the language the user chose, for what is sent to them.
func userLocale(ctx context.Context, userID int64) (context.Context, error) {
	code, err := locales.Preferred(ctx, userID)
	if err != nil {
		return ctx, err
	}

	return lang.WithLocale(ctx, code), nil
}
