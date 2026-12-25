package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Language = factory.New(func(fake *factory.Faker) models.Language {
	return models.Language{
		Name: fake.Unique().Word(),
		Code: fake.Unique().Alphanumeric(5),
	}
})
