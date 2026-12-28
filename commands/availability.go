package commands

import (
	"context"

	"go.laravel.com/console"

	"app/models"
)

// RefreshAvailability works out every active vendor's next free time again, for the "free today" search.
type RefreshAvailability struct{}

func (*RefreshAvailability) Name() string { return "vendors:refresh-availability" }
func (*RefreshAvailability) Description() string {
	return "Work out each vendor's next free time for the search"
}

func (*RefreshAvailability) Run(ctx context.Context, c *console.Console) error {
	vendors, err := models.ActiveVendors().Get(ctx)
	if err != nil {
		return err
	}

	for _, vendor := range vendors {
		if _, err := models.RefreshNextFree(ctx, vendor); err != nil {
			c.Errorf("Vendor %d: %v", vendor.ID, err)
		}
	}

	c.Successf("Refreshed %d vendors.", len(vendors))

	return nil
}
