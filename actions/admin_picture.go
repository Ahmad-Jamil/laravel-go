package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// SetAdminPicture stores where the admin's picture is, or clears it with nil, and audits the change. The audit
// row says only that a picture was set or removed, never the file name. It returns the path that was replaced,
// so the caller can delete that file once the change is saved.
func SetAdminPicture(ctx context.Context, admin *models.Admin, path *string, by models.AdminActor) (*string, error) {
	old := admin.Picture

	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, admin, db.Values{"picture": path}); err != nil {
			return err
		}

		change := "removed"
		if path != nil {
			change = "set"
		}

		return by.Audit(ctx, models.AuditEntry{
			Action: "admin.picture_changed", SubjectType: "admin", SubjectID: &admin.ID, CountryID: &admin.CountryID,
			Changes: map[string]any{"picture": change},
		})
	})
	if err != nil {
		return nil, err
	}

	return old, nil
}
