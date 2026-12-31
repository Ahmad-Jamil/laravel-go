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
func UnblockUser(ctx context.Context, user *models.User, by models.AdminActor) error {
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

		return by.Audit(ctx, models.AuditEntry{Action: "user.unblocked", SubjectType: "user", SubjectID: &user.ID, CountryID: user.CountryID})
	})
}

func CreateCategory(ctx context.Context, name string, by models.AdminActor) (models.Category, error) {
	category := models.Category{Name: name}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &category); err != nil {
			return err
		}

		return by.Audit(ctx, models.AuditEntry{
			Action:      "category.created",
			SubjectType: "category",
			SubjectID:   &category.ID,
			Changes:     map[string]any{"name": name},
		})
	})

	return category, err
}

func RenameCategory(ctx context.Context, c *models.Category, name string, by models.AdminActor) error {
	previous := c.Name

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, c, db.Values{"name": name}); err != nil {
			return err
		}

		return by.Audit(ctx, models.AuditEntry{
			Action:      "category.renamed",
			SubjectType: "category",
			SubjectID:   &c.ID,
			Changes:     map[string]any{"name": []string{previous, name}},
		})
	})
}

func DeleteCategory(ctx context.Context, c *models.Category, by models.AdminActor) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Delete(ctx, c); err != nil {
			return err
		}

		return by.Audit(ctx, models.AuditEntry{
			Action:      "category.deleted",
			SubjectType: "category",
			SubjectID:   &c.ID,
			Changes:     map[string]any{"name": c.Name},
		})
	})
}
