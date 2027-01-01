package actions

import (
	"context"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// ErrNotBlocked means the user an admin tried to unblock is not blocked.
var ErrNotBlocked = errors.New("the user is not blocked")

// UnblockUser lets a blocked customer log in again and audits it. It leaves a suspension in place.
func UnblockUser(ctx context.Context, user *models.User, reason string, by models.AdminActor) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		stored, err := model.Query[models.User]().LockForUpdate().Find(ctx, user.ID)
		if err != nil {
			return err
		}
		if stored.BlockedAt == nil {
			return ErrNotBlocked
		}

		if err := model.Update(ctx, user, db.Values{"blocked_at": nil}); err != nil {
			return err
		}

		return by.Audit(ctx, models.AuditEntry{Action: "user.unblocked", SubjectType: "user", SubjectID: &user.ID, CountryID: user.CountryID, Reason: &reason})
	})
}

// CreateCategory adds a category that stays disabled until a super admin enables it.
func CreateCategory(ctx context.Context, name, reason string, by models.AdminActor) (models.Category, error) {
	category := models.Category{Name: name}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &category); err != nil {
			return err
		}

		return by.Audit(ctx, models.AuditEntry{
			Action:      "category.created",
			SubjectType: "category",
			SubjectID:   &category.ID,
			Reason:      &reason,
			Changes:     map[string]any{"name": name, "enabled": false},
		})
	})

	return category, err
}

// ErrEnableCategoryForbidden means a category can be enabled by a super admin only.
var ErrEnableCategoryForbidden = errors.New("only a super admin can enable a category")

// ErrCategoryInUse means vendors still belong to the category an admin tried to disable.
type ErrCategoryInUse struct{ Vendors int }

func (e ErrCategoryInUse) Error() string { return "vendors still use the category" }

// SetCategoryEnabled enables or disables a category and audits it. Disabling counts the vendors while the
// category row is locked, and vendor registration takes a shared lock on the same row, so no vendor can join
// a category that is being disabled. Enabling is for super admins only: anyone else gets ErrEnableCategoryForbidden.
func SetCategoryEnabled(ctx context.Context, category *models.Category, enabled bool, reason string, actor models.PermissionSet, by models.AdminActor) error {
	if enabled && !actor.IsSuperAdmin() {
		return ErrEnableCategoryForbidden
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		stored, err := model.Query[models.Category]().LockForUpdate().Find(ctx, category.ID)
		if err != nil {
			return err
		}

		if !enabled {
			vendors, err := model.Query[models.Vendor]().WhereEq("category_id", stored.ID).Count(ctx)
			if err != nil {
				return err
			}
			if vendors > 0 {
				return ErrCategoryInUse{Vendors: int(vendors)}
			}
		}

		if stored.Enabled == enabled {
			return nil
		}

		if err := model.Update(ctx, category, db.Values{"enabled": enabled}); err != nil {
			return err
		}

		action := "category.disabled"
		if enabled {
			action = "category.enabled"
		}

		return by.Audit(ctx, models.AuditEntry{
			Action:      action,
			SubjectType: "category",
			SubjectID:   &category.ID,
			Reason:      &reason,
			Changes:     map[string]any{"name": category.Name, "enabled": enabled},
		})
	})
}
