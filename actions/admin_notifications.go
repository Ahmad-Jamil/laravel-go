package actions

import (
	"context"
	"errors"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// ErrNotificationURL means a notification link is not a path inside the admin area.
var ErrNotificationURL = errors.New("an admin notification can only link to an /admin/ path")

// AdminNotice is what an admin notification says. URL, when set, must be an /admin/ path.
type AdminNotice struct {
	Type  string
	Title string
	Body  string
	URL   string
	Data  map[string]any
}

// NotifyAdmins adds the notice to the bell of each recipient. Call it inside the transaction of the change it
// reports, so a rollback sends nothing. The admin it is done by, if among the recipients, is left out.
func NotifyAdmins(ctx context.Context, recipients []int64, except int64, notice AdminNotice) error {
	if err := checkNoticeURL(notice.URL); err != nil {
		return err
	}

	now := date.Now(ctx)
	for _, id := range slices.Compact(slices.Sorted(slices.Values(recipients))) {
		if id == except {
			continue
		}

		values := db.Values{"admin_id": id, "type": notice.Type, "title": notice.Title, "body": nullable(notice.Body), "url": nullable(notice.URL), "created_at": now, "updated_at": now}
		if notice.Data != nil {
			values["data"] = db.JSON[map[string]any]{V: notice.Data}
		}
		if err := db.Table("admin_notifications").Insert(ctx, values); err != nil {
			return err
		}
	}

	return nil
}

// NotifySuperAdmins notifies every active super admin except the one who did it.
func NotifySuperAdmins(ctx context.Context, except int64, notice AdminNotice) error {
	if err := checkNoticeURL(notice.URL); err != nil {
		return err
	}
	ids, err := models.ActiveSuperAdminIDs(ctx)
	if err != nil {
		return err
	}

	return NotifyAdmins(ctx, ids, except, notice)
}

// MarkAdminNotificationRead marks one of the admin's own notifications read.
func MarkAdminNotificationRead(ctx context.Context, notification *models.AdminNotification) error {
	if notification.ReadAt != nil {
		return nil
	}

	return model.Update(ctx, notification, db.Values{"read_at": date.Now(ctx)})
}

// MarkAllAdminNotificationsRead marks all of the admin's unread notifications read.
func MarkAllAdminNotificationsRead(ctx context.Context, adminID int64) error {
	_, err := model.Query[models.AdminNotification]().
		WhereEq("admin_id", adminID).
		WhereNull("read_at").
		Update(ctx, db.Values{"read_at": date.Now(ctx)})

	return err
}

// SafeNoticeURL reports whether a stored notice link may be followed: the same rule as when it is written.
func SafeNoticeURL(url string) bool {
	return url != "" && checkNoticeURL(url) == nil
}

// checkNoticeURL accepts only a path inside /admin/: no scheme, no host, no protocol-relative or backslash tricks.
func checkNoticeURL(url string) error {
	if url == "" {
		return nil
	}
	if !strings.HasPrefix(url, "/admin/") || strings.ContainsAny(url, "\\\r\n\t ") || strings.Contains(url, "//") || strings.Contains(url, "..") {
		return ErrNotificationURL
	}

	return nil
}
