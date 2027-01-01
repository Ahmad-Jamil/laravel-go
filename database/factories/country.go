package factories

import (
	"sync/atomic"

	"go.laravel.com/factory"

	"app/models"
)

var countries atomic.Int64

// Country has a two-letter code that no other factory country shares, because the column is unique.
var Country = factory.New(func(fake *factory.Faker) models.Country {
	n := countries.Add(1) - 1

	return models.Country{
		CountryName:    fake.Country(),
		CountryCode:    string([]byte{'A' + byte(n/26%26), 'A' + byte(n%26)}),
		PhoneExtension: "+20",
	}
})

// Supported makes a country one that people can choose when they register.
func Supported(_ *factory.Faker, country *models.Country) {
	country.Supported = true
	country.Timezone = new("Asia/Nicosia")
}
