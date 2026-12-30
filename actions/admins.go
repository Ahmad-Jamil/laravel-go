package actions

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"math"
	"strings"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

const (
	// InvitationWindow is how long an admin has to open the setup link.
	InvitationWindow = 48 * time.Hour
	// MaxAdminFailures wrong passwords or codes in a row lock the admin out for AdminLockout.
	MaxAdminFailures = 10
	AdminLockout     = 15 * time.Minute
)

var (
	ErrAdminEmailTaken  = errors.New("an admin with this email already exists")
	ErrAdminCredentials = errors.New("These credentials do not match our records.")
	ErrAdminCode        = errors.New("The code is not valid.")
)

// ErrAdminLocked is returned while too many failed logins keep the admin out.
type ErrAdminLocked struct{ Until time.Time }

func (ErrAdminLocked) Error() string {
	return "Too many failed attempts. Try again in :minutes minutes."
}

// Minutes is how many minutes are left at now, rounded up.
func (e ErrAdminLocked) Minutes(now time.Time) int {
	return max(1, int(math.Ceil(e.Until.Sub(now).Minutes())))
}

type NewAdmin struct {
	Name      string
	Email     string
	CountryID int64
	InvitedBy *int64
}

// CreateAdmin stores the admin with a fresh invitation and returns the plain token, which is never stored.
// The email is lower-cased.
func CreateAdmin(ctx context.Context, input NewAdmin) (models.Admin, string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return models.Admin{}, "", err
	}
	token := base64.RawURLEncoding.EncodeToString(raw)

	now := date.Now(ctx)
	admin := models.Admin{
		Name:                input.Name,
		Email:               strings.ToLower(input.Email),
		CountryID:           input.CountryID,
		InvitedBy:           input.InvitedBy,
		InvitationTokenHash: new(InvitationTokenHash(token)),
		InvitationExpiresAt: new(now.Add(InvitationWindow)),
	}

	if err := model.Create(ctx, &admin); err != nil {
		if db.IsUniqueViolation(err) {
			return models.Admin{}, "", ErrAdminEmailTaken
		}

		return models.Admin{}, "", err
	}

	return admin, token, nil
}

// InvitationTokenHash is how an invitation token is stored: SHA-256 as hex.
func InvitationTokenHash(token string) string {
	sum := sha256.Sum256([]byte(token))

	return hex.EncodeToString(sum[:])
}

// FindInvitation returns the admin whose unexpired invitation matches token, or db not-found.
func FindInvitation(ctx context.Context, token string) (models.Admin, error) {
	return model.Query[models.Admin]().
		WhereEq("invitation_token_hash", InvitationTokenHash(token)).
		WhereGt("invitation_expires_at", date.Now(ctx)).
		First(ctx)
}

// AcceptInvitation saves the password hash, the encrypted secret, two_factor_confirmed_at and the hashed
// recovery codes, and clears the invitation. It returns the plain recovery codes.
func AcceptInvitation(ctx context.Context, admin *models.Admin, password, secret string) ([]string, error) {
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return nil, err
	}

	plain, hashedCodes, err := NewRecoveryCodes()
	if err != nil {
		return nil, err
	}

	if admin.InvitationTokenHash == nil {
		return nil, &db.NotFoundError{Table: "admins"}
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		// The conditions make the update the single use of the link, even when two requests race.
		updated, err := model.Query[models.Admin]().
			WhereEq("id", admin.ID).
			WhereEq("invitation_token_hash", *admin.InvitationTokenHash).
			WhereGt("invitation_expires_at", date.Now(ctx)).
			Update(ctx, db.Values{
				"password":                  hashed,
				"two_factor_secret":         crypt.NewEncrypted(secret),
				"two_factor_recovery_codes": crypt.NewEncrypted(hashedCodes),
				"two_factor_confirmed_at":   date.Now(ctx),
				"invitation_token_hash":     nil,
				"invitation_expires_at":     nil,
			})
		if err != nil {
			return err
		}
		if updated == 0 {
			return &db.NotFoundError{Table: "admins"}
		}

		for _, action := range []string{"admin.invitation_accepted", "admin.two_factor_enrolled"} {
			err := models.Audit(ctx, models.AuditEntry{
				ActorType:   models.AuditActorAdmin,
				ActorID:     &admin.ID,
				Action:      action,
				SubjectType: "admin",
				SubjectID:   &admin.ID,
				CountryID:   &admin.CountryID,
			})
			if err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return plain, nil
}

// CheckAdminPassword finds the admin by lower-cased email and checks the password. A missing admin, an admin who
// cannot log in, or a wrong password give ErrAdminCredentials. A wrong password counts a failure (RecordAdminFailure).
// A locked admin gives ErrAdminLocked, even with the right password.
func CheckAdminPassword(ctx context.Context, email, password string) (*models.Admin, error) {
	admin, err := model.Query[models.Admin]().WhereEq("email", strings.ToLower(email)).First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return nil, err
	}

	now := date.Now(ctx)
	if admin.CanLogIn(now) && admin.LockedAt(now) {
		return nil, ErrAdminLocked{Until: *admin.LockedUntil}
	}

	// CheckLogin does the work of a real check for a missing hash, so the time taken doesn't tell whether the
	// email belongs to an admin.
	if !hash.From(ctx).CheckLogin(password, admin.AuthPassword()) {
		if admin.ID != 0 && admin.CanLogIn(now) {
			if err := RecordAdminFailure(ctx, &admin); err != nil {
				return nil, err
			}
		}

		return nil, ErrAdminCredentials
	}
	if !admin.CanLogIn(now) {
		return nil, ErrAdminCredentials
	}

	return &admin, nil
}

