package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// UnblockUser lets a blocked customer log in again and audits it.
func UnblockUser(ctx context.Context, user *models.User, by models.AdminActor) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, user, db.Values{"blocked_at": nil}); err != nil {
			return err
		}

		return by.Audit(ctx, models.AuditEntry{Action: "user.unblocked", SubjectType: "user", SubjectID: &user.ID})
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
