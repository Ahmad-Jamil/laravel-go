package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// Admin is a ready admin: password "password". Callers set CountryID.
var Admin = factory.New(func(fake *factory.Faker) models.Admin {
	password := fake.Password()

	return models.Admin{
		Name:     fake.Name(),
		Email:    fake.Unique().Email(),
		Password: &password,
	}
})
