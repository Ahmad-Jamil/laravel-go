package actions

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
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
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/rate"

	"app/mails"
	"app/models"
)

// AdminCodeWindow is how long an emailed code works.
const AdminCodeWindow = 10 * time.Minute

// DevAdminCodeFile receives every emailed code in local development, so an admin can log in without a mail server.
const DevAdminCodeFile = "storage/logs/admin-email-code.txt"

// adminCodeLimit is how often a new code may be emailed to one admin.
var adminCodeLimit = rate.PerMinute(1)

// AdminCodePurpose says why a code is emailed. It only changes the wording of the email.
type AdminCodePurpose int

const (
	AdminCodeLogin AdminCodePurpose = iota
	AdminCodeConfirm
)

// IssueAdminCode stores a new six-digit code for the admin and returns it. The earlier code stops working. Only
// the code's hash is stored.
func IssueAdminCode(ctx context.Context, admin *models.Admin) (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	code := fmt.Sprintf("%06d", n.Int64())

	hashed, expires := adminCodeHash(code), date.Now(ctx).Add(AdminCodeWindow)
	_, err = model.Query[models.Admin]().WhereEq("id", admin.ID).
		Update(ctx, db.Values{"email_code_hash": hashed, "email_code_expires_at": expires})
	if err != nil {
		return "", err
	}
	admin.EmailCodeHash, admin.EmailCodeExpiresAt = &hashed, &expires

	return code, nil
}

// SendAdminCode emails a new code to the admin. A second request within a minute gives *rate.TooManyAttemptsError
// and sends nothing, and the code sent before keeps working.
func SendAdminCode(ctx context.Context, admin *models.Admin, purpose AdminCodePurpose) error {
	if _, err := rate.Attempt(ctx, "admin-code:"+admin.AuthIdentifier(), adminCodeLimit); err != nil {
		return err
	}

	code, err := IssueAdminCode(ctx, admin)
	if err != nil {
		return err
	}
	writeDevCode(ctx, *admin, code)

	app := config.From(ctx).App.Name
	message := mails.AdminCode{
		Subject:  lang.Get(ctx, "Your :app admin login code", "app", app),
		Heading:  lang.Get(ctx, "Your login code"),
		Greeting: lang.Get(ctx, "Hello :name,", "name", admin.Name),
		Intro:    lang.Get(ctx, "Enter this code to finish logging in to the :app admin area.", "app", app),
		Code:     code,
		Expiry:   lang.Get(ctx, "The code works for :minutes minutes, once.", "minutes", int(AdminCodeWindow.Minutes())),
		Warning:  lang.Get(ctx, "If you did not ask for this code, someone may know your password. Change it and tell a super admin."),
	}
	if purpose == AdminCodeConfirm {
		message.Subject = lang.Get(ctx, "Your :app admin confirmation code", "app", app)
		message.Heading = lang.Get(ctx, "Your confirmation code")
		message.Intro = lang.Get(ctx, "Enter this code to confirm an action in the :app admin area.", "app", app)
	}

	return mail.To(*admin).Queue(ctx, message)
}

// matchesAdminCode reports whether code is the admin's unexpired code, comparing in constant time.
func matchesAdminCode(admin models.Admin, code string, now time.Time) bool {
	if admin.EmailCodeHash == nil || admin.EmailCodeExpiresAt == nil || !now.Before(*admin.EmailCodeExpiresAt) {
		return false
	}

	return subtle.ConstantTimeCompare([]byte(*admin.EmailCodeHash), []byte(adminCodeHash(strings.TrimSpace(code)))) == 1
}

func adminCodeHash(code string) string {
	sum := sha256.Sum256([]byte(code))

	return hex.EncodeToString(sum[:])
}

// writeDevCode logs the code and writes it to DevAdminCodeFile, in local development only.
func writeDevCode(ctx context.Context, admin models.Admin, code string) {
	if config.From(ctx).App.Env != config.Local {
		return
	}

	slog.InfoContext(ctx, "Admin email code (local development only)", "email", admin.Email, "code", code)

	line := fmt.Sprintf("%s %s (works until %s)\n", admin.Email, code, admin.EmailCodeExpiresAt.Format(time.RFC3339))
	err := os.MkdirAll(filepath.Dir(DevAdminCodeFile), 0o755)
	if err == nil {
		err = os.WriteFile(DevAdminCodeFile, []byte(line), 0o600)
	}
	if err != nil {
		slog.WarnContext(ctx, "Could not write the admin email code file", "error", err)
	}
}
