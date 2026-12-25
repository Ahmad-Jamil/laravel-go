package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Country = factory.New(func(fake *factory.Faker) models.Country {
	return models.Country{
		CountryName:    fake.Country(),
		CountryCode:    fake.CountryCode(),
		PhoneExtension: "+20",
	}
})
