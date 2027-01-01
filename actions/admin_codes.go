package actions

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/sms"

	"app/models"
)

// AdminCodeWindow is how long a texted login code works.
const AdminCodeWindow = 10 * time.Minute

// DevAdminCodeFile receives every login code in local development, so an admin can log in without an SMS provider.
// storage/logs is git-ignored.
const DevAdminCodeFile = "storage/logs/admin-login-code.txt"

// ErrAdminSMSUnavailable means a code had to be texted but no SMS provider is set up, outside local development
// and tests. The login fails closed: no code is stored or logged.
var ErrAdminSMSUnavailable = errors.New("no SMS provider is set up to text the admin login code")

var (
	adminCodeMinuteLimit = rate.PerMinute(1)
	adminCodeHourLimit   = rate.PerHour(5)
	adminCodeIPLimit     = rate.PerHour(10)
)

// IssueAdminCode stores a new six-digit code for the admin and returns it. The earlier code stops working. Only
// the code's hash is stored.
func IssueAdminCode(ctx context.Context, admin *models.Admin) (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	code := fmt.Sprintf("%06d", n.Int64())

	hashed, err := adminCodeHash(ctx, code)
	if err != nil {
		return "", err
	}
	expires := date.Now(ctx).Add(AdminCodeWindow)
	_, err = model.Query[models.Admin]().WhereEq("id", admin.ID).
		Update(ctx, db.Values{"email_code_hash": hashed, "email_code_expires_at": expires})
	if err != nil {
		return "", err
	}
	admin.EmailCodeHash, admin.EmailCodeExpiresAt = &hashed, &expires

	return code, nil
}

// SendAdminCode texts a new login code to the admin's phone. Asking again within a minute, more than five times
// an hour for the admin, or more than ten times an hour from one ip gives *rate.TooManyAttemptsError and sends
// nothing, and the code sent before keeps working. An admin without a phone gets ErrAdminNoPhone.
func SendAdminCode(ctx context.Context, admin *models.Admin, ip string) error {
	if admin.Phone == nil {
		return ErrAdminNoPhone
	}
	if _, err := rate.Attempt(ctx, "admin-login-sms:"+admin.AuthIdentifier(), adminCodeMinuteLimit, adminCodeHourLimit); err != nil {
		return err
	}
	if ip != "" {
		if _, err := rate.Attempt(ctx, "admin-login-sms-ip:"+ip, adminCodeIPLimit); err != nil {
			return err
		}
	}

	env := config.From(ctx).App.Env
	if !SMSProviderReady(ctx) && env != config.Local && env != config.Testing {
		slog.ErrorContext(ctx, "Admin login code not sent: no SMS provider is set up", "admin_id", admin.ID)

		return ErrAdminSMSUnavailable
	}

	code, err := IssueAdminCode(ctx, admin)
	if err != nil {
		return err
	}

	if !SMSProviderReady(ctx) {
		writeDevCode(ctx, *admin, code)

		return nil
	}

	text := lang.Get(ctx, "Your :app admin login code is :code. It works for :minutes minutes.",
		"app", config.From(ctx).App.Name, "code", code, "minutes", int(AdminCodeWindow.Minutes()))
	if err := sms.To(*admin.Phone).Send(ctx, text); err != nil {
		slog.ErrorContext(ctx, "Admin login code not sent", "admin_id", admin.ID, "error", err)

		return err
	}

	return nil
}

// matchesAdminCode reports whether code is the admin's unexpired code, comparing in constant time.
func matchesAdminCode(ctx context.Context, admin models.Admin, code string, now time.Time) (bool, error) {
	if admin.EmailCodeHash == nil || admin.EmailCodeExpiresAt == nil || !now.Before(*admin.EmailCodeExpiresAt) {
		return false, nil
	}

	hashed, err := adminCodeHash(ctx, strings.TrimSpace(code))
	if err != nil {
		return false, err
	}

	return subtle.ConstantTimeCompare([]byte(*admin.EmailCodeHash), []byte(hashed)) == 1, nil
}

// adminCodeHash is the HMAC-SHA256 of the code keyed by APP_KEY, as hex. Six digits are too few to store under a
// bare hash: a leaked row would give every code away.
func adminCodeHash(ctx context.Context, code string) (string, error) {
	key := config.From(ctx).App.Key
	if key == "" {
		return "", errors.New("APP_KEY is not set")
	}

	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte(code))

	return hex.EncodeToString(mac.Sum(nil)), nil
}

// writeDevCode logs the code and writes it to DevAdminCodeFile, in local development only.
func writeDevCode(ctx context.Context, admin models.Admin, code string) {
	if config.From(ctx).App.Env != config.Local {
		return
	}

	slog.InfoContext(ctx, "Admin login code (local development only)", "email", admin.Email, "code", code)

	line := fmt.Sprintf("%s %s (works until %s)\n", admin.Email, code, admin.EmailCodeExpiresAt.Format(time.RFC3339))
	err := os.MkdirAll(filepath.Dir(DevAdminCodeFile), 0o755)
	if err == nil {
		err = os.WriteFile(DevAdminCodeFile, []byte(line), 0o600)
	}
	if err != nil {
		slog.WarnContext(ctx, "Could not write the admin login code file", "error", err)
	}
}
