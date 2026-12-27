package publicvendors

import (
	"context"
	"log/slog"

	"go.laravel.com/storage"

	"app/models"
)

const logoDisk = "public"

// Card is what a vendor looks like in a list. It carries no contact details.
type Card struct {
	ID       int64   `json:"id"`
	Name     string  `json:"name"`
	Type     string  `json:"type"`
	Category string  `json:"category"`
	Area     *string `json:"area"`
	City     *string `json:"city"`
	LogoURL  *string `json:"logo_url"`
	// Rating is the average of the vendor's verified reviews, 0 without any.
	Rating      float64 `json:"rating"`
	ReviewCount int     `json:"review_count"`
}

// CardOf summarizes a vendor loaded with its category.
func CardOf(ctx context.Context, vendor models.Vendor) Card {
	card := Card{
		ID:      vendor.ID,
		Name:    vendor.Name,
		Type:    vendor.Type,
		Area:    vendor.Area,
		City:    vendor.City,
		LogoURL: logoURL(ctx, vendor.LogoPath),

		Rating:      vendor.Rating(),
		ReviewCount: vendor.ReviewCount,
	}
	if vendor.Category != nil {
		card.Category = vendor.Category.Name
	}

	return card
}

// logoURL is nil without a logo. A broken URL only costs a picture, so it is logged instead of failing the page.
func logoURL(ctx context.Context, path *string) *string {
	if path == nil {
		return nil
	}

	url, err := storage.Use(logoDisk).URL(ctx, *path)
	if err != nil {
		slog.ErrorContext(ctx, "building a logo URL failed", "path", *path, "error", err)
		return nil
	}

	return &url
}
