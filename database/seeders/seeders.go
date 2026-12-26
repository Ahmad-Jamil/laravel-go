package seeders

import (
	"context"

	laravel "go.laravel.com"

	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "countries", Run: countriesSeeder, WithoutEvents: true},
	{Name: "languages", Run: languagesSeeder, WithoutEvents: true},
	{Name: "categories", Run: categoriesSeeder, WithoutEvents: true},
	{Name: "database", Run: database, WithoutEvents: true},
	{Name: "demo", Run: demoSeeder, WithoutEvents: true},
}

func database(ctx context.Context) error {
	// _, err := factories.User.CreateMany(ctx, 10)

	_, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Test User"
		user.Email = "test@example.com"
		user.IsAdmin = true
	})

	return err
}