// CheckAdminCode accepts a TOTP code, or a recovery code (which it consumes). A wrong code counts a failure and
// gives ErrAdminCode. A locked admin gives ErrAdminLocked, and one who can no longer log in ErrAdminCredentials.
// The admin is reloaded, so a lock-out or deactivation since the password step counts.
func CheckAdminCode(ctx context.Context, admin *models.Admin, code string) error {
	code = strings.TrimSpace(code)

	err := db.Transaction(ctx, func(ctx context.Context) error {
		// The row lock makes a recovery code single-use even when two requests send it at once.
		fresh, err := model.Query[models.Admin]().WhereEq("id", admin.ID).LockForUpdate().First(ctx)
		if db.IsNotFound(err) {
			return ErrAdminCredentials
		}
		if err != nil {
			return err
		}
		*admin = fresh

		now := date.Now(ctx)
		switch {
		case admin.LockedAt(now):
			return ErrAdminLocked{Until: *admin.LockedUntil}
		case !admin.CanLogIn(now) || admin.TwoFactorSecret == nil:
			return ErrAdminCredentials
		case VerifyTOTP(admin.TwoFactorSecret.Value, code, now):
			return nil
		case admin.TwoFactorRecoveryCodes == nil:
			return ErrAdminCode
		}

		rest, ok := UseRecoveryCode(admin.TwoFactorRecoveryCodes.Value, code)
		if !ok {
			return ErrAdminCode
		}
		_, err = model.Query[models.Admin]().WhereEq("id", admin.ID).
			Update(ctx, db.Values{"two_factor_recovery_codes": crypt.NewEncrypted(rest)})
		admin.TwoFactorRecoveryCodes.Value = rest

		return err
	})
	if errors.Is(err, ErrAdminCode) {
		if err := RecordAdminFailure(ctx, admin); err != nil {
			return err
		}
	}

	return err
}

// RecordAdminFailure adds one failure; at MaxAdminFailures it sets locked_until = now + AdminLockout, resets the
// count, and writes admin.locked. The admin's FailedLogins and LockedUntil are updated to match.
func RecordAdminFailure(ctx context.Context, admin *models.Admin) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		query := model.Query[models.Admin]().WhereEq("id", admin.ID)
		if _, err := query.Increment(ctx, "failed_logins", 1); err != nil {
			return err
		}

		// Only the request that reaches the limit matches, so concurrent failures lock the admin once.
		until := date.Now(ctx).Add(AdminLockout)
		locked, err := model.Query[models.Admin]().
			WhereEq("id", admin.ID).
			WhereGe("failed_logins", MaxAdminFailures).
			Update(ctx, db.Values{"failed_logins": 0, "locked_until": until})
		if err != nil {
			return err
		}
		if locked == 0 {
			admin.FailedLogins++

			return nil
		}

		admin.FailedLogins = 0
		admin.LockedUntil = &until

		return models.Audit(ctx, models.AuditEntry{
			ActorType:   models.AuditActorSystem,
			Action:      "admin.locked",
			SubjectType: "admin",
			SubjectID:   &admin.ID,
			CountryID:   &admin.CountryID,
			Changes:     map[string]any{"locked_until": until.UTC().Format(time.RFC3339)},
		})
	})
}

// RecordAdminLogin resets failed_logins, sets last_login_at and last_login_ip.
func RecordAdminLogin(ctx context.Context, admin *models.Admin, ip string) error {
	now := date.Now(ctx)
	_, err := model.Query[models.Admin]().WhereEq("id", admin.ID).Update(ctx, db.Values{
		"failed_logins": 0,
		"last_login_at": now,
		"last_login_ip": nullIfEmpty(ip),
	})
	if err != nil {
		return err
	}

	admin.FailedLogins = 0
	admin.LastLoginAt = &now
	admin.LastLoginIP = nullIfEmpty(ip)

	return nil
}

func nullIfEmpty(s string) *string {
	if s == "" {
		return nil
	}

	return &s
}
