package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/models"
)

const publicDisk = "public"

// DeleteAccount removes the user. The database cascades to the profile, vendor
// and login history, so only the uploaded files need removing here.
func DeleteAccount(ctx context.Context, user *models.User) error {
	files, err := uploadedFiles(ctx, user.ID)
	if err != nil {
		return err
	}

	exports, err := model.Query[models.DataExport]().WhereEq("user_id", user.ID).Pluck[int64](ctx, "id")
	if err != nil {
		return err
	}

	if err := model.Delete(ctx, user); err != nil {
		return err
	}

	for _, id := range exports {
		_ = storage.Use(models.ExportDisk).Delete(ctx, models.ExportPath(id))
	}

	// A failed removal only leaves an orphaned file; the account is already gone...
	for _, path := range files {
		_ = storage.Use(publicDisk).Delete(ctx, path)
	}

	return nil
}

func uploadedFiles(ctx context.Context, userID int64) ([]string, error) {
	var files []string

	profile, err := model.Query[models.Profile]().WhereEq("user_id", userID).First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return nil, err
	}
	if profile.PicturePath != nil {
		files = append(files, *profile.PicturePath)
	}

	vendor, err := model.Query[models.Vendor]().WhereEq("user_id", userID).First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return nil, err
	}
	if vendor.LogoPath != nil {
		files = append(files, *vendor.LogoPath)
	}

	return files, nil
}
