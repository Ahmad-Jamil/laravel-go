package actions

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

const (
	// AdminDeviceWindow is how long a device stays trusted after its last code.
	AdminDeviceWindow = 90 * 24 * time.Hour
	// MaxAdminDevices is how many trusted devices one admin keeps. The oldest go first.
	MaxAdminDevices = 10
)

// TrustDevice remembers the browser that just proved a texted code and returns its token for the cookie. Only the
// token's SHA-256 is stored, and the token belongs to this admin alone.
func TrustDevice(ctx context.Context, admin *models.Admin, ip, userAgent string) (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	token := base64.RawURLEncoding.EncodeToString(raw)

	now := date.Now(ctx)
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Table("admin_devices").WhereEq("admin_id", admin.ID).WhereLt("expires_at", now).Delete(ctx); err != nil {
			return err
		}

		ids, err := db.Table("admin_devices").WhereEq("admin_id", admin.ID).OrderByDesc("last_used_at").OrderByDesc("id").Pluck[int64](ctx, "id")
		if err != nil {
			return err
		}
		if len(ids) >= MaxAdminDevices {
			if _, err := db.Table("admin_devices").WhereIn("id", ids[MaxAdminDevices-1:]).Delete(ctx); err != nil {
				return err
			}
		}

		return db.Table("admin_devices").Insert(ctx, db.Values{
			"admin_id":     admin.ID,
			"token_hash":   adminDeviceHash(token),
			"user_agent":   nullIfEmpty(truncateRunes(userAgent, 255)),
			"ip":           nullIfEmpty(ip),
			"last_used_at": now,
			"expires_at":   now.Add(AdminDeviceWindow),
			"created_at":   now,
			"updated_at":   now,
		})
	})
	if err != nil {
		return "", err
	}

	return token, nil
}

// IsTrustedDevice reports whether token belongs to an unexpired device of this admin, and bumps its last use. A
// token of another admin, an expired one, or an unknown one is not trusted. The admin must still pass the password
// step and be able to log in.
func IsTrustedDevice(ctx context.Context, admin *models.Admin, token string) bool {
	if token == "" || len(token) > 128 {
		return false
	}

	now := date.Now(ctx)
	updated, err := db.Table("admin_devices").
		WhereEq("token_hash", adminDeviceHash(token)).
		WhereEq("admin_id", admin.ID).
		WhereGt("expires_at", now).
		Update(ctx, db.Values{"last_used_at": now, "updated_at": now})

	return err == nil && updated > 0
}

// RevokeAdminDevices forgets every trusted device of the admin.
func RevokeAdminDevices(ctx context.Context, admin *models.Admin) error {
	_, err := db.Table("admin_devices").WhereEq("admin_id", admin.ID).Delete(ctx)

	return err
}

// ForgetAdminDevice forgets one device, for a token that is replaced.
func ForgetAdminDevice(ctx context.Context, admin *models.Admin, token string) error {
	_, err := db.Table("admin_devices").WhereEq("admin_id", admin.ID).WhereEq("token_hash", adminDeviceHash(token)).Delete(ctx)

	return err
}

func adminDeviceHash(token string) string {
	sum := sha256.Sum256([]byte(token))

	return hex.EncodeToString(sum[:])
}

func truncateRunes(s string, max int) string {
	if runes := []rune(s); len(runes) > max {
		return string(runes[:max])
	}

	return s
}
