package services

import (
	"context"
	"slices"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

const (
	// MaxServices is how many services a vendor can offer.
	MaxServices = 20

	minDuration = 5
	maxDuration = 480
)

// Service is one service in the form. A service without an ID is new.
type Service struct {
	ID              *int64  `json:"id"`
	Name            string  `json:"name"`
	DurationMinutes int     `json:"duration_minutes"`
	PriceCents      *int    `json:"price_cents"`
	Description     *string `json:"description"`
	Active          bool    `json:"active"`
}

func (s *Service) Rules() validation.Rules {
	return validation.For(s,
		rule.Field(&s.Name, rule.Required, rule.Max(100)),
		rule.Field(&s.DurationMinutes, rule.Between(minDuration, maxDuration), rule.Func(func(_ context.Context, field validation.Field) error {
			if s.DurationMinutes%5 != 0 {
				return field.Fail("The :attribute must be a multiple of 5.")
			}

			return nil
		})),
		rule.Field(&s.PriceCents, rule.Between(0, 100_000_000)),
		rule.Field(&s.Description, rule.Max(500)),
	)
}

// Form is the vendor's whole list of services. A service left out of it is removed.
type Form struct {
	Services []Service `json:"services"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Services, rule.Max(MaxServices)),
	)
}

// GET /vendor/services
func Edit(r *web.Request) *web.Response {
	vendor, err := models.VendorWithRelations(r, r.User[models.User]().ID)
	if err != nil {
		return web.Fail(err)
	}

	stored := slices.Clone(vendor.Services)
	slices.SortFunc(stored, func(a, b models.VendorService) int { return int(a.ID - b.ID) })

	return inertia.Render("vendor/Services", inertia.Props{
		"services":     stored,
		"slot_minutes": vendor.SlotMinutes,
	})
}

// PUT /vendor/services
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	vendor, err := models.VendorWithRelations(r, r.User[models.User]().ID)
	if err != nil {
		return web.Fail(err)
	}

	owned := make(map[int64]bool, len(vendor.Services))
	for _, service := range vendor.Services {
		owned[service.ID] = true
	}

	inputs := make([]models.ServiceInput, len(form.Services))
	for i, service := range form.Services {
		if service.ID != nil && !owned[*service.ID] {
			var invalid validation.Errors
			invalid.Add("services."+strconv.Itoa(i)+".id", lang.Get(r, "That service is not yours."))

			return web.InvalidErrors(invalid)
		}

		inputs[i] = models.ServiceInput{
			ID: service.ID, Name: service.Name, DurationMinutes: service.DurationMinutes,
			PriceCents: service.PriceCents, Description: service.Description, Active: service.Active,
		}
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		return vendor.SaveServices(ctx, inputs)
	})
	if err != nil {
		return web.Fail(err)
	}
	actions.RefreshAvailability(r, vendor.ID)

	return web.RedirectRoute("vendor.services.edit").With("status", lang.Get(r, "Services saved."))
}
