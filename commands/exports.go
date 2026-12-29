package commands

import (
	"context"

	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/models"
)

// PruneExports deletes the files and records of data exports whose download time has run out.
type PruneExports struct{}

func (*PruneExports) Name() string { return "exports:prune" }
func (*PruneExports) Description() string {
	return "Delete data exports older than 24 hours"
}

func (*PruneExports) Run(ctx context.Context, c *console.Console) error {
	expired, err := model.Query[models.DataExport]().
		WhereLt("updated_at", date.Now(ctx).Add(-models.ExportLifetime)).
		Get(ctx)
	if err != nil {
		return err
	}

	for _, export := range expired {
		// A file that is already gone is what we want.
		_ = storage.Use(models.ExportDisk).Delete(ctx, models.ExportPath(export.ID))
		if err := model.Delete(ctx, &export); err != nil {
			return err
		}
	}

	c.Successf("Deleted %d data exports.", len(expired))

	return nil
}
